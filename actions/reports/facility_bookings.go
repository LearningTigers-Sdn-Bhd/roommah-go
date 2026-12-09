package reports

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

const (
	FacilityBookingsKey   = "facility-bookings"
	FacilityBookingsTitle = "Activities & facilities"
)

type FacilityFilterOption struct {
	ID        int64               `json:"id"`
	Name      string              `json:"name"`
	Kind      models.FacilityKind `json:"kind"`
	Available bool                `json:"available"`
}

type facilityBookingReportRow struct {
	ID           int64                        `db:"id"`
	BookingDate  date.Date                    `db:"booking_date"`
	StartsAt     string                       `db:"starts_at"`
	EndsAt       string                       `db:"ends_at"`
	FacilityID   int64                        `db:"facility_id"`
	FacilityName string                       `db:"facility_name"`
	Kind         models.FacilityKind          `db:"kind"`
	BookedBy     models.FacilityBookedBy      `db:"booked_by"`
	Capacity     int                          `db:"capacity"`
	RateBasis    models.FacilityRateBasis     `db:"rate_basis"`
	Quantity     int                          `db:"quantity"`
	Private      bool                         `db:"private"`
	UnitAmount   *numeric.Decimal             `db:"unit_amount"`
	Status       models.FacilityBookingStatus `db:"status"`
	Notes        *string                      `db:"notes"`
	Owner        string                       `db:"owner"`
	Ref          string                       `db:"ref"`
	Phone        string                       `db:"phone"`
	Dietary      string                       `db:"dietary"`
	FolioNumber  string                       `db:"folio_number"`
	GuideName    string                       `db:"guide_name"`
	BoatName     string                       `db:"boat_name"`
}

func ParseFacilityTab(raw string) string {
	switch raw {
	case "activities", "facilities":
		return raw
	default:
		return "all"
	}
}

func ParseFacilityIDs(raw string) []int64 {
	var ids []int64
	for _, part := range strings.Split(raw, ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

func ParseFacilityStatuses(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		s := strings.TrimSpace(part)
		if (s == "tentative" || s == "confirmed" || s == "cancelled") && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return []string{"tentative", "confirmed"}
	}
	return out
}

func FacilityReportOptions(ctx context.Context, propertyID int64, tab string) ([]FacilityFilterOption, bool, error) {
	all, err := db.Select[FacilityFilterOption](ctx, `
		select id, name, kind, active as available from facilities
		where property_id = ? order by (kind = 'facility'), position, id`, propertyID)
	if err != nil {
		return nil, false, err
	}
	hasAct, hasFac := false, false
	out := []FacilityFilterOption{}
	for _, o := range all {
		hasAct = hasAct || o.Kind == models.FacilityKindActivity
		hasFac = hasFac || o.Kind == models.FacilityKindFacility
		if tab == "activities" && o.Kind != models.FacilityKindActivity {
			continue
		}
		if tab == "facilities" && o.Kind != models.FacilityKindFacility {
			continue
		}
		out = append(out, o)
	}
	return out, hasAct && hasFac, nil
}

func facilityBookingsReport(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
	statuses := f.FacilityStatuses
	if len(statuses) == 0 {
		statuses = []string{"tentative", "confirmed"}
	}
	kindFilter := ""
	switch f.FacilityTab {
	case "activities":
		kindFilter = string(models.FacilityKindActivity)
	case "facilities":
		kindFilter = string(models.FacilityKindFacility)
	}
	ids := f.FacilityIDs
	if ids == nil {
		ids = []int64{}
	}
	rows, err := db.Select[facilityBookingReportRow](ctx, `
		select b.id, b.booking_date, b.starts_at, b.ends_at,
			f.id as facility_id, f.name as facility_name, f.kind, f.booked_by, f.capacity, f.rate_basis,
			b.quantity, b.private, b.unit_amount, b.status, b.notes,
			coalesce(e.name, sg.name, '') as owner,
			coalesce(e.number, u.name, s.reference, '') as ref,
			coalesce(eg.phone, sg.phone, '') as phone,
			coalesce((select string_agg(sr.body, '; ' order by sr.id) from stay_remarks sr
				where sr.stay_id = b.stay_id and sr.kind = 'dietary'), '') as dietary,
			fo.number as folio_number,
			coalesce(fg.name, '') as guide_name,
			coalesce(fb.name, '') as boat_name
		from facility_bookings b
		join facilities f on f.id = b.facility_id and f.property_id = b.property_id
		join folios fo on fo.id = b.folio_id and fo.property_id = b.property_id
		left join events e on e.id = b.event_id and e.property_id = b.property_id
		left join guests eg on eg.id = e.payer_guest_id and eg.property_id = b.property_id
		left join stays s on s.id = b.stay_id and s.property_id = b.property_id
		left join guests sg on sg.id = s.guest_id and sg.property_id = b.property_id
		left join units u on u.id = s.unit_id and u.property_id = b.property_id
		left join facility_slot_crews sc on sc.facility_id = b.facility_id and sc.slot_date = b.booking_date
			and sc.starts_at = b.starts_at and sc.ends_at = b.ends_at
		left join facility_guides fg on fg.id = sc.facility_guide_id
		left join facility_boats fb on fb.id = sc.facility_boat_id
		where b.property_id = ? and b.booking_date between ? and ?
			and (? = '' or f.kind = ?)
			and b.status = any(?)
			and (cardinality(?::bigint[]) = 0 or b.facility_id = any(?::bigint[]))
		order by b.booking_date, f.position, f.id, b.starts_at, b.ends_at, b.id`,
		property.ID, f.From, f.To, kindFilter, kindFilter, statuses, ids, ids)
	if err != nil {
		return nil, err
	}
	return buildFacilityReportSections(rows), nil
}

func buildFacilityReportSections(rows []facilityBookingReportRow) []Section {
	cols := labels("Date|Time|Facility|Guest / event|Room / no.|Qty|Status|Dietary remarks|Phone|Charge to|=Amount|Notes")
	if len(rows) == 0 {
		return []Section{{Columns: cols, Rows: [][]string{}, EmptyMessage: "No activity or facility bookings match these filters."}}
	}
	type slotKey struct {
		day        date.Date
		facilityID int64
		startsAt   string
		endsAt     string
	}
	var order []slotKey
	grouped := map[slotKey][]facilityBookingReportRow{}
	for _, r := range rows {
		k := slotKey{r.BookingDate, r.FacilityID, r.StartsAt, r.EndsAt}
		if _, seen := grouped[k]; !seen {
			order = append(order, k)
		}
		grouped[k] = append(grouped[k], r)
	}
	sections := make([]Section, 0, len(order))
	for _, k := range order {
		group := grouped[k]
		first := group[0]
		liveSum := 0
		tableRows := make([][]string, 0, len(group))
		for _, r := range group {
			if r.Status.Live() {
				liveSum += r.Quantity
			}
			amount := ""
			if r.UnitAmount != nil {
				qty := r.RateBasis.Quantity(r.StartsAt, r.EndsAt, r.Quantity, r.BookedBy, r.Private)
				amount = r.UnitAmount.Mul(numeric.FromInt(int64(qty))).Round(2).String()
			}
			qtyStr := strconv.Itoa(r.Quantity)
			if r.Private {
				qtyStr += " (Private)"
			}
			notes := ""
			if r.Notes != nil {
				notes = *r.Notes
			}
			tableRows = append(tableRows, []string{
				r.BookingDate.String(), r.StartsAt + "–" + r.EndsAt, r.FacilityName, r.Owner,
				r.Ref, qtyStr, r.Status.Label(), r.Dietary, r.Phone, r.FolioNumber, amount, notes,
			})
		}
		sections = append(sections, Section{
			Title:   facilitySectionTitle(first),
			Note:    fmt.Sprintf("%d / %d %s", liveSum, first.Capacity, first.BookedBy.Unit(first.Capacity)),
			Columns: cols,
			Rows:    tableRows,
		})
	}
	return sections
}

func facilitySectionTitle(r facilityBookingReportRow) string {
	title := fmt.Sprintf("%s · %s · %s–%s", r.FacilityName, r.BookingDate.Format("02 Jan"), r.StartsAt, r.EndsAt)
	if r.GuideName != "" {
		title += " · Guide: " + r.GuideName
	}
	if r.BoatName != "" {
		title += " · Boat: " + r.BoatName
	}
	return title
}
