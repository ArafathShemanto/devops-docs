package category

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrNotFound  = errors.New("category not found")
	ErrSlugTaken = errors.New("slug already used by another category")
	ErrInUse     = errors.New("category still has products")
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// List returns every category, by name.
func (s *Service) List(ctx context.Context) ([]Category, error) {
	var cs []Category
	err := s.db.WithContext(ctx).Order("name").Find(&cs).Error
	return cs, err
}

func (s *Service) Create(ctx context.Context, name, slug string) (Category, error) {
	c := Category{Name: name, Slug: slug}
	err := s.db.WithContext(ctx).Create(&c).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) { // UNIQUE (slug)
		return Category{}, ErrSlugTaken
	}
	return c, err
}

func (s *Service) Update(ctx context.Context, id int64, name, slug string) (Category, error) {
	var c Category
	res := s.db.WithContext(ctx).Model(&c).Clauses(clause.Returning{}).
		Where("id = ?", id).Updates(map[string]any{"name": name, "slug": slug})
	switch {
	case errors.Is(res.Error, gorm.ErrDuplicatedKey):
		return Category{}, ErrSlugTaken
	case res.Error != nil:
		return Category{}, res.Error
	case res.RowsAffected == 0:
		return Category{}, ErrNotFound
	}
	return c, nil
}

// Delete removes a category. If a product still points to it, the
// database refuses (FOREIGN KEY) and we say so.
func (s *Service) Delete(ctx context.Context, id int64) error {
	res := s.db.WithContext(ctx).Delete(&Category{}, id)
	switch {
	case errors.Is(res.Error, gorm.ErrForeignKeyViolated):
		return ErrInUse
	case res.Error != nil:
		return res.Error
	case res.RowsAffected == 0:
		return ErrNotFound
	}
	return nil
}
