package order

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"shopapi/internal/address"
	"shopapi/internal/coupon"
	"shopapi/internal/httpx"
	"shopapi/internal/platform/jobs"
	"shopapi/internal/platform/metrics"
)

var (
	ErrNotFound  = errors.New("order not found")
	ErrEmptyCart = errors.New("cart is empty")
	ErrNoAddress = errors.New("does not exist") // said about address_id
	ErrKeyReused = errors.New("Idempotency-Key was already used for a different checkout")
)

// StockError: a product in the cart has fewer left than the cart wants.
type StockError struct {
	Name string
}

func (e StockError) Error() string { return "not enough stock: " + e.Name }

type Service struct {
	db   *gorm.DB
	jobs *jobs.Queue // the order email (Lesson 23)
}

func NewService(db *gorm.DB, queue *jobs.Queue) *Service {
	return &Service{db: db, jobs: queue}
}

// hash is a fingerprint of the request, kept with the order. The same key
// with a different request is a client bug, not a repeat.
func (in Input) hash() string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d|%s", in.AddressID, in.CouponCode))
	return hex.EncodeToString(sum[:])
}

// Checkout turns the user's cart into an order. created is false when
// this key was seen before: then o is the order the first request made,
// and nothing is bought twice.
func (s *Service) Checkout(ctx context.Context, userID int64, key string, in Input) (o Order, created bool, err error) {
	o, err = s.byKey(ctx, userID, key, in)
	if !errors.Is(err, ErrNotFound) {
		return o, false, err // found it (a repeat), or a real error
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.place(ctx, tx, userID, key, in)
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		// The same key twice at the same moment: UNIQUE (user_id,
		// idempotency_key) let only one in, and our work rolled back.
		o, err = s.byKey(ctx, userID, key, in)
		return o, false, err
	}
	if err != nil {
		return Order{}, false, err
	}
	metrics.OrdersCreated.Inc() // committed: one new order (repeats returned above)
	// Read it back like a repeat would, so both answers are the same.
	o, err = s.byKey(ctx, userID, key, in)
	return o, err == nil, err
}

// byKey finds the order an earlier request with this key made.
func (s *Service) byKey(ctx context.Context, userID int64, key string, in Input) (Order, error) {
	var o Order
	err := s.db.WithContext(ctx).Preload("Items", itemsByProduct).
		Where("user_id = ? AND idempotency_key = ?", userID, key).First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Order{}, ErrNotFound
	}
	if err != nil {
		return Order{}, err
	}
	if o.RequestHash != in.hash() {
		return Order{}, ErrKeyReused
	}
	return o, nil
}

// The cart with each product's name and price now. Sorted by product id,
// so two checkouts always lock products in the same order (no deadlock).
const cartSQL = `SELECT ci.product_id, p.name, p.price_paisa, ci.quantity
FROM cart_items ci
JOIN products p ON p.id = ci.product_id
WHERE ci.user_id = ?
ORDER BY ci.product_id`

// takeStockSQL checks and takes in one statement. Two buyers of the last
// one can't both get it: the second UPDATE waits for the first one's row
// lock, then sees stock too low and changes nothing (0 rows).
const takeStockSQL = `UPDATE products SET stock = stock - ?, updated_at = now()
WHERE id = ? AND stock >= ? AND is_active AND deleted_at IS NULL`

type cartLine struct {
	ProductID  int64
	Name       string
	PricePaisa int64
	Quantity   int
}

// place does the whole checkout in tx. Any error rolls all of it back:
// coupon use, order, its email, stock and cart, together or not at all.
func (s *Service) place(ctx context.Context, tx *gorm.DB, userID int64, key string, in Input) error {
	var a address.Address
	err := tx.Where("id = ? AND user_id = ?", in.AddressID, userID).First(&a).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNoAddress
	}
	if err != nil {
		return err
	}

	var lines []cartLine
	if err := tx.Raw(cartSQL, userID).Scan(&lines).Error; err != nil {
		return err
	}
	if len(lines) == 0 {
		return ErrEmptyCart
	}

	o := Order{UserID: userID, Status: PendingPayment,
		ShipName: a.Name, ShipPhone: a.Phone, ShipLine: a.Line, ShipCity: a.City,
		IdempotencyKey: key, RequestHash: in.hash()}
	for _, l := range lines {
		o.Items = append(o.Items, Item{ProductID: l.ProductID, NameSnapshot: l.Name,
			UnitPricePaisa: l.PricePaisa, Quantity: l.Quantity})
		o.SubtotalPaisa += l.PricePaisa * int64(l.Quantity)
	}

	if in.CouponCode != "" {
		c, err := coupon.Use(tx, in.CouponCode)
		if err != nil {
			return err
		}
		o.CouponID = &c.ID
		o.DiscountPaisa = o.SubtotalPaisa * int64(c.PercentOff) / 100 // whole paisa, rounded down
	}
	o.TotalPaisa = o.SubtotalPaisa - o.DiscountPaisa

	if err := tx.Create(&o).Error; err != nil { // the order and its items
		return err
	}
	// The email goes into the job queue inside this transaction (Lesson
	// 23). If a step below fails, the order and its email vanish together.
	if err := s.queueEmail(ctx, tx, o); err != nil {
		return err
	}

	for _, l := range lines {
		res := tx.Exec(takeStockSQL, l.Quantity, l.ProductID, l.Quantity)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 { // too few left, switched off or deleted
			return StockError{Name: l.Name}
		}
	}
	return tx.Exec("DELETE FROM cart_items WHERE user_id = ?", userID).Error
}

// queueEmail adds the "we got your order" email to the queue, in tx.
func (s *Service) queueEmail(ctx context.Context, tx *gorm.DB, o Order) error {
	var u struct{ Name, Email string }
	if err := tx.Raw("SELECT name, email FROM users WHERE id = ?", o.UserID).Scan(&u).Error; err != nil {
		return err
	}
	return s.jobs.EnqueueTx(ctx, tx, jobs.SendEmail{
		To:      u.Email,
		Subject: fmt.Sprintf("Order #%d received", o.ID),
		Body: fmt.Sprintf("Hi %s,\n\nThank you for your order #%d: %d item(s), total %d.%02d taka.\nIt waits for your payment.\n",
			u.Name, o.ID, len(o.Items), o.TotalPaisa/100, o.TotalPaisa%100),
	})
}

func itemsByProduct(db *gorm.DB) *gorm.DB { return db.Order("product_id") }

// filtered is the orders v may see that match f.
func (s *Service) filtered(ctx context.Context, v Viewer, f Filter) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&Order{})
	if !v.All {
		q = q.Where("user_id = ?", v.UserID) // your own, whatever f says
	} else if f.UserID != 0 {
		q = q.Where("user_id = ?", f.UserID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	return q
}

// List returns one page of orders, newest first, and how many match.
func (s *Service) List(ctx context.Context, v Viewer, f Filter, pq httpx.PageQuery) ([]Order, int64, error) {
	var total int64
	if err := s.filtered(ctx, v, f).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var os []Order
	err := s.filtered(ctx, v, f).Preload("Items", itemsByProduct).Order("id DESC").
		Limit(pq.PerPage).Offset(pq.Offset()).Find(&os).Error
	return os, total, err
}

// Get finds one order. Somebody else's order is "not found", the same as
// one that doesn't exist (Lesson 13).
func (s *Service) Get(ctx context.Context, v Viewer, id int64) (Order, error) {
	var o Order
	err := s.filtered(ctx, v, Filter{}).Preload("Items", itemsByProduct).First(&o, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Order{}, ErrNotFound
	}
	return o, err
}
