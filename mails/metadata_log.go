package mails

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	"go.laravel.com/mail"
)

type MetadataLog struct {
	Logger *slog.Logger
}

var sensitiveMailTypes = map[string]bool{
	"access.NewDeviceCodeMail":        true,
	"auth.ResetPasswordEmail":         true,
	"auth.VerificationEmail":          true,
	"mails.FirstOwnerInvitation":      true,
	"mails.PartnerInvitation":         true,
	"mails.OwnerPortalLinkInvitation": true,
	"mails.OwnerPortalWelcome":        true,
	"mails.BookingConfirmation":       true,
	"mails.AgentPaymentReminder":      true,
	"mails.PreArrival":                true,
	"mails.CheckInDetails":            true,
	"mails.BookingCancellation":       true,
	"mails.Receipt":                   true,
	"mail.Message":                    true,
}

func (t MetadataLog) Send(ctx context.Context, email *mail.Email) error {
	logger := t.Logger
	if logger == nil {
		logger = slog.Default()
	}
	kind := strings.TrimPrefix(email.MailableName, "*")
	message := "mail logged"
	if sensitiveMailTypes[kind] {
		message = "sensitive mail logged"
	}
	var domains []string
	for _, recipients := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, addr := range recipients {
			if i := strings.LastIndexByte(addr.Email, '@'); i >= 0 {
				domains = append(domains, strings.ToLower(addr.Email[i+1:]))
			}
		}
	}
	slices.Sort(domains)
	logger.InfoContext(ctx, message, "mail_type", kind, "recipient_domains", slices.Compact(domains), "message_id", email.ID)
	return nil
}
