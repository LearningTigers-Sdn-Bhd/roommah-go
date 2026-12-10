package mails

import "go.laravel.com/mail"

type OnboardingMail struct {
	PropertyName string
	Title        string
	Body         string
	ActionLabel  string
	ActionURL    string
	DeliveryRef  string
}

func (m OnboardingMail) Build() mail.Message {
	return mail.Message{
		Subject: m.Title,
		View:    "mails.owner-portal",
		Data:    m,
		Tags:    deliveryTags(m.DeliveryRef),
	}
}
