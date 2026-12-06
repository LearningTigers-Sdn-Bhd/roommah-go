package mails

import "go.laravel.com/mail"

type PartnerInvitation struct {
	PartnerName string
	AcceptURL   string `json:"-"`
}

func (m PartnerInvitation) Build() mail.Message {
	return mail.Message{
		Subject: "Join Roommah as a partner",
		View:    "mails.owner-portal",
		Data: map[string]any{
			"PropertyName": m.PartnerName, "Title": "Set up your partner account",
			"Body":        "Accept this invitation within seven days to set up your partner account and help onboard properties.",
			"ActionLabel": "Accept invitation", "ActionURL": m.AcceptURL,
		},
	}
}
