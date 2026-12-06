package platform_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"

	"app/actions/access"
	"app/bootstrap"
	"app/mails"
)

func TestSensitiveMailLoggerWritesDeliveryMetadataOnly(t *testing.T) {
	var output bytes.Buffer
	options := bootstrap.Options()
	options.Mailers = map[string]mail.Transport{"log": mails.MetadataLog{Logger: slog.New(slog.NewJSONHandler(&output, nil))}}
	client := laraveltest.New(t, options, laraveltest.Env(map[string]string{
		"APP_ENV": "testing", "MAIL_MAILER": "log", "OTEL_SDK_DISABLED": "true",
	}))
	destination := mail.Addr("private-recipient@example.test", "Private Recipient")
	canary := "SENSITIVE-CONTENT-MARKER"
	cases := []struct {
		kind     string
		mailable mail.Mailable
	}{
		{"access.NewDeviceCodeMail", access.NewDeviceCodeMail{Code: canary}},
		{"auth.ResetPasswordEmail", auth.ResetPasswordEmail{URL: "https://example.test/reset/" + canary}},
		{"auth.VerificationEmail", auth.VerificationEmail{URL: "https://example.test/verify/" + canary}},
		{"mails.FirstOwnerInvitation", mails.FirstOwnerInvitation{AcceptURL: "https://example.test/invitation/" + canary}},
		{"mails.PartnerInvitation", mails.PartnerInvitation{AcceptURL: "https://example.test/partner-invitations/" + canary}},
		{"mail.Message", mail.Message{Subject: "Temporary password", Text: canary}},
		{"mails.BookingConfirmation", mails.BookingConfirmation{GuestEmailPayload: mails.GuestEmailPayload{
			Subject: "Your booking", ActionLabel: "Open guest stay", ActionURL: "https://example.test/guest/" + canary,
		}}},
	}
	for _, tc := range cases {
		output.Reset()
		if err := mail.To(destination).Send(client.Context(), tc.mailable); err != nil {
			t.Fatalf("send %s: %v", tc.kind, err)
		}
		line := output.String()
		for _, unexpected := range []string{canary, destination.Email, destination.Name, "subject", "html"} {
			if strings.Contains(line, unexpected) {
				t.Errorf("%s logger included forbidden field or content %q", tc.kind, unexpected)
			}
		}
		for _, expected := range []string{tc.kind, "example.test", "message_id", `"time"`, "sensitive mail logged"} {
			if !strings.Contains(line, expected) {
				t.Errorf("%s logger omitted %s", tc.kind, expected)
			}
		}
	}
}
