package einvoice

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"golang.org/x/text/language"

	"app/models"
)

type partyDetails struct {
	Name                string
	TIN                 string
	Identity            string
	IdentityType        string
	RegistrationSST     string
	RegistrationTTX     string
	MSIC                string
	BusinessDescription string
	Street              string
	City                string
	Postcode            string
	State               string
	Country             string
	Phone               string
	Email               string
}

var tinPattern = regexp.MustCompile(`^[A-Z]{1,3}[0-9]{6,14}$`)
var brnPattern = regexp.MustCompile(`[0-9]{12}`)
var codePattern = regexp.MustCompile(`^[0-9]{5}$`)

func supplier(p *models.Property, s models.EInvoiceSetting) partyDetails {
	return partyDetails{
		Name: override(s.SupplierName, p.LegalName), TIN: strings.ToUpper(override(s.SupplierTIN, p.TIN)), IdentityType: "BRN",
		Identity:        brnPattern.FindString(override(s.SupplierBRN, p.RegistrationNumber)),
		RegistrationSST: orNA(s.SSTNumber), RegistrationTTX: orNA(s.TourismTaxNumber),
		MSIC: s.MSIC, BusinessDescription: s.BusinessDescription,
		Street: override(s.SupplierStreet, p.AddressLine1), City: override(s.SupplierCity, p.City), Postcode: override(s.SupplierPostcode, p.PostalCode),
		State: stateCode(override(s.SupplierState, p.StateCode)), Country: "MYS", Email: override(s.SupplierEmail, p.ContactEmail), Phone: override(s.SupplierPhone, p.ContactPhone),
	}
}

func SupplierGaps(p *models.Property, s models.EInvoiceSetting) []string {
	d := supplier(p, s)
	var gaps []string
	for _, field := range []struct {
		name  string
		valid bool
	}{
		{"registered business name", d.Name != ""}, {"supplier TIN", tinPattern.MatchString(d.TIN)},
		{"business registration number", d.Identity != ""}, {"MSIC code", codePattern.MatchString(d.MSIC)},
		{"address", d.Street != ""}, {"city", d.City != ""}, {"postcode", codePattern.MatchString(d.Postcode)},
		{"state", d.State != "17"}, {"email", strings.Contains(d.Email, "@")}, {"phone", d.Phone != ""},
	} {
		if !field.valid {
			gaps = append(gaps, field.name)
		}
	}
	return gaps
}

func Buyer(ctx context.Context, p *models.Property, guest models.Guest) (partyDetails, error) {
	country := iso3(deref(guest.CountryCode))
	nationality := iso3(deref(guest.NationalityCode))
	document := models.DocMyKad
	kind, tin := "NRIC", ""
	if nationality != "MYS" {
		document, kind, tin = models.DocPassport, "PASSPORT", "EI00000000020"
		if guest.CountryCode == nil {
			country = nationality
		}
	}
	if document == models.DocMyKad && guest.TaxNumberEncrypted != nil {
		var err error
		tin, err = crypt.DecryptString(ctx, *guest.TaxNumberEncrypted)
		if err != nil {
			return partyDetails{}, ErrBuyer
		}
	}
	doc, err := model.Query[models.GuestIdentityDocument]().WhereEq("property_id", p.ID).WhereEq("guest_id", guest.ID).
		WhereEq("doc_type", document).OrderByDesc("id").First(ctx)
	if db.IsNotFound(err) || guest.IsAnonymized() || country == "" || !tinPattern.MatchString(tin) || tin == "EI00000000010" {
		return partyDetails{}, ErrBuyer
	}
	if err != nil {
		return partyDetails{}, err
	}
	id, err := crypt.DecryptString(ctx, doc.NumberEncrypted)
	if err != nil {
		return partyDetails{}, ErrBuyer
	}
	if guest.AddressLine1 == nil || guest.City == nil || (country == "MYS" && stateCode(deref(guest.BillingState)) == "17") {
		return partyDetails{}, fmt.Errorf("%w A billing address, city and applicable state are required.", ErrBuyer)
	}
	return partyDetails{Name: guest.Name, TIN: tin, Identity: id, IdentityType: kind, RegistrationSST: "NA", RegistrationTTX: "NA",
		Street: deref(guest.AddressLine1), City: deref(guest.City), Postcode: deref(guest.BillingPostcode),
		State: stateCode(deref(guest.BillingState)), Country: country, Email: deref(guest.Email), Phone: orNA(deref(guest.Phone))}, nil
}

func publicBuyer() partyDetails {
	return partyDetails{Name: "General Public", TIN: "EI00000000010", Identity: "NA", IdentityType: "BRN",
		RegistrationSST: "NA", RegistrationTTX: "NA", Street: "NA", City: "NA", Postcode: "", State: "17", Country: "MYS", Phone: "NA"}
}

func iso3(s string) string {
	if s == "" {
		return "MYS"
	}
	region, err := language.ParseRegion(strings.ToUpper(s))
	if err != nil || !region.IsCountry() {
		return ""
	}
	return region.ISO3()
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func orNA(v string) string {
	if v == "" {
		return "NA"
	}
	return v
}

func stateCode(value string) string {
	names := []string{"JOHOR", "KEDAH", "KELANTAN", "MELAKA", "NEGERI SEMBILAN", "PAHANG", "PULAU PINANG", "PERAK",
		"PERLIS", "SELANGOR", "TERENGGANU", "SABAH", "SARAWAK", "KUALA LUMPUR", "LABUAN", "PUTRAJAYA"}
	value = strings.TrimSpace(strings.ToUpper(value))
	for i, name := range names {
		code := fmt.Sprintf("%02d", i+1)
		if value == name || value == code {
			return code
		}
	}
	switch value {
	case "SBH", "MY-12":
		return "12"
	case "SWK", "MY-13":
		return "13"
	case "KUL", "MY-14":
		return "14"
	}
	return "17"
}

func override(value string, fallback *string) string {
	if value != "" {
		return value
	}
	return deref(fallback)
}
