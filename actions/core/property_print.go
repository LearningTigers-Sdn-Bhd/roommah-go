package core

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type PropertyLetterhead struct {
	Lines  []string `json:"lines"`
	Footer *string  `json:"footer"`
}

func SeedPropertyPrintSettings(ctx context.Context, propertyID int64) error {
	_, err := db.Exec(ctx, "insert into property_print_settings(property_id) values(?) on conflict (property_id) do nothing", propertyID)
	return err
}

func PropertyPrintSettings(ctx context.Context, propertyID int64) (models.PropertyPrintSetting, error) {
	settings, err := model.Query[models.PropertyPrintSetting]().WhereEq("property_id", propertyID).First(ctx)
	if db.IsNotFound(err) {
		return models.PropertyPrintSetting{PropertyID: propertyID, ShowAddress: true, ShowContact: true, ShowRegistrationNumber: true,
			InvoicePrefix: "INV", ReceiptPrefix: "RCP", RefundPrefix: "RFN", CreditNotePrefix: "CN"}, nil
	}
	return settings, err
}

func PropertyPrintHeader(ctx context.Context, prop *models.Property) (PropertyLetterhead, error) {
	setting, err := PropertyPrintSettings(ctx, prop.ID)
	if err != nil {
		return PropertyLetterhead{}, err
	}
	lines := make([]string, 0, 5)
	if prop.LegalName != nil && *prop.LegalName != prop.Name {
		lines = append(lines, *prop.LegalName)
	}
	if setting.ShowAddress {
		if address := joinPrintFields(prop.AddressLine1, prop.PostalCode, prop.City, prop.StateCode, new(prop.CountryCode)); address != "" {
			lines = append(lines, address)
		}
	}
	if setting.ShowContact {
		if contact := joinPrintFields(prop.ContactPhone, prop.ContactEmail); contact != "" {
			lines = append(lines, contact)
		}
	}
	if setting.ShowRegistrationNumber && prop.RegistrationNumber != nil {
		lines = append(lines, "Registration "+*prop.RegistrationNumber)
	}
	if setting.ShowTIN && prop.TIN != nil {
		lines = append(lines, "Tax ID "+*prop.TIN)
	}
	return PropertyLetterhead{Lines: lines, Footer: setting.Footer}, nil
}

func joinPrintFields(values ...*string) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		if value != nil && strings.TrimSpace(*value) != "" {
			parts = append(parts, strings.TrimSpace(*value))
		}
	}
	return strings.Join(parts, " · ")
}

func NextFinancialDocumentNumber(ctx context.Context, prop *models.Property, kind string) (string, error) {
	settings, err := PropertyPrintSettings(ctx, prop.ID)
	if err != nil {
		return "", err
	}
	var prefix string
	switch kind {
	case "invoices":
		prefix = settings.InvoicePrefix
	case "payments":
		prefix = settings.ReceiptPrefix
	case "refunds":
		prefix = settings.RefundPrefix
	case "credit_notes":
		prefix = settings.CreditNotePrefix
	default:
		return "", fmt.Errorf("unrecognised financial document kind %q", kind)
	}
	next, err := NextPropertySequence(ctx, kind, prop.ID)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%s-%05d", prefix, prop.Code, next), nil
}
