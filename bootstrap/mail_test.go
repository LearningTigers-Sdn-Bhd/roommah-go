package bootstrap

import (
	"strings"
	"testing"

	"go.laravel.com/config"
)

func TestProductionRequiresDeliveryMailer(t *testing.T) {
	cfg := config.Default()
	cfg.App.Env, cfg.Mail.Mailer = config.Production, "log"
	if err := validateMailConfiguration(cfg); err == nil || !strings.Contains(err.Error(), "MAIL_MAILER=log") {
		t.Fatalf("expected startup to reject the production log mailer, got %v", err)
	}
	cfg.Mail.Mailer = "resend"
	if err := validateMailConfiguration(cfg); err != nil {
		t.Fatal(err)
	}
	cfg.App.Env, cfg.Mail.Mailer = config.Local, "log"
	if err := validateMailConfiguration(cfg); err != nil {
		t.Fatal(err)
	}
}
