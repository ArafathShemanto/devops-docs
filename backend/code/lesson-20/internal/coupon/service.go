package coupon

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var (
	ErrCodeTaken = errors.New("coupon code already exists")
	ErrNotValid  = errors.New("is not valid") // said about coupon_code
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) List(ctx context.Context) ([]Coupon, error) {
	var cs []Coupon
	err := s.db.WithContext(ctx).Order("id").Find(&cs).Error
	return cs, err
}

func (s *Service) Create(ctx context.Context, f Fields) (Coupon, error) {
	c := Coupon{Code: f.Code, PercentOff: f.PercentOff, MaxUses: f.MaxUses, ExpiresAt: f.ExpiresAt}
	err := s.db.WithContext(ctx).Create(&c).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) { // code is UNIQUE
		return Coupon{}, ErrCodeTaken
	}
	return c, err
}

// useSQL checks and counts in one statement. Two buyers of the last use
// can't both get it: the second UPDATE waits for the first one's row lock,
// then sees used_count = max_uses and changes nothing.
const useSQL = `UPDATE coupons SET used_count = used_count + 1
WHERE code = ? AND used_count < max_uses AND (expires_at IS NULL OR expires_at > now())
RETURNING id, percent_off`

// Use spends one use of a coupon inside tx, the checkout's transaction:
// if the checkout fails later, the use is given back by the rollback.
func Use(tx *gorm.DB, code string) (Coupon, error) {
	var c Coupon
	res := tx.Raw(useSQL, code).Scan(&c)
	if res.Error != nil {
		return Coupon{}, res.Error
	}
	if res.RowsAffected == 0 { // no such code, used up or expired
		return Coupon{}, ErrNotValid
	}
	return c, nil
}
