package cart

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

const maxPerProduct = 20

var (
	ErrNotFound  = errors.New("product not found")
	ErrNotInCart = errors.New("product not in cart")
	ErrTooMany   = fmt.Errorf("must be at most %d", maxPerProduct) // said about quantity
)

// StockError: the cart would hold more than the shop has.
type StockError struct {
	Left int
}

func (e StockError) Error() string {
	if e.Left == 0 {
		return "out of stock"
	}
	return fmt.Sprintf("only %d left", e.Left)
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

const linesSQL = `SELECT ci.product_id, p.name, p.slug, p.price_paisa, ci.quantity, p.stock,
       (p.is_active AND p.deleted_at IS NULL) AS available
FROM cart_items ci
JOIN products p ON p.id = ci.product_id
WHERE ci.user_id = ?
ORDER BY ci.added_at, ci.product_id`

// Lines is the user's cart, oldest line first.
func (s *Service) Lines(ctx context.Context, userID int64) ([]Line, error) {
	var ls []Line
	err := s.db.WithContext(ctx).Raw(linesSQL, userID).Scan(&ls).Error
	return ls, err
}

// One row per (user, product): the primary key. A second add of the same
// product hits that key, and ON CONFLICT turns the INSERT into an UPDATE
// of the row that is already there.
const (
	addSQL = `INSERT INTO cart_items (user_id, product_id, quantity) VALUES (?, ?, ?)
ON CONFLICT (user_id, product_id) DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity
RETURNING quantity`
	setSQL = `INSERT INTO cart_items (user_id, product_id, quantity) VALUES (?, ?, ?)
ON CONFLICT (user_id, product_id) DO UPDATE SET quantity = EXCLUDED.quantity
RETURNING quantity`
)

// Add puts quantity more of a product in the cart.
func (s *Service) Add(ctx context.Context, userID, productID int64, quantity int) error {
	return s.put(ctx, addSQL, userID, productID, quantity)
}

// Set makes the cart hold exactly quantity of a product.
func (s *Service) Set(ctx context.Context, userID, productID int64, quantity int) error {
	return s.put(ctx, setSQL, userID, productID, quantity)
}

// put writes first, then checks the new quantity, all in one transaction:
// if a check fails, returning the error rolls the write back. The cart
// holds no stock for anyone; checkout (Lesson 18) checks again for real.
func (s *Service) put(ctx context.Context, sql string, userID, productID int64, quantity int) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var stock int
		res := tx.Raw("SELECT stock FROM products WHERE id = ? AND is_active AND deleted_at IS NULL", productID).Scan(&stock)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 { // no such product, switched off or deleted
			return ErrNotFound
		}

		var total int
		if err := tx.Raw(sql, userID, productID, quantity).Scan(&total).Error; err != nil {
			return err
		}
		switch {
		case total > maxPerProduct:
			return ErrTooMany
		case total > stock:
			return StockError{Left: stock}
		}
		return nil
	})
}

// Remove takes one product out of the cart.
func (s *Service) Remove(ctx context.Context, userID, productID int64) error {
	res := s.db.WithContext(ctx).Exec("DELETE FROM cart_items WHERE user_id = ? AND product_id = ?", userID, productID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotInCart
	}
	return nil
}

// Clear empties the cart.
func (s *Service) Clear(ctx context.Context, userID int64) error {
	return s.db.WithContext(ctx).Exec("DELETE FROM cart_items WHERE user_id = ?", userID).Error
}
