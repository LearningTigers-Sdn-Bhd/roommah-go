package mails

import "go.laravel.com/mail"

type FirstOwnerInvitation struct {
	PropertyName string
	AcceptURL    string `json:"-"`
}

func (m FirstOwnerInvitation) Build() mail.Message {
	return mail.Message{
		Subject: "Set up " + m.PropertyName + " on Roommah",
		View:    "mails.owner-portal",
		Data: map[string]any{
			"PropertyName": m.PropertyName,
			"Title":        "Set up your property",
			"Body":         "You have been invited to own and configure " + m.PropertyName + " in Roommah. Accept the invitation and choose a password within seven days.",
			"ActionLabel":  "Accept invitation",
			"ActionURL":    m.AcceptURL,
		},
	}
}
