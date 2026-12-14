package jobs

import (
	"context"
	"log/slog"

	"github.com/riverqueue/river"

	"shopapi/internal/platform/mail"
)

// SendEmail is the job "send this email". The whole message is in the
// job (the args column of river_job), so the worker needs nothing else.
type SendEmail struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func (SendEmail) Kind() string { return "send_email" }

// InsertOpts: a mail server can be down for a while. Try 5 times, waiting
// longer each time (River waits attempt^4 seconds: 1 s, 16 s, 81 s,
// 256 s), then give up (state discarded).
func (SendEmail) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 5}
}

// EmailWorker does SendEmail jobs.
type EmailWorker struct {
	river.WorkerDefaults[SendEmail]
	Mail mail.Sender
}

func (w *EmailWorker) Work(ctx context.Context, job *river.Job[SendEmail]) error {
	m := mail.Message{To: job.Args.To, Subject: job.Args.Subject, Body: job.Args.Body}
	if err := w.Mail.Send(ctx, m); err != nil {
		// Returning the error tells River to try again later.
		slog.Warn("email not sent", "job_id", job.ID, "attempt", job.Attempt, "max_attempts", job.MaxAttempts, "err", err)
		return err
	}
	slog.Info("email sent", "job_id", job.ID, "attempt", job.Attempt, "subject", job.Args.Subject)
	return nil
}
