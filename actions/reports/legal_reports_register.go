package reports

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

type PoliceReportRow struct {
	StayID         int64  `json:"stayId"`
	StayReference  string `json:"stayReference"`
	UnitName       string `json:"unitName"`
	GuestName      string `json:"guestName"`
	Nationality    string `json:"nationality"`
	DocumentType   string `json:"documentType"`
	DocumentNumber string `json:"documentNumber"`
	IssuingCountry string `json:"issuingCountry"`
	DateOfBirth    string `json:"dateOfBirth"`
	Gender         string `json:"gender"`
	Phone          string `json:"phone"`
	Email          string `json:"email"`
	Address        string `json:"address"`
	ArrivalDate    string `json:"arrivalDate"`
	DepartureDate  string `json:"departureDate"`
	CheckedInAt    string `json:"checkedInAt"`
	CheckedOutAt   string `json:"checkedOutAt"`
	StatusLabel    string `json:"statusLabel"`
}

type PoliceReportView struct {
	From            string            `json:"from"`
	To              string            `json:"to"`
	ForeignOnly     bool              `json:"foreignOnly"`
	TimeZone        string            `json:"timeZone"`
	DocumentsMasked bool              `json:"documentsMasked"`
	Rows            []PoliceReportRow `json:"rows"`
}

type NonNationalGuestRow struct {
	StayID         int64  `json:"stayId"`
	StayReference  string `json:"stayReference"`
	UnitName       string `json:"unitName"`
	GuestName      string `json:"guestName"`
	Nationality    string `json:"nationality"`
	DocumentType   string `json:"documentType"`
	DocumentNumber string `json:"documentNumber"`
	ArrivalDate    string `json:"arrivalDate"`
	DepartureDate  string `json:"departureDate"`
	NightsInRange  int    `json:"nightsInRange"`
	Adults         int    `json:"adults"`
	Children       int    `json:"children"`
	TourismTax     string `json:"tourismTax"`
}

type NonNationalReportView struct {
	From                    string                `json:"from"`
	To                      string                `json:"to"`
	Currency                string                `json:"currency"`
	TimeZone                string                `json:"timeZone"`
	DocumentsMasked         bool                  `json:"documentsMasked"`
	MissingNationalityCount int                   `json:"missingNationalityCount"`
	TotalStays              int                   `json:"totalStays"`
	TotalNights             int                   `json:"totalNights"`
	TotalAdults             int                   `json:"totalAdults"`
	TotalChildren           int                   `json:"totalChildren"`
	TotalTourismTax         string                `json:"totalTourismTax"`
	Rows                    []NonNationalGuestRow `json:"rows"`
}

type reportStayGuestRecord struct {
	StayID          int64             `db:"stay_id"`
	StayReference   string            `db:"stay_reference"`
	StayStatus      models.StayStatus `db:"stay_status"`
	ArrivalDate     date.Date         `db:"arrival_date"`
	DepartureDate   date.Date         `db:"departure_date"`
	Adults          int               `db:"adults"`
	Children        int               `db:"children"`
	CheckedInAt     *time.Time        `db:"checked_in_at"`
	CheckedOutAt    *time.Time        `db:"checked_out_at"`
	UnitName        string            `db:"unit_name"`
	GuestID         int64             `db:"guest_id"`
	GuestName       string            `db:"guest_name"`
	NationalityCode *string           `db:"nationality_code"`
	DateOfBirth     *date.Date        `db:"date_of_birth"`
	Gender          *models.Gender    `db:"gender"`
	Phone           *string           `db:"phone"`
	Email           *string           `db:"email"`
	AddressLine1    *string           `db:"address_line1"`
	City            *string           `db:"city"`
	CountryCode     *string           `db:"country_code"`
	IsPrimary       bool              `db:"is_primary"`
}

func BuildPoliceReport(ctx context.Context, prop *models.Property, from, to date.Date, foreignOnly, decryptDocs bool) (PoliceReportView, error) {
	loc, tz := LoadPropertyLocation(ctx, prop.ID)
	records, err := loadRegisterStayGuests(ctx, prop.ID, from, to, true)
	if err != nil {
		return PoliceReportView{}, err
	}

	guestIDs := make([]int64, 0, len(records))
	for _, rec := range records {
		guestIDs = append(guestIDs, rec.GuestID)
	}
	identities, err := LoadGuestReportIdentities(ctx, prop.ID, guestIDs, decryptDocs)
	if err != nil {
		return PoliceReportView{}, err
	}

	rows := make([]PoliceReportRow, 0, len(records))
	for _, rec := range records {
		if foreignOnly && !IsForeignNationality(rec.NationalityCode, prop.CountryCode) {
			continue
		}
		rows = append(rows, buildPoliceRow(rec, identities[rec.GuestID], loc))
	}
	return PoliceReportView{
		From: from.String(), To: to.String(), ForeignOnly: foreignOnly,
		TimeZone: tz, DocumentsMasked: !decryptDocs, Rows: rows,
	}, nil
}

func buildPoliceRow(rec reportStayGuestRecord, id GuestReportIdentity, loc *time.Location) PoliceReportRow {
	dob, gender := "", ""
	if rec.DateOfBirth != nil {
		dob = rec.DateOfBirth.String()
	}
	if rec.Gender != nil {
		gender = string(*rec.Gender)
	}
	addr := formatGuestAddress(models.Guest{AddressLine1: rec.AddressLine1, City: rec.City, CountryCode: rec.CountryCode})
	return PoliceReportRow{
		StayID: rec.StayID, StayReference: rec.StayReference, UnitName: rec.UnitName,
		GuestName: rec.GuestName, Nationality: strings.ToUpper(derefTrim(rec.NationalityCode)),
		DocumentType: id.DocType, DocumentNumber: id.Number, IssuingCountry: id.IssuingCountry,
		DateOfBirth: dob, Gender: gender, Phone: derefTrim(rec.Phone), Email: derefTrim(rec.Email),
		Address: addr, ArrivalDate: rec.ArrivalDate.String(), DepartureDate: rec.DepartureDate.String(),
		CheckedInAt: FormatTimeInLocation(rec.CheckedInAt, loc), CheckedOutAt: FormatTimeInLocation(rec.CheckedOutAt, loc),
		StatusLabel: rec.StayStatus.Label(),
	}
}

func PoliceReportCSVRows(rep PoliceReportView) ([]string, [][]string) {
	headers := []string{
		"Stay reference", "Unit", "Guest name", "Nationality", "ID type", "ID number", "Issuing country",
		"Date of birth", "Gender", "Phone", "Email", "Address", "Arrival", "Departure",
		"Checked in (" + rep.TimeZone + ")", "Checked out (" + rep.TimeZone + ")", "Status",
	}
	rows := make([][]string, 0, len(rep.Rows))
	for _, r := range rep.Rows {
		rows = append(rows, []string{
			r.StayReference, r.UnitName, r.GuestName, r.Nationality, r.DocumentType, r.DocumentNumber,
			r.IssuingCountry, r.DateOfBirth, r.Gender, r.Phone, r.Email, r.Address,
			r.ArrivalDate, r.DepartureDate, r.CheckedInAt, r.CheckedOutAt, r.StatusLabel,
		})
	}
	return headers, rows
}

func BuildNonNationalGuestsReport(ctx context.Context, prop *models.Property, from, to date.Date, decryptDocs bool) (NonNationalReportView, error) {
	_, tz := LoadPropertyLocation(ctx, prop.ID)
	records, err := loadRegisterStayGuests(ctx, prop.ID, from, to, false)
	if err != nil {
		return NonNationalReportView{}, err
	}
	primaryByStay := pickPrimaryGuestPerStay(records)
	taxByStay, err := QueryTourismTaxByStay(ctx, prop.ID, from, to)
	if err != nil {
		return NonNationalReportView{}, err
	}

	guestIDs := make([]int64, 0, len(primaryByStay))
	for _, rec := range primaryByStay {
		guestIDs = append(guestIDs, rec.GuestID)
	}
	identities, err := LoadGuestReportIdentities(ctx, prop.ID, guestIDs, decryptDocs)
	if err != nil {
		return NonNationalReportView{}, err
	}

	return assembleNonNationalReport(prop, from, to, tz, decryptDocs, primaryByStay, identities, taxByStay), nil
}

func assembleNonNationalReport(
	prop *models.Property,
	from, to date.Date,
	tz string,
	decryptDocs bool,
	primaryStays []reportStayGuestRecord,
	identities map[int64]GuestReportIdentity,
	taxByStay map[int64]numeric.Decimal,
) NonNationalReportView {
	missingCount := 0
	totalNights, totalAdults, totalChildren := 0, 0, 0
	totalTax := numeric.MustParse("0.00")
	rows := make([]NonNationalGuestRow, 0)

	for _, rec := range primaryStays {
		nat := strings.ToUpper(derefTrim(rec.NationalityCode))
		if nat == "" {
			missingCount++
			continue
		}
		if !IsForeignNationality(rec.NationalityCode, prop.CountryCode) {
			continue
		}
		nights := countStayNightsInRange(rec.ArrivalDate, rec.DepartureDate, from, to)
		tax := taxByStay[rec.StayID]
		id := identities[rec.GuestID]
		totalNights += nights
		totalAdults += rec.Adults
		totalChildren += rec.Children
		totalTax = totalTax.Add(tax).Round(2)

		rows = append(rows, NonNationalGuestRow{
			StayID: rec.StayID, StayReference: rec.StayReference, UnitName: rec.UnitName,
			GuestName: rec.GuestName, Nationality: nat, DocumentType: id.DocType, DocumentNumber: id.Number,
			ArrivalDate: rec.ArrivalDate.String(), DepartureDate: rec.DepartureDate.String(),
			NightsInRange: nights, Adults: rec.Adults, Children: rec.Children, TourismTax: tax.Round(2).String(),
		})
	}

	return NonNationalReportView{
		From: from.String(), To: to.String(), Currency: prop.Currency, TimeZone: tz,
		DocumentsMasked: !decryptDocs, MissingNationalityCount: missingCount,
		TotalStays: len(rows), TotalNights: totalNights, TotalAdults: totalAdults, TotalChildren: totalChildren,
		TotalTourismTax: totalTax.Round(2).String(), Rows: rows,
	}
}

func NonNationalCSVRows(rep NonNationalReportView) ([]string, [][]string) {
	headers := []string{
		"Stay reference", "Unit", "Guest name", "Nationality", "ID type", "ID number",
		"Arrival", "Departure", "Nights in range", "Adults", "Children", "Tourism tax (" + rep.Currency + ")",
	}
	rows := make([][]string, 0, len(rep.Rows)+1)
	for _, r := range rep.Rows {
		rows = append(rows, []string{
			r.StayReference, r.UnitName, r.GuestName, r.Nationality, r.DocumentType, r.DocumentNumber,
			r.ArrivalDate, r.DepartureDate, strconv.Itoa(r.NightsInRange), strconv.Itoa(r.Adults),
			strconv.Itoa(r.Children), r.TourismTax,
		})
	}
	rows = append(rows, []string{
		"TOTAL", "", strconv.Itoa(rep.TotalStays) + " stays", "", "", "", "", "",
		strconv.Itoa(rep.TotalNights), strconv.Itoa(rep.TotalAdults), strconv.Itoa(rep.TotalChildren), rep.TotalTourismTax,
	})
	return headers, rows
}

func loadRegisterStayGuests(ctx context.Context, propertyID int64, from, to date.Date, includeDepartureDay bool) ([]reportStayGuestRecord, error) {
	depCond := "s.departure_date > ?"
	if includeDepartureDay {
		depCond = "s.departure_date >= ?"
	}
	return db.Select[reportStayGuestRecord](ctx, `
		select s.id as stay_id, s.reference as stay_reference, s.status as stay_status,
		       s.arrival_date, s.departure_date, s.adults, s.children, s.checked_in_at, s.checked_out_at,
		       coalesce(u.name, '') as unit_name,
		       g.id as guest_id, g.name as guest_name, g.nationality_code, g.date_of_birth, g.gender,
		       g.phone, g.email, g.address_line1, g.city, g.country_code,
		       coalesce(sg.is_primary, true) as is_primary
		from stays s
		left join units u on u.id = s.unit_id
		left join stay_guests sg on sg.stay_id = s.id
		join guests g on g.id = coalesce(sg.guest_id, s.guest_id)
		where s.property_id = ?
		  and s.status in ('checked_in', 'checked_out')
		  and s.arrival_date <= ? and `+depCond+`
		order by s.arrival_date asc, s.id asc, coalesce(sg.is_primary, true) desc, g.name asc
	`, propertyID, to, from)
}

func pickPrimaryGuestPerStay(records []reportStayGuestRecord) []reportStayGuestRecord {
	seen := map[int64]bool{}
	out := make([]reportStayGuestRecord, 0)
	for _, r := range records {
		if !seen[r.StayID] {
			seen[r.StayID] = true
			out = append(out, r)
		}
	}
	return out
}

func countStayNightsInRange(arrival, departure, from, to date.Date) int {
	start := core.MaxDate(arrival, from)
	lastNight := departure.AddDays(-1)
	end := to
	if lastNight.Before(end) {
		end = lastNight
	}
	if start.After(end) {
		return 0
	}
	return start.DaysUntil(end) + 1
}
