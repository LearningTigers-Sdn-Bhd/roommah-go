package mails

import (
	"strings"

	"go.laravel.com/mail"
)

type GuestEmailPayload struct {
	PropertyName   string
	Subject        string
	Body           string
	Reference      string
	BookingCode    *string
	UnitName       string
	ArrivalDate    string
	DepartureDate  string
	Amount         string
	DoorCode       string
	DoorCodeWindow string
	ActionLabel    string
	ActionURL      string
	StayURL        string
	ReplyToEmail   string
	DeliveryRef    string
}

func (p GuestEmailPayload) Paragraphs() []string {
	parts := strings.Split(strings.ReplaceAll(p.Body, "\r\n", "\n"), "\n\n")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func (p GuestEmailPayload) buildMessage() mail.Message {
	msg := mail.Message{
		Subject: p.Subject,
		View:    "mails.guest-email",
		Data:    p,
		Tags:    deliveryTags(p.DeliveryRef),
	}
	if p.ReplyToEmail != "" {
		msg.ReplyTo = []mail.Address{mail.Addr(p.ReplyToEmail, p.PropertyName)}
	}
	return msg
}

type BookingConfirmation struct {
	GuestEmailPayload
}

func (m BookingConfirmation) Build() mail.Message { return m.buildMessage() }

type PreArrival struct {
	GuestEmailPayload
}

func (m PreArrival) Build() mail.Message { return m.buildMessage() }

type CheckInDetails struct {
	GuestEmailPayload
}

func (m CheckInDetails) Build() mail.Message { return m.buildMessage() }

type Receipt struct {
	GuestEmailPayload
}

func (m Receipt) Build() mail.Message { return m.buildMessage() }

type BookingCancellation struct {
	GuestEmailPayload
}

func (m BookingCancellation) Build() mail.Message { return m.buildMessage() }
