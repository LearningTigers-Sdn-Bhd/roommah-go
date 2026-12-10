package einvoice

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// PrepareEventFolio prepares the e-invoice for an event's closed folio. The buyer is the event's payer.
func PrepareEventFolio(ctx context.Context, p *models.Property, actor *models.User, eventID int64, requestKey string) (models.EInvoiceSubmission, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.EInvoiceSubmission, error) {
		if err := lockPropertyTx(ctx, p.ID); err != nil {
			return models.EInvoiceSubmission{}, err
		}
		folio, err := db.SelectOne[models.Folio](ctx,
			"select * from folios where property_id = ? and event_id = ? and status <> 'voided' for update", p.ID, eventID)
		if err != nil {
			return models.EInvoiceSubmission{}, err
		}
		return prepareFolioTx(ctx, p, actor, folio, requestKey, nil)
	})
}

func folioBuyer(ctx context.Context, p *models.Property, folio models.Folio) (partyDetails, error) {
	if folio.EventID != nil && folio.PayerCompanyID != nil {
		company, err := companyForFolio(ctx, p.ID, folio.ID)
		if err != nil {
			return partyDetails{}, err
		}
		return companyBuyer(company)
	}
	guest, err := guestForFolio(ctx, p.ID, folio.ID)
	if err != nil {
		return partyDetails{}, err
	}
	return Buyer(ctx, p, guest)
}

func companyBuyer(c models.Company) (partyDetails, error) {
	country, state := iso3(deref(c.BillingCountryCode)), stateCode(deref(c.BillingStateCode))
	d := partyDetails{Name: strings.TrimSpace(c.Name), TIN: strings.ToUpper(deref(c.TIN)),
		Identity: deref(c.BRN), IdentityType: "BRN", RegistrationSST: orNA(deref(c.SSTRegistrationNumber)), RegistrationTTX: "NA",
		Street: strings.TrimSpace(deref(c.BillingAddressLine1) + " " + deref(c.BillingAddressLine2)), City: deref(c.BillingCity),
		Postcode: deref(c.BillingPostalCode), State: state, Country: country, Email: deref(c.ContactEmail), Phone: orNA(deref(c.ContactPhone))}
	if country == "MYS" {
		d.Identity = brnPattern.FindString(d.Identity)
	}
	if !tinPattern.MatchString(d.TIN) || d.TIN == "EI00000000010" || d.Identity == "" || d.Street == "" || d.City == "" ||
		country == "" || (country == "MYS" && state == "17") {
		return partyDetails{}, ErrCompanyBuyer
	}
	return d, nil
}

// recipientForFolio is who the validated e-invoice is emailed to.
func recipientForFolio(ctx context.Context, propertyID, folioID int64) (name, email string, err error) {
	folio, err := model.Query[models.Folio]().WhereEq("property_id", propertyID).Find(ctx, folioID)
	if err != nil {
		return "", "", err
	}
	if folio.EventID != nil && folio.PayerCompanyID != nil {
		company, err := companyForFolio(ctx, propertyID, folioID)
		return company.Name, deref(company.ContactEmail), err
	}
	guest, err := guestForFolio(ctx, propertyID, folioID)
	if err != nil || guest.IsAnonymized() {
		return "", "", err
	}
	return guest.Name, deref(guest.Email), nil
}

func companyForFolio(ctx context.Context, propertyID, folioID int64) (models.Company, error) {
	return db.SelectOne[models.Company](ctx, `
        select c.* from folios f join companies c on c.id = f.payer_company_id and c.property_id = f.property_id
        where f.property_id = ? and f.id = ?
    `, propertyID, folioID)
}

func guestForFolio(ctx context.Context, propertyID, folioID int64) (models.Guest, error) {
	return db.SelectOne[models.Guest](ctx, `
        select g.* from folios f left join stays s on s.id = f.stay_id and s.property_id = f.property_id
        join guests g on g.property_id = f.property_id
            and g.id = case when f.event_id is null then s.guest_id else f.payer_guest_id end
        where f.property_id = ? and f.id = ?
    `, propertyID, folioID)
}
