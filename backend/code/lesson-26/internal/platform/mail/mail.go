// Package mail sends email. The app only knows the Sender interface. In
// development Console prints each email in the terminal; a real sender
// (SMTP, or an email service's API) can take its place later, and no other
// code changes.
package mail

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

type Message struct {
	To      string
	Subject string
	Body    string
}

type Sender interface {
	Send(ctx context.Context, m Message) error
}

// Console "sends" an email by printing it, so you can copy the link from
// the terminal. With OutboxFile set (development only) it also adds each
// email to that file as one JSON line, so a script can read the link.
type Console struct {
	From       string
	Out        io.Writer
	OutboxFile string
}

func (c Console) Send(_ context.Context, m Message) error {
	_, err := fmt.Fprintf(c.Out, "\n----- email -----\nFrom:    %s\nTo:      %s\nSubject: %s\n\n%s-----------------\n\n",
		c.From, m.To, m.Subject, m.Body)
	if err != nil || c.OutboxFile == "" {
		return err
	}
	return c.appendOutbox(m)
}

// appendOutbox writes {"time", "from", "to", "subject", "body"} and a
// newline at the end of OutboxFile. O_APPEND makes each write land at the
// end, so two emails sent at the same moment do not mix.
func (c Console) appendOutbox(m Message) error {
	f, err := os.OpenFile(c.OutboxFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	line := struct {
		Time    time.Time `json:"time"`
		From    string    `json:"from"`
		To      string    `json:"to"`
		Subject string    `json:"subject"`
		Body    string    `json:"body"`
	}{time.Now(), c.From, m.To, m.Subject, m.Body}
	return errors.Join(json.NewEncoder(f).Encode(line), f.Close())
}
