package bootstrap

import (
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/mails"
)

func registerMailers(registrar *laravel.Registrar) error {
	cfg := registrar.Config()
	if err := validateMailConfiguration(cfg); err != nil {
		return err
	}
	registrar.Mailer("log", mails.MetadataLog{})
	registrar.Mailer("smtp", mails.LocalSMTP{Address: registrar.Env().String("MAIL_SMTP_ADDRESS", "127.0.0.1:1025")})
	return nil
}

func validateMailConfiguration(cfg *config.Config) error {
	if cfg.App.Env == config.Production && cfg.Mail.Mailer == "log" {
		return fmt.Errorf("Roommah cannot start in production with MAIL_MAILER=log. Configure a delivery mailer such as resend or ses")
	}
	return nil
}
