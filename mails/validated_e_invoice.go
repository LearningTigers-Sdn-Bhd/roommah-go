package mails

import "go.laravel.com/mail"

type ValidatedEInvoice struct {
	GuestEmailPayload
}

func (m ValidatedEInvoice) Build() mail.Message { return m.buildMessage() }
