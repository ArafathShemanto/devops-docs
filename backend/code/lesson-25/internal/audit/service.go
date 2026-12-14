package audit

import (
	"context"

	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// List returns the newest records first, at most 50. A targetType (and a
// targetID) narrows it to one kind of thing (or one thing).
func (s *Service) List(ctx context.Context, targetType string, targetID int64) ([]Record, error) {
	q := s.db.WithContext(ctx).Order("id DESC").Limit(50)
	if targetType != "" {
		q = q.Where("target_type = ?", targetType)
	}
	if targetID != 0 {
		q = q.Where("target_id = ?", targetID)
	}
	var rs []Record
	err := q.Find(&rs).Error
	return rs, err
}
