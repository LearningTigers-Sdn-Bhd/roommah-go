package mails

import "go.laravel.com/mail"

type FirstOwnerInvitation struct {
	PropertyName string
	OwnerName    string
	AcceptURL    string `json:"-"`
}

func (m FirstOwnerInvitation) Build() mail.Message {
	return mail.Message{
		Subject: "Set up " + m.PropertyName + " on Roommah",
		View:    "mails.owner-portal",
		Data: map[string]any{
			"PropertyName": m.PropertyName,
			"Title":        "Set up your property",
			"Body":         m.greeting() + "You have been invited to own and configure " + m.PropertyName + " in Roommah. Accept the invitation and choose a password within seven days.",
			"ActionLabel":  "Accept invitation",
			"ActionURL":    m.AcceptURL,
		},
	}
}

func (m FirstOwnerInvitation) greeting() string {
	if m.OwnerName == "" {
		return ""
	}
	return "Hi " + m.OwnerName + ". "
}
