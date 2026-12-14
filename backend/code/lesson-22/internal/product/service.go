package product

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"shopapi/internal/audit"
	"shopapi/internal/httpx"
	"shopapi/internal/platform/cache"
	"shopapi/internal/platform/storage"
)

var (
	ErrNotFound   = errors.New("product not found")
	ErrSlugTaken  = errors.New("slug already used by another product")
	ErrNoCategory = errors.New("does not exist") // said about category
)

type Service struct {
	db    *gorm.DB
	store storage.Store // product images (Lesson 16)
	cache cache.Cache   // public lists (Lesson 21)
	ttl   time.Duration // how long a kept list lives
}

func NewService(db *gorm.DB, store storage.Store, c cache.Cache, ttl time.Duration) *Service {
	return &Service{db: db, store: store, cache: c, ttl: ttl}
}

// In ILIKE, % and _ are wildcards. Escape them, so ?q=100% looks for the
// text "100%" and not "100 followed by anything".
var likeEscape = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// filtered is the products the filter asks for, before sort and page.
// Values always go in as ? placeholders, never into the SQL text.
func (s *Service) filtered(ctx context.Context, f Filter) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&Product{})
	if !f.ShowHidden {
		q = q.Where("is_active")
	}
	if f.Search != "" {
		q = q.Where("name ILIKE ?", "%"+likeEscape.Replace(f.Search)+"%")
	}
	if f.Category != "" {
		q = q.Where("category_id = (SELECT id FROM categories WHERE slug = ?)", f.Category)
	}
	if f.MinPrice > 0 {
		q = q.Where("price_paisa >= ?", f.MinPrice)
	}
	if f.MaxPrice > 0 {
		q = q.Where("price_paisa <= ?", f.MaxPrice)
	}
	if f.InStock {
		q = q.Where("stock > 0")
	}
	return q
}

// List returns one page: rows after the cursor when there is one, else
// the page number's rows (OFFSET). more says whether another page follows.
func (s *Service) List(ctx context.Context, f Filter, after *cursor, pq httpx.PageQuery) (ps []Product, more bool, err error) {
	col := sortColumns[f.Sort] // from the allowlist, never the raw ?sort=
	dir, cmp := "ASC", ">"
	if f.Order == "desc" {
		dir, cmp = "DESC", "<"
	}
	// One row more than asked: if it comes back, there is a next page.
	q := s.filtered(ctx, f).Order(col + " " + dir + ", id " + dir).Limit(pq.PerPage + 1)
	if after != nil {
		// (price_paisa, id) > (249900, 6): the rows after the last one sent.
		// The index on (price_paisa, id) jumps straight there.
		q = q.Where("("+col+", id) "+cmp+" (?, ?)", after.value, after.id)
	} else {
		q = q.Offset(pq.Offset()) // reads and throws away every row before the page
	}
	// Preload: the images of the whole page in one more query
	// (WHERE product_id IN (...)), not one query per product.
	if err := q.Preload("Images", imagesByID).Find(&ps).Error; err != nil {
		return nil, false, err
	}
	if len(ps) > pq.PerPage {
		return ps[:pq.PerPage], true, nil
	}
	return ps, false, nil
}

// Count is how many products match f, for page numbers. A cursor walk
// never needs it.
func (s *Service) Count(ctx context.Context, f Filter) (int64, error) {
	var n int64
	err := s.filtered(ctx, f).Count(&n).Error
	return n, err
}

// Get finds a product by its slug. A switched-off one is found only with
// showHidden; a deleted one never.
func (s *Service) Get(ctx context.Context, slug string, showHidden bool) (Product, error) {
	q := s.db.WithContext(ctx).Where("slug = ?", slug)
	if !showHidden {
		q = q.Where("is_active")
	}
	var p Product
	err := q.Preload("Images", imagesByID).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Product{}, ErrNotFound
	}
	return p, err
}

func (s *Service) Create(ctx context.Context, f Fields) (Product, error) {
	catID, err := s.categoryID(ctx, f.Category)
	if err != nil {
		return Product{}, err
	}
	p := Product{CategoryID: catID, Name: f.Name, Slug: f.Slug, Description: f.Description,
		PricePaisa: f.PricePaisa, IsActive: f.IsActive}
	err = s.db.WithContext(ctx).Create(&p).Error // stock starts at 0
	if err != nil {
		return Product{}, translate(err)
	}
	s.changed(ctx)
	return p, nil
}

func (s *Service) Update(ctx context.Context, id int64, f Fields) (Product, error) {
	catID, err := s.categoryID(ctx, f.Category)
	if err != nil {
		return Product{}, err
	}
	var p Product
	res := s.db.WithContext(ctx).Model(&p).Clauses(clause.Returning{}).Where("id = ?", id).
		Updates(map[string]any{"category_id": catID, "name": f.Name, "slug": f.Slug,
			"description": f.Description, "price_paisa": f.PricePaisa, "is_active": f.IsActive})
	if res.Error != nil {
		return Product{}, translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return Product{}, ErrNotFound
	}
	s.changed(ctx)
	return p, s.withImages(ctx, &p)
}

// SetStock sets how many are left and records who changed it, from what.
func (s *Service) SetStock(ctx context.Context, actorID, id int64, stock int) (Product, error) {
	var p Product
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock the row: two people changing the stock at once take turns,
		// and "from" in the audit is the real old value.
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, id).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		from := p.Stock
		if err := tx.Model(&p).Update("stock", stock).Error; err != nil {
			return err
		}
		p.Stock = stock
		return audit.Log(tx, audit.Entry{
			ActorID: actorID, Action: "product.stock_changed", TargetType: "product", TargetID: p.ID,
			Details: map[string]any{"from": from, "to": stock},
		})
	})
	if err != nil {
		return Product{}, err
	}
	s.changed(ctx)
	return p, s.withImages(ctx, &p)
}

// Delete is a soft delete (deleted_at = now), recorded in the audit log.
func (s *Service) Delete(ctx context.Context, actorID, id int64) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Delete(&Product{}, id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		return audit.Log(tx, audit.Entry{ActorID: actorID, Action: "product.deleted", TargetType: "product", TargetID: id})
	})
	if err == nil {
		s.changed(ctx)
	}
	return err
}

// categoryID turns a category slug into its id.
func (s *Service) categoryID(ctx context.Context, slug string) (int64, error) {
	var id int64
	err := s.db.WithContext(ctx).Raw("SELECT id FROM categories WHERE slug = ?", slug).Scan(&id).Error
	if err == nil && id == 0 {
		return 0, ErrNoCategory
	}
	return id, err
}

func translate(err error) error {
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey): // UNIQUE (slug)
		return ErrSlugTaken
	case errors.Is(err, gorm.ErrForeignKeyViolated): // the category was just deleted
		return ErrNoCategory
	}
	return err
}
