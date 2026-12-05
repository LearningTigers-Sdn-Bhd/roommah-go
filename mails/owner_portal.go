package mails

import "go.laravel.com/mail"

type OwnerPortalLinkInvitation struct {
	PropertyName  string
	UnitOwnerName string
	PortalURL     string
}

func (m OwnerPortalLinkInvitation) Build() mail.Message {
	return mail.Message{
		Subject: "Owner portal invitation from " + m.PropertyName,
		View:    "mails.owner-portal",
		Data: map[string]any{
			"PropertyName": m.PropertyName,
			"Title":        "Owner portal invitation",
			"Body":         m.PropertyName + " invited you to connect your owner portal account for " + m.UnitOwnerName + ". Sign in to review and accept or decline this link.",
			"ActionLabel":  "Open owner portal",
			"ActionURL":    m.PortalURL,
		},
	}
}

type OwnerPortalWelcome struct {
	PropertyName  string
	UnitOwnerName string
	LoginURL      string
}

func (m OwnerPortalWelcome) Build() mail.Message {
	return mail.Message{
		Subject: "Your owner portal access for " + m.PropertyName,
		View:    "mails.owner-portal",
		Data: map[string]any{
			"PropertyName": m.PropertyName,
			"Title":        "Your owner portal is ready",
			"Body":         m.PropertyName + " created an owner portal login for " + m.UnitOwnerName + ". Sign in with the temporary password shared by your operator and change it after signing in.",
			"ActionLabel":  "Sign in to owner portal",
			"ActionURL":    m.LoginURL,
		},
	}
}
