package printsettings

import (
	"context"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/core"
	"app/guards"
	"app/models"
)

var errCreditPrefixUsed = errors.New("Use a different prefix for each document type.")

type form struct {
	ShowAddress      *bool   `json:"show_address"`
	ShowContact      *bool   `json:"show_contact"`
	ShowRegistration *bool   `json:"show_registration_number"`
	ShowTIN          *bool   `json:"show_tin"`
	Footer           *string `json:"footer"`
	PaymentNotes     *string `json:"payment_notes"`
	InvoicePrefix    string  `json:"invoice_prefix"`
	ReceiptPrefix    string  `json:"receipt_prefix"`
	RefundPrefix     string  `json:"refund_prefix"`
	CreditNotePrefix *string `json:"credit_note_prefix"`
}

func (f *form) Rules() validation.Rules {
	prefix := rule.Regex("^[A-Za-z0-9]{1,12}$")
	return validation.For(f,
		rule.Field(&f.ShowAddress, rule.Required),
		rule.Field(&f.ShowContact, rule.Required),
		rule.Field(&f.ShowRegistration, rule.Required),
		rule.Field(&f.ShowTIN, rule.Required),
		rule.Field(&f.Footer, rule.Max(500)),
		rule.Field(&f.PaymentNotes, rule.Max(500)),
		rule.Field(&f.InvoicePrefix, rule.Required, prefix),
		rule.Field(&f.ReceiptPrefix, rule.Required, prefix),
		rule.Field(&f.RefundPrefix, rule.Required, prefix),
		rule.Field(&f.CreditNotePrefix, prefix),
	)
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	setting, err := core.PropertyPrintSettings(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	header, err := core.PropertyPrintHeader(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/Printing", inertia.Props{"property": prop, "setting": setting, "header": header})
}

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[form]()
	if err != nil {
		return web.Fail(err)
	}
	input.InvoicePrefix, input.ReceiptPrefix, input.RefundPrefix = strings.ToUpper(input.InvoicePrefix), strings.ToUpper(input.ReceiptPrefix), strings.ToUpper(input.RefundPrefix)
	if input.InvoicePrefix == input.ReceiptPrefix || input.InvoicePrefix == input.RefundPrefix || input.ReceiptPrefix == input.RefundPrefix {
		return web.Invalid("invoice_prefix", "Use a different prefix for each document type.")
	}
	prop := guards.CurrentProperty(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := core.SeedPropertyPrintSettings(ctx, prop.ID); err != nil {
			return err
		}
		s, err := db.SelectOne[models.PropertyPrintSetting](ctx, "select * from property_print_settings where property_id=? for update", prop.ID)
		if err != nil {
			return err
		}
		before := s
		if input.CreditNotePrefix != nil {
			creditPrefix := strings.ToUpper(*input.CreditNotePrefix)
			if slices.Contains([]string{input.InvoicePrefix, input.ReceiptPrefix, input.RefundPrefix}, creditPrefix) {
				return errCreditPrefixUsed
			}
			s.CreditNotePrefix = creditPrefix
		}
		s.ShowAddress, s.ShowContact, s.ShowRegistrationNumber, s.ShowTIN = *input.ShowAddress, *input.ShowContact, *input.ShowRegistration, *input.ShowTIN
		s.Footer = core.TrimOptional(input.Footer)
		s.PaymentNotes = core.TrimOptional(input.PaymentNotes)
		s.InvoicePrefix, s.ReceiptPrefix, s.RefundPrefix = input.InvoicePrefix, input.ReceiptPrefix, input.RefundPrefix
		if err := model.Save(ctx, &s); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, models.CurrentUser(r), "print_settings.updated", "property", prop.ID, map[string]any{"before": before, "after": s})
	})
	if errors.Is(err, errCreditPrefixUsed) {
		return web.Invalid("credit_note_prefix", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/p/" + prop.Code + "/settings/printing")
}
