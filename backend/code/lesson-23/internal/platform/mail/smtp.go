package mail

import (
	"context"
	"fmt"
	"net"
	netmail "net/mail"
	"net/smtp"
)

// SMTP sends through a mail server (Lesson 23): your email provider's,
// with SMTP_HOST, SMTP_PORT, SMTP_USER and SMTP_PASSWORD from .env.
type SMTP struct {
	Addr     string // host:port
	From     string // like "Shop <no-reply@shop.test>"
	User     string // empty: the server needs no login
	Password string
}

func (s SMTP) Send(_ context.Context, m Message) error {
	from, err := netmail.ParseAddress(s.From)
	if err != nil {
		return fmt.Errorf("MAIL_FROM: %w", err)
	}
	var auth smtp.Auth
	if s.User != "" {
		host, _, _ := net.SplitHostPort(s.Addr)
		auth = smtp.PlainAuth("", s.User, s.Password, host) // only over TLS or to localhost
	}
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s", s.From, m.To, m.Subject, m.Body)
	// SendMail switches to TLS (STARTTLS) when the server offers it.
	return smtp.SendMail(s.Addr, auth, from.Address, []string{m.To}, []byte(msg))
}
