package task

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Repository is everything the service needs from the database. The service
// only knows this interface, so tests can hand it a fake.
type Repository interface {
	List(ctx context.Context, q ListQuery) ([]Task, int64, error)
	Get(ctx context.Context, id int64) (Task, error)
	Create(ctx context.Context, t Task) (Task, error)
	Update(ctx context.Context, t Task) (Task, error)
	Delete(ctx context.Context, id int64) error
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) List(ctx context.Context, q ListQuery) ([]Task, int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&Task{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	tasks := []Task{}
	err := r.db.WithContext(ctx).
		Order(clause.OrderByColumn{Column: clause.Column{Name: q.Sort}, Desc: q.Desc}).
		Order("id").
		Offset(q.Offset()).Limit(q.PerPage).
		Find(&tasks).Error
	return tasks, total, err
}

func (r *gormRepository) Get(ctx context.Context, id int64) (Task, error) {
	var t Task
	err := r.db.WithContext(ctx).First(&t, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Task{}, fmt.Errorf("%w: id %d", ErrNotFound, id)
	}
	return t, err
}

func (r *gormRepository) Create(ctx context.Context, t Task) (Task, error) {
	err := r.db.WithContext(ctx).Create(&t).Error // fills ID and CreatedAt
	return t, err
}

func (r *gormRepository) Update(ctx context.Context, t Task) (Task, error) {
	var out Task
	res := r.db.WithContext(ctx).Model(&out).
		Clauses(clause.Returning{}).
		Where("id = ?", t.ID).
		Updates(map[string]any{"title": t.Title, "done": t.Done}) // a map, so false is written too
	if res.Error != nil {
		return Task{}, res.Error
	}
	if res.RowsAffected == 0 {
		return Task{}, fmt.Errorf("%w: id %d", ErrNotFound, t.ID)
	}
	return out, nil
}

func (r *gormRepository) Delete(ctx context.Context, id int64) error {
	res := r.db.WithContext(ctx).Delete(&Task{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("%w: id %d", ErrNotFound, id)
	}
	return nil
}
