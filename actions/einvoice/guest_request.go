package einvoice

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var ErrGuestInvoiceWindow = errors.New("You can request an e-invoice here until the end of the month your folio closed. Contact your host for help.")
var ErrGuestInvoiceBuyer = errors.New("Check the buyer name, identity number, tax number and billing address and try again.")

type GuestBuyerDetails struct {
	Name        string `json:"name"`
	TIN         string `json:"tin"`
	IDType      string `json:"id_type"`
	IDValue     string `json:"id_value"`
	Address     string `json:"address"`
	City        string `json:"city"`
	Postcode    string `json:"postcode"`
	StateCode   string `json:"state_code"`
	CountryCode string `json:"country_code"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
}

type GuestInvoiceState struct {
	CanRequest      bool   `json:"canRequest"`
	Status          string `json:"status,omitempty"`
	VerificationURL string `json:"verificationUrl,omitempty"`
}

func GuestFolioEInvoice(ctx context.Context, p *models.Property, stay models.Stay) (GuestInvoiceState, error) {
	if stay.Status != models.StayCheckedOut || stay.TestBooking {
		return GuestInvoiceState{}, nil
	}
	enabled, err := Enabled(ctx, p)
	if err != nil || !enabled {
		return GuestInvoiceState{}, err
	}
	folio, err := model.Query[models.Folio]().WhereEq("property_id", p.ID).WhereEq("stay_id", stay.ID).
		WhereEq("status", models.FolioClosed).First(ctx)
	if db.IsNotFound(err) {
		return GuestInvoiceState{}, nil
	}
	if err != nil {
		return GuestInvoiceState{}, err
	}
	if row, err := ByFolio(ctx, p.ID, folio.ID); err != nil || row.ID != 0 {
		if err != nil {
			return GuestInvoiceState{}, err
		}
		view := GuestInvoiceState{Status: "An e-invoice has already been requested for this stay."}
		if row.RequestedByGuest {
			view.VerificationURL = VerificationURL(row)
			if view.VerificationURL != "" {
				view.Status = "Your e-invoice is ready."
			}
		}
		return view, nil
	}
	settings, err := Settings(ctx, p.ID)
	if err != nil || !Ready(ctx, p, settings) {
		return GuestInvoiceState{}, err
	}
	if !guestInvoiceMonthOpen(ctx, p, folio) {
		return GuestInvoiceState{Status: ErrGuestInvoiceWindow.Error()}, nil
	}
	return GuestInvoiceState{CanRequest: true}, nil
}

func PrepareGuestFolio(ctx context.Context, p *models.Property, stay models.Stay, input GuestBuyerDetails) (models.EInvoiceSubmission, error) {
	if stay.Status != models.StayCheckedOut || stay.TestBooking {
		return models.EInvoiceSubmission{}, ErrDocument
	}
	buyer, err := guestInvoiceBuyer(input)
	if err != nil {
		return models.EInvoiceSubmission{}, err
	}
	return prepareFolio(ctx, p, nil, stay.ID, "guest:"+core.RandomHexToken(16), &buyer)
}

func guestInvoiceMonthOpen(ctx context.Context, p *models.Property, folio models.Folio) bool {
	if folio.Status != models.FolioClosed || folio.ClosedAt == nil {
		return false
	}
	loc := core.PropertyLocation(ctx, p.ID)
	y, m, _ := folio.ClosedAt.In(loc).Date()
	nowYear, nowMonth, _ := date.Now(ctx).In(loc).Date()
	return y == nowYear && m == nowMonth
}

func guestInvoiceBuyer(in GuestBuyerDetails) (partyDetails, error) {
	country := ""
	if len(in.CountryCode) == 2 {
		country = iso3(in.CountryCode)
	}
	state := stateCode(in.StateCode)
	tin := strings.ToUpper(strings.TrimSpace(in.TIN))
	if tin == "" && in.IDType == "PASSPORT" && country != "MYS" {
		tin = "EI00000000020"
	}
	if country == "" || (country == "MYS" && state == "17") || !tinPattern.MatchString(tin) ||
		tin == "EI00000000010" || (in.IDType != "NRIC" && in.IDType != "PASSPORT") ||
		strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.IDValue) == "" || strings.TrimSpace(in.City) == "" {
		return partyDetails{}, ErrGuestInvoiceBuyer
	}
	if country != "MYS" {
		state = "17"
	}
	return partyDetails{
		Name: in.Name, TIN: tin, Identity: in.IDValue, IdentityType: in.IDType, RegistrationSST: "NA", RegistrationTTX: "NA",
		Street: orNA(in.Address), City: in.City, Postcode: in.Postcode, State: state, Country: country, Phone: orNA(in.Phone), Email: in.Email,
	}, nil
}
