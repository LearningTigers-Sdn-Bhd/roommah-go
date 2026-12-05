package einvoice

import (
	"context"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

type GuestTaxInput struct {
	TIN            string
	DocumentType   models.IdentityDocumentType
	DocumentNumber string
	Street         string
	City           string
	Country        string
	Region         string
	Postcode       string
}

func SetGuestTaxDetails(ctx context.Context, p *models.Property, actor *models.User, guestID int64, f GuestTaxInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		guest, err := db.SelectOne[models.Guest](ctx, "select * from guests where property_id = ? and id = ? for update", p.ID, guestID)
		if err != nil {
			return err
		}
		if guest.IsAnonymized() {
			return ledger.ErrGuestAnonymized
		}
		if err := applyGuestTaxInput(ctx, &guest, f); err != nil {
			return err
		}
		if strings.TrimSpace(f.DocumentNumber) != "" {
			if err := saveTaxIdentity(ctx, p, actor, guestID, f); err != nil {
				return err
			}
		}
		if err := model.Save(ctx, &guest); err != nil {
			return err
		}
		return core.LogActivity(ctx, &p.ID, actor, "guest.tax_details_saved", "guest", guestID, nil)
	})
}

func applyGuestTaxInput(ctx context.Context, guest *models.Guest, f GuestTaxInput) error {
	tin := strings.ToUpper(strings.TrimSpace(f.TIN))
	if tin != "" {
		if !tinPattern.MatchString(tin) || strings.HasPrefix(tin, "EI") {
			return ErrBuyer
		}
		encrypted, err := crypt.EncryptString(ctx, tin)
		if err != nil {
			return err
		}
		guest.TaxNumberEncrypted = &encrypted
	}
	country := strings.ToUpper(strings.TrimSpace(f.Country))
	if country != "" && (len(country) != 2 || iso3(country) == "") {
		return ErrBuyer
	}
	guest.AddressLine1 = core.TrimOptional(&f.Street)
	guest.City = core.TrimOptional(&f.City)
	guest.CountryCode = core.TrimOptional(&country)
	guest.BillingState = core.TrimOptional(&f.Region)
	guest.BillingPostcode = core.TrimOptional(&f.Postcode)
	return nil
}

func saveTaxIdentity(ctx context.Context, p *models.Property, actor *models.User, guestID int64, f GuestTaxInput) error {
	if f.DocumentType != models.DocMyKad && f.DocumentType != models.DocPassport {
		return ErrBuyer
	}
	blind := ledger.ComputeIdentityBlindIndex(ctx, ledger.NormalizeIdentityNumber(f.DocumentNumber))
	exists, err := db.SelectOne[bool](ctx, `
        select exists (select 1 from guest_identity_documents where property_id = ? and guest_id = ?
        and doc_type = ? and number_blind_index = ?)
    `, p.ID, guestID, f.DocumentType, blind)
	if err != nil || exists {
		return err
	}
	_, err = ledger.AddIdentityDocument(ctx, p, actor, guestID, ledger.IdentityDocumentInput{
		DocType: f.DocumentType, Number: f.DocumentNumber,
	})
	return err
}
