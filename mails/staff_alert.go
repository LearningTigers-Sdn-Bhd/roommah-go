package mails

import "go.laravel.com/mail"

type StaffAlert struct {
	PropertyName string
	Title        string
	Body         string
	ActionLabel  string
	ActionURL    string
}

func (m StaffAlert) Build() mail.Message {
	return mail.Message{
		Subject: m.Title,
		View:    "mails.staff-alert",
		Data:    m,
	}
}
