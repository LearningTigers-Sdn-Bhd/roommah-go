package access

import (
	"fmt"

	"go.laravel.com/mail"
)

type NewDeviceCodeMail struct {
	UserName     string
	Code         string `json:"-"`
	Device       string
	IPAddress    string
	ValidMinutes int
}

func (m NewDeviceCodeMail) Build() mail.Message {
	return mail.Message{
		Subject:  fmt.Sprintf("%s is your Roommah sign-in code", m.Code),
		View:     "mails.new-device-code",
		TextView: "mails.new-device-code",
		Data:     m,
	}
}
