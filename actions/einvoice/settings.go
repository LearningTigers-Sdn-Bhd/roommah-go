package einvoice

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/core"
	"app/features"
	"app/integrations/myinvois"
	"app/models"
	"app/services"
)

var ErrUnavailable = errors.New("Complete the MyInvois connection and supplier details in E-invoicing settings.")
var ErrLiveConfirmation = errors.New("Confirm that new documents should be filed with the live MyInvois service.")
var ErrDocument = errors.New("This folio has no eligible closed sale to report.")
var ErrCompanyBuyer = errors.New("Save the company's TIN, business registration number and billing address before submitting.")
var ErrBuyer = errors.New("Save the guest's statutory tax details and identity document before submitting.")
var ErrOperationPending = errors.New("MyInvois is still checking this document.")
var ErrNothingToCancel = errors.New("Only a validated document within the 72-hour window and without an active note can be cancelled.")
var ErrNothingToCredit = errors.New("Select a validated document and enter an amount within its remaining credit.")
var ErrMonth = errors.New("Select a month that has ended.")

type SettingsInput struct {
	SupplierName        string
	SupplierTIN         string
	SupplierBRN         string
	SupplierStreet      string
	SupplierCity        string
	SupplierPostcode    string
	SupplierState       string
	SupplierEmail       string
	SupplierPhone       string
	Enabled             bool
	SendOnClose         bool
	Consolidate         bool
	Sandbox             bool
	ConfirmLive         bool
	ClientID            string
	Secret              string
	Certificate         string
	SigningKey          string
	MSIC                string
	BusinessDescription string
	SSTNumber           string
	TourismTaxNumber    string
}

func Enabled(ctx context.Context, p *models.Property) (bool, error) {
	return feature.For(p).Active(ctx, features.EInvoicing)
}

func Settings(ctx context.Context, propertyID int64) (models.EInvoiceSetting, error) {
	value, err := model.Query[models.EInvoiceSetting]().WhereEq("property_id", propertyID).First(ctx)
	if db.IsNotFound(err) {
		return models.EInvoiceSetting{PropertyID: propertyID, Sandbox: true}, nil
	}
	return value, err
}

func Ready(ctx context.Context, p *models.Property, settings models.EInvoiceSetting) bool {
	gateway := services.From(ctx).MyInvois
	return settings.Enabled && settings.HasCredentials() && gateway != nil && gateway.Available(settings.Sandbox) &&
		len(SupplierGaps(p, settings)) == 0
}

func SaveSettings(ctx context.Context, p *models.Property, actor *models.User, f SettingsInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockPropertyTx(ctx, p.ID); err != nil {
			return err
		}
		previous, err := Settings(ctx, p.ID)
		if err != nil {
			return err
		}
		settings := previous
		if err := applySettings(ctx, &settings, f); err != nil {
			return err
		}
		if settings.Enabled {
			if err := validateSupplier(ctx, p, settings); err != nil {
				return err
			}
			if !Ready(ctx, p, settings) {
				return ErrUnavailable
			}
		}
		if settings.Enabled && settings.EnabledAt == nil {
			settings.EnabledAt = new(date.Now(ctx))
		}
		if settings.ID == 0 {
			err = model.Create(ctx, &settings)
		} else {
			err = model.Save(ctx, &settings)
		}
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, &p.ID, actor, "einvoice.settings_saved", "e_invoice_setting", settings.ID,
			map[string]any{"enabled": settings.Enabled, "sandbox": settings.Sandbox})
	})
}

func applySettings(ctx context.Context, s *models.EInvoiceSetting, f SettingsInput) error {
	changedEnvironment := s.Sandbox != f.Sandbox
	if !f.Sandbox && (s.ID == 0 || changedEnvironment) && !f.ConfirmLive {
		return ErrLiveConfirmation
	}
	if changedEnvironment {
		s.ClientIDEncrypted, s.SecretEncrypted, s.LastTestedAt = "", "", nil
	}
	s.Enabled, s.SendOnClose, s.Consolidate, s.Sandbox = f.Enabled, f.SendOnClose, f.Consolidate, f.Sandbox
	s.SupplierName = strings.TrimSpace(f.SupplierName)
	s.SupplierTIN = strings.TrimSpace(f.SupplierTIN)
	s.SupplierBRN = strings.TrimSpace(f.SupplierBRN)
	s.SupplierStreet = strings.TrimSpace(f.SupplierStreet)
	s.SupplierCity = strings.TrimSpace(f.SupplierCity)
	s.SupplierPostcode = strings.TrimSpace(f.SupplierPostcode)
	s.SupplierState = strings.TrimSpace(f.SupplierState)
	s.SupplierEmail = strings.TrimSpace(f.SupplierEmail)
	s.SupplierPhone = strings.TrimSpace(f.SupplierPhone)
	s.MSIC, s.BusinessDescription = strings.TrimSpace(f.MSIC), strings.TrimSpace(f.BusinessDescription)
	s.SSTNumber, s.TourismTaxNumber = strings.TrimSpace(f.SSTNumber), strings.TrimSpace(f.TourismTaxNumber)
	for _, secret := range []struct {
		value string
		field *string
	}{
		{f.ClientID, &s.ClientIDEncrypted}, {f.Secret, &s.SecretEncrypted},
		{f.Certificate, &s.CertificateEncrypted}, {f.SigningKey, &s.SigningKeyEncrypted},
	} {
		if strings.TrimSpace(secret.value) == "" {
			continue
		}
		encrypted, err := crypt.EncryptString(ctx, strings.TrimSpace(secret.value))
		if err != nil {
			return err
		}
		*secret.field = encrypted
		s.LastTestedAt = nil
	}
	if s.CertificateEncrypted != "" && s.SigningKeyEncrypted != "" {
		_, err := signer(ctx, *s)
		return err
	}
	return nil
}

func Connect(ctx context.Context, p *models.Property, actor *models.User) error {
	settings, err := Settings(ctx, p.ID)
	if err != nil {
		return err
	}
	gateway, creds, err := provider(ctx, settings, settings.Sandbox)
	if err == nil {
		_, err = gateway.Login(ctx, creds)
	}
	if err == nil {
		_, err = db.Exec(ctx, "update e_invoice_settings set last_tested_at = ? where property_id = ? and client_id_encrypted = ? and secret_encrypted = ?",
			date.Now(ctx), p.ID, settings.ClientIDEncrypted, settings.SecretEncrypted)
	}
	return errors.Join(err, core.LogActivity(ctx, &p.ID, actor, "einvoice.connection_tested", "e_invoice_setting", settings.ID,
		map[string]any{"success": err == nil}))
}

func provider(ctx context.Context, s models.EInvoiceSetting, sandbox bool) (myinvois.Gateway, myinvois.Credentials, error) {
	gateway := services.From(ctx).MyInvois
	if gateway == nil || !gateway.Available(sandbox) || s.Sandbox != sandbox ||
		s.ClientIDEncrypted == "" || s.SecretEncrypted == "" {
		return nil, myinvois.Credentials{}, ErrUnavailable
	}
	id, err := crypt.DecryptString(ctx, s.ClientIDEncrypted)
	if err != nil {
		return nil, myinvois.Credentials{}, ErrUnavailable
	}
	secret, err := crypt.DecryptString(ctx, s.SecretEncrypted)
	if err != nil {
		return nil, myinvois.Credentials{}, ErrUnavailable
	}
	return gateway, myinvois.Credentials{ClientID: id, Secret: secret, Sandbox: sandbox}, nil
}

func signer(ctx context.Context, s models.EInvoiceSetting) (myinvois.Signer, error) {
	cert, err := crypt.DecryptString(ctx, s.CertificateEncrypted)
	if err != nil {
		return myinvois.Signer{}, ErrUnavailable
	}
	key, err := crypt.DecryptString(ctx, s.SigningKeyEncrypted)
	if err != nil {
		return myinvois.Signer{}, ErrUnavailable
	}
	return myinvois.NewSigner(cert, key, date.Now(ctx))
}

func lockPropertyTx(ctx context.Context, propertyID int64) error {
	_, err := db.SelectOne[int64](ctx, "select id from properties where id = ? for update", propertyID)
	return err
}

func validateSupplier(ctx context.Context, p *models.Property, s models.EInvoiceSetting) error {
	gaps := SupplierGaps(p, s)
	codes, err := db.Select[string](ctx, "select upper(code) from taxes where property_id = ? and enabled", p.ID)
	if err != nil {
		return err
	}
	for _, code := range codes {
		switch {
		case code == "SST" && s.SSTNumber == "":
			gaps = append(gaps, "SST registration")
		case (code == "TTX" || code == "TOURISM_TAX") && s.TourismTaxNumber == "":
			gaps = append(gaps, "tourism tax registration")
		}
	}
	if len(gaps) > 0 {
		return fmt.Errorf("%w Missing: %s.", ErrUnavailable, strings.Join(gaps, ", "))
	}
	return nil
}
