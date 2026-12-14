// Package mail sends email. The app only knows the Sender interface. In
// development Console prints each email in the terminal; a real sender
// (SMTP, or an email service's API) can take its place later, and no other
// code changes.
package mail

import (
	"context"
	"fmt"
	"io"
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
// the terminal.
type Console struct {
	From string
	Out  io.Writer
}

func (c Console) Send(_ context.Context, m Message) error {
	_, err := fmt.Fprintf(c.Out, "\n----- email -----\nFrom:    %s\nTo:      %s\nSubject: %s\n\n%s-----------------\n\n",
		c.From, m.To, m.Subject, m.Body)
	return err
}
