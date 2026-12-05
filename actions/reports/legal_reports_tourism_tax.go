package reports

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type TourismTaxStayRow struct {
	StayID         int64  `json:"stayId"`
	StayReference  string `json:"stayReference"`
	UnitName       string `json:"unitName"`
	UnitTypeName   string `json:"unitTypeName"`
	GuestName      string `json:"guestName"`
	Nationality    string `json:"nationality"`
	DocumentNumber string `json:"documentNumber"`
	ArrivalDate    string `json:"arrivalDate"`
	DepartureDate  string `json:"departureDate"`
	TaxName        string `json:"taxName"`
	PostingsCount  int    `json:"postingsCount"`
	Amount         string `json:"amount"`
}

type TourismTaxUnitSummary struct {
	UnitName     string `json:"unitName"`
	UnitTypeName string `json:"unitTypeName"`
	StaysCount   int    `json:"staysCount"`
	Amount       string `json:"amount"`
}

type TourismTaxReportView struct {
	From            string                  `json:"from"`
	To              string                  `json:"to"`
	Currency        string                  `json:"currency"`
	TimeZone        string                  `json:"timeZone"`
	DocumentsMasked bool                    `json:"documentsMasked"`
	TotalStays      int                     `json:"totalStays"`
	TotalAmount     string                  `json:"totalAmount"`
	ByUnit          []TourismTaxUnitSummary `json:"byUnit"`
	Rows            []TourismTaxStayRow     `json:"rows"`
}

type tourismTaxQueryRow struct {
	StayID          int64           `db:"stay_id"`
	StayReference   string          `db:"stay_reference"`
	ArrivalDate     date.Date       `db:"arrival_date"`
	DepartureDate   date.Date       `db:"departure_date"`
	UnitName        string          `db:"unit_name"`
	UnitTypeName    string          `db:"unit_type_name"`
	GuestID         int64           `db:"guest_id"`
	GuestName       string          `db:"guest_name"`
	NationalityCode *string         `db:"nationality_code"`
	TaxName         string          `db:"tax_name"`
	PostingsCount   int             `db:"postings_count"`
	Amount          numeric.Decimal `db:"amount"`
}

func BuildTourismTaxReport(ctx context.Context, prop *models.Property, from, to date.Date, decryptDocs bool) (TourismTaxReportView, error) {
	_, tz := LoadPropertyLocation(ctx, prop.ID)
	raw, err := queryTourismTaxRows(ctx, prop.ID, from, to)
	if err != nil {
		return TourismTaxReportView{}, err
	}

	guestIDs := make([]int64, 0, len(raw))
	for _, r := range raw {
		guestIDs = append(guestIDs, r.GuestID)
	}
	identities, err := LoadGuestReportIdentities(ctx, prop.ID, guestIDs, decryptDocs)
	if err != nil {
		return TourismTaxReportView{}, err
	}

	rows, byUnit, totalAmount := assembleTourismTaxRows(raw, identities)
	return TourismTaxReportView{
		From: from.String(), To: to.String(), Currency: prop.Currency, TimeZone: tz,
		DocumentsMasked: !decryptDocs, TotalStays: len(rows), TotalAmount: totalAmount.Round(2).String(),
		ByUnit: byUnit, Rows: rows,
	}, nil
}

func queryTourismTaxRows(ctx context.Context, propertyID int64, from, to date.Date) ([]tourismTaxQueryRow, error) {
	return db.Select[tourismTaxQueryRow](ctx, `
		select s.id as stay_id, s.reference as stay_reference, s.arrival_date, s.departure_date,
		       coalesce(u.name, 'Unassigned') as unit_name,
		       coalesce(ut.name, '') as unit_type_name,
		       g.id as guest_id, g.name as guest_name, g.nationality_code,
		       t.name as tax_name,
		       count(fl.id) filter (where fl.reversal_of_id is null)::int as postings_count,
		       coalesce(sum(fl.amount), 0) as amount
		from folio_lines fl
		join folios f on f.id = fl.folio_id
		join stays s on s.id = f.stay_id
		left join units u on u.id = s.unit_id
		left join unit_types ut on ut.id = s.unit_type_id
		left join lateral (
			select sg.guest_id from stay_guests sg where sg.stay_id = s.id order by sg.is_primary desc, sg.id asc limit 1
		) pg on true
		join guests g on g.id = coalesce(pg.guest_id, s.guest_id)
		left join folio_lines orig on orig.id = fl.reversal_of_id
		join taxes t on t.property_id = f.property_id
		  and t.foreign_guests_only = true
		  and (
		      fl.tax_id = t.id
		      or (fl.tax_id is null and coalesce(orig.idempotency_key, fl.idempotency_key) like ('%:tax:' || t.id::text))
		  )
		where f.property_id = ? and f.status <> 'voided'
		  and fl.kind = 'tax'
		  and fl.posting_date >= ? and fl.posting_date <= ?
		group by s.id, s.reference, s.arrival_date, s.departure_date, u.name, ut.name, g.id, g.name, g.nationality_code, t.name
		order by s.arrival_date asc, s.id asc, t.name asc
	`, propertyID, from, to)
}

func assembleTourismTaxRows(raw []tourismTaxQueryRow, identities map[int64]GuestReportIdentity) ([]TourismTaxStayRow, []TourismTaxUnitSummary, numeric.Decimal) {
	type unitAgg struct {
		unitName     string
		unitTypeName string
		stays        map[int64]bool
		amount       numeric.Decimal
	}
	unitMap := map[string]*unitAgg{}
	total := numeric.MustParse("0.00")
	rows := make([]TourismTaxStayRow, 0, len(raw))

	for _, r := range raw {
		amt := r.Amount.Round(2)
		total = total.Add(amt).Round(2)
		id := identities[r.GuestID]
		rows = append(rows, TourismTaxStayRow{
			StayID: r.StayID, StayReference: r.StayReference, UnitName: r.UnitName, UnitTypeName: r.UnitTypeName,
			GuestName: r.GuestName, Nationality: strings.ToUpper(derefTrim(r.NationalityCode)),
			DocumentNumber: id.Number, ArrivalDate: r.ArrivalDate.String(), DepartureDate: r.DepartureDate.String(),
			TaxName: r.TaxName, PostingsCount: r.PostingsCount, Amount: amt.String(),
		})
		agg := unitMap[r.UnitName]
		if agg == nil {
			agg = &unitAgg{unitName: r.UnitName, unitTypeName: r.UnitTypeName, stays: map[int64]bool{}, amount: numeric.MustParse("0.00")}
			unitMap[r.UnitName] = agg
		}
		agg.stays[r.StayID] = true
		agg.amount = agg.amount.Add(amt).Round(2)
	}

	byUnit := make([]TourismTaxUnitSummary, 0, len(unitMap))
	for _, a := range unitMap {
		byUnit = append(byUnit, TourismTaxUnitSummary{
			UnitName: a.unitName, UnitTypeName: a.unitTypeName, StaysCount: len(a.stays), Amount: a.amount.Round(2).String(),
		})
	}
	sort.Slice(byUnit, func(i, j int) bool { return byUnit[i].UnitName < byUnit[j].UnitName })
	return rows, byUnit, total
}

func TourismTaxCSVRows(rep TourismTaxReportView) ([]string, [][]string) {
	headers := []string{
		"Stay reference", "Unit", "Unit type", "Guest name", "Nationality", "ID number",
		"Arrival", "Departure", "Tax", "Postings", "Net amount (" + rep.Currency + ")",
	}
	rows := make([][]string, 0, len(rep.Rows)+1)
	for _, r := range rep.Rows {
		rows = append(rows, []string{
			r.StayReference, r.UnitName, r.UnitTypeName, r.GuestName, r.Nationality, r.DocumentNumber,
			r.ArrivalDate, r.DepartureDate, r.TaxName, strconv.Itoa(r.PostingsCount), r.Amount,
		})
	}
	rows = append(rows, []string{
		"TOTAL", "", "", strconv.Itoa(rep.TotalStays) + " stays", "", "", "", "", "", "", rep.TotalAmount,
	})
	return headers, rows
}
