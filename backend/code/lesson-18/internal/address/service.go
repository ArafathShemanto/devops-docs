package address

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrNotFound = errors.New("address not found")

// Service never looks at an address by id alone. Every method takes
// ownerID, the logged-in user, and every query says
//
//	WHERE id = ? AND user_id = ?
//
// so somebody else's address is simply not found.
type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) List(ctx context.Context, ownerID int64) ([]Address, error) {
	var as []Address
	err := s.db.WithContext(ctx).Where("user_id = ?", ownerID).Order("id").Find(&as).Error
	return as, err
}

func (s *Service) Get(ctx context.Context, ownerID, id int64) (Address, error) {
	var a Address
	err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, ownerID).First(&a).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Address{}, ErrNotFound
	}
	return a, err
}

func (s *Service) Create(ctx context.Context, ownerID int64, f Fields) (Address, error) {
	a := Address{UserID: ownerID, Name: f.Name, Phone: f.Phone, Line: f.Line, City: f.City}
	err := s.db.WithContext(ctx).Create(&a).Error
	return a, err
}

func (s *Service) Update(ctx context.Context, ownerID, id int64, f Fields) (Address, error) {
	var a Address
	res := s.db.WithContext(ctx).Model(&a).Clauses(clause.Returning{}).
		Where("id = ? AND user_id = ?", id, ownerID).
		Updates(map[string]any{"name": f.Name, "phone": f.Phone, "line": f.Line, "city": f.City})
	if res.Error != nil {
		return Address{}, res.Error
	}
	if res.RowsAffected == 0 {
		return Address{}, ErrNotFound
	}
	return a, nil
}

func (s *Service) Delete(ctx context.Context, ownerID, id int64) error {
	res := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, ownerID).Delete(&Address{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
