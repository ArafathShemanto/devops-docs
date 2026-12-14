package order

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"gorm.io/gorm"
)

// ExpireUnpaid is the job "cancel the orders that waited too long for
// their payment". main queues it every minute (Lesson 23). Their stock
// goes back on the shelf for other buyers.
type ExpireUnpaid struct{}

func (ExpireUnpaid) Kind() string { return "expire_unpaid_orders" }

type ExpireWorker struct {
	river.WorkerDefaults[ExpireUnpaid]
	DB  *gorm.DB
	TTL time.Duration // ORDER_PAYMENT_TTL: how long an order may wait
}

func (w *ExpireWorker) Work(ctx context.Context, job *river.Job[ExpireUnpaid]) error {
	var ids []int64
	err := w.DB.WithContext(ctx).Model(&Order{}).
		Where("status = ? AND created_at < ?", PendingPayment, time.Now().Add(-w.TTL)).
		Order("id").Pluck("id", &ids).Error
	if err != nil {
		return err
	}
	var done []int64
	for _, id := range ids {
		// The same Move as a person's cancel: stock back and an audit row
		// (actor empty: the system). Its WHERE status = 'pending_payment'
		// decides a race with a payment arriving right now: if the payment
		// won, Move changes nothing (ErrChanged) and we leave the order.
		err := w.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return Move(tx, 0, id, PendingPayment, Cancelled)
		})
		if errors.Is(err, ErrChanged) {
			continue
		}
		if err != nil {
			return err // River tries the whole job again later
		}
		done = append(done, id)
	}
	if len(done) > 0 {
		slog.Info("unpaid orders cancelled", "count", len(done), "order_ids", done, "older_than", w.TTL.String())
	}
	return nil
}
