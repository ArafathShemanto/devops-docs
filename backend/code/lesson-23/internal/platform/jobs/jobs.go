// Package jobs does work in the background (Lesson 23): a request puts a
// job in the queue and answers at once; a worker does the job a moment
// later, and tries again if it fails. The queue is River, and it lives in
// PostgreSQL (the river_job table), next to the shop's own data.
package jobs

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"gorm.io/gorm"
)

// Queue adds jobs, and once started, works them.
type Queue struct {
	river *river.Client[*sql.Tx]
}

// New makes the queue on the app's own *sql.DB, the one GORM uses.
// database/sql can't LISTEN for PostgreSQL's notifications, so River looks
// for new jobs every second instead (poll only mode).
func New(sqlDB *sql.DB, workers *river.Workers, periodic ...*river.PeriodicJob) (*Queue, error) {
	c, err := river.NewClient(riverdatabasesql.New(sqlDB), &river.Config{
		Queues:       map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}},
		Workers:      workers,
		PeriodicJobs: periodic,
		Logger:       slog.Default(),
	})
	if err != nil {
		return nil, err
	}
	return &Queue{river: c}, nil
}

// Start runs the workers until Stop.
func (q *Queue) Start(ctx context.Context) error { return q.river.Start(ctx) }

// Stop takes no new jobs and waits for the running ones to finish (or for
// ctx to end).
func (q *Queue) Stop(ctx context.Context) error { return q.river.Stop(ctx) }

// EnqueueTx adds a job inside tx, the caller's GORM transaction. The job
// row is written by the same transaction as the caller's own rows: if the
// transaction rolls back, the job was never there. No email about an order
// that doesn't exist, and no order without its email.
func (q *Queue) EnqueueTx(ctx context.Context, tx *gorm.DB, args river.JobArgs) error {
	sqlTx, ok := tx.Statement.ConnPool.(*sql.Tx)
	if !ok {
		return errors.New("jobs: EnqueueTx needs a transaction (call it inside db.Transaction)")
	}
	_, err := q.river.InsertTx(ctx, sqlTx, args, nil)
	return err
}

// Enqueue adds a job on its own, for work that belongs to no database
// change.
func (q *Queue) Enqueue(ctx context.Context, args river.JobArgs) error {
	_, err := q.river.Insert(ctx, args, nil)
	return err
}

// Every makes a periodic job: args goes into the queue every d, and once
// right after start.
func Every(d time.Duration, args river.JobArgs) *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(d),
		func() (river.JobArgs, *river.InsertOpts) { return args, nil },
		&river.PeriodicJobOpts{RunOnStart: true})
}
