package mails

import "go.laravel.com/mail"

type CompanyLinkInvitation struct {
	PropertyName string
	CompanyName  string
	PortalURL    string
}

func (m CompanyLinkInvitation) Build() mail.Message {
	return mail.Message{
		Subject: "Company portal invitation from " + m.PropertyName,
		View:    "mails.owner-portal",
		Data: map[string]any{
			"PropertyName": m.PropertyName,
			"Title":        "Company portal invitation",
			"Body":         m.PropertyName + " invited you to manage bookings and statements for " + m.CompanyName + ". Sign in to review the invitation.",
			"ActionLabel":  "Open company portal",
			"ActionURL":    m.PortalURL,
		},
	}
}
