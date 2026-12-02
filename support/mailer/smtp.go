package mailer

import (
	"context"
	"fmt"
	"net"
	"net/smtp"

	"go.laravel.com/mail"
)

// SMTP is a mail transport for any SMTP server, such as Mailpit locally or Mailtrap's sandbox...
type SMTP struct {
	Host     string
	Port     string
	Username string
	Password string
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	var auth smtp.Auth
	if s.Username != "" {
		auth = smtp.PlainAuth("", s.Username, s.Password, s.Host)
	}

	if err := smtp.SendMail(net.JoinHostPort(s.Host, s.Port), auth, email.From.Email, recipients(email), message); err != nil {
		return fmt.Errorf("smtp send: %w", err)
	}

	return nil
}

func recipients(email *mail.Email) []string {
	var addresses []string
	for _, group := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, address := range group {
			addresses = append(addresses, address.Email)
		}
	}

	return addresses
}
