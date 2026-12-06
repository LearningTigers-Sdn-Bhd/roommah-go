package mails

import (
	"context"
	"fmt"
	"net"
	"net/smtp"
	"time"

	"go.laravel.com/mail"
)

type LocalSMTP struct {
	Address string
}

func (t LocalSMTP) Send(ctx context.Context, email *mail.Email) error {
	host, _, err := net.SplitHostPort(t.Address)
	if err != nil {
		return fmt.Errorf("local SMTP address: %w", err)
	}
	body, err := email.MIME(ctx)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", t.Address)
	if err != nil {
		return err
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.Mail(email.From.Email); err != nil {
		return err
	}
	for _, recipients := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, addr := range recipients {
			if err := client.Rcpt(addr.Email); err != nil {
				return err
			}
		}
	}
	data, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := data.Write(body); err != nil {
		return err
	}
	if err := data.Close(); err != nil {
		return err
	}
	return client.Quit()
}
