package ledger

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type AuditReadinessItem struct {
	Check           string               `json:"check"`
	Label           string               `json:"label"`
	Blocker         bool                 `json:"blocker"`
	StayID          *int64               `json:"stayId"`
	StayRef         string               `json:"stayRef"`
	GuestName       string               `json:"guestName"`
	Detail          string               `json:"detail"`
	Advice          string               `json:"advice"`
	StayURL         string               `json:"stayUrl"`
	FolioURL        string               `json:"folioUrl"`
	Fix             AuditReadinessFix    `json:"-"`
	ExceptionID     int64                `json:"-"`
	ExceptionAction AuditExceptionAction `json:"-"`
}

type AuditReadinessReport struct {
	BusinessDate string               `json:"businessDate"`
	Status       string               `json:"status"`
	DateEnded    bool                 `json:"dateEnded"`
	BlockerCount int                  `json:"blockerCount"`
	WarningCount int                  `json:"warningCount"`
	Blockers     []AuditReadinessItem `json:"blockers"`
	Warnings     []AuditReadinessItem `json:"warnings"`
}

func BuildAuditReadiness(ctx context.Context, prop *models.Property) (AuditReadinessReport, error) {
	bdDate := prop.BusinessDate
	bdStatus := models.BusinessDateOpen
	if bd, err := model.Query[models.BusinessDate]().
		WhereEq("property_id", prop.ID).Where("status", "<>", models.BusinessDateClosed).First(ctx); err == nil {
		bdDate = bd.Date
		bdStatus = bd.Status
	} else if !db.IsNotFound(err) {
		return AuditReadinessReport{}, err
	}

	dateEnded := ensureBusinessDateEnded(ctx, prop.ID, bdDate) == nil
	blockers, err := collectAuditBlockers(ctx, prop, bdDate)
	if err != nil {
		return AuditReadinessReport{}, err
	}
	warnings, err := collectAuditWarnings(ctx, prop, bdDate)
	if err != nil {
		return AuditReadinessReport{}, err
	}

	status := computeReadinessStatus(ctx, prop.ID, bdStatus, dateEnded, len(blockers))
	return AuditReadinessReport{
		BusinessDate: bdDate.String(),
		Status:       status,
		DateEnded:    dateEnded,
		BlockerCount: len(blockers),
		WarningCount: len(warnings),
		Blockers:     blockers,
		Warnings:     warnings,
	}, nil
}

func computeReadinessStatus(ctx context.Context, propertyID int64, bdStatus models.BusinessDateStatus, dateEnded bool, blockerCount int) string {
	if bdStatus == models.BusinessDateAuditing {
		failed, _ := db.SelectOne[bool](ctx, `
			select exists(
				select 1 from night_audits na
				join business_dates bd on bd.id = na.business_date_id
				where na.property_id = ? and bd.status = 'auditing' and na.status = 'failed'
			)
		`, propertyID)
		if failed {
			return "auditing_failed"
		}
		return "auditing_running"
	}
	if !dateEnded {
		return "not_ended"
	}
	if blockerCount > 0 {
		return "blocked"
	}
	return "ready"
}

type stayReadinessRow struct {
	DayUseStart   *int      `db:"day_use_start"`
	DayUseEnd     *int      `db:"day_use_end"`
	ID            int64     `db:"id"`
	Reference     string    `db:"reference"`
	GuestName     string    `db:"guest_name"`
	UnitName      string    `db:"unit_name"`
	Unassigned    bool      `db:"unassigned"`
	ArrivalDate   date.Date `db:"arrival_date"`
	DepartureDate date.Date `db:"departure_date"`
}

func collectAuditBlockers(ctx context.Context, prop *models.Property, d date.Date) ([]AuditReadinessItem, error) {
	items := []AuditReadinessItem{}
	unavailRows, err := queryUnavailableInHouseRows(ctx, prop.ID, d)
	if err != nil {
		return nil, err
	}
	for _, r := range unavailRows {
		item := makeReadinessItem(prop.Code, r, "in_house_unit_unavailable", "Unit unavailable tonight", true,
			fmt.Sprintf("%s is archived or blocked on %s.", r.UnitName, d.String()), "Reassign or unblock the unit before running the audit.")
		if r.Unassigned {
			item.Label, item.Detail, item.Advice = "No unit or bed tonight", "This stay has no assignment for "+d.String()+".", "Assign a unit or bed before running the audit."
			item.Fix = AuditFixAssign
		}
		items = append(items, item)
	}
	closedFolioRows, err := queryClosedInHouseFolioRows(ctx, prop.ID, d)
	if err != nil {
		return nil, err
	}
	for _, r := range closedFolioRows {
		items = append(items, makeReadinessItem(prop.Code, r, "in_house_folio_closed", "Folio closed while in-house", true,
			fmt.Sprintf("%s has a closed folio so tonight's charge cannot post.", r.UnitName),
			"Reopen the folio before running the audit."))
	}
	return items, nil
}

func queryUnavailableInHouseRows(ctx context.Context, propertyID int64, d date.Date) ([]stayReadinessRow, error) {
	return db.Select[stayReadinessRow](ctx, `
		select distinct s.id, s.reference, g.name as guest_name,
			coalesce(u.name, bu.name || ' · ' || b.label, 'Unassigned') as unit_name,
			s.arrival_date, s.departure_date, sn.unit_id is null and sn.bed_id is null as unassigned
		from stays s
		join stay_nights sn on sn.stay_id = s.id and sn.date = ?
		join guests g on g.id = s.guest_id
		left join units u on u.id = s.unit_id
		left join beds b on b.id = s.bed_id
		left join units bu on bu.id = b.unit_id
		where s.property_id = ?
		  and s.status = 'checked_in'
		  and (
			(sn.unit_id is null and sn.bed_id is null) or (u.id is not null and (
				u.archived_at is not null
				or exists (
					select 1 from unit_blocks ub
					where ub.unit_id = u.id and ub.completed_at is null
					  and ub.starts_on <= ? and ub.ends_on >= ?
				)
			))
			or (b.id is not null and (
				b.archived_at is not null or bu.archived_at is not null
				or exists (
					select 1 from unit_blocks ub
					where ub.unit_id = bu.id and (ub.bed_id is null or ub.bed_id = b.id)
					  and ub.completed_at is null and ub.starts_on <= ? and ub.ends_on >= ?
				)
			))
		  )
		order by s.id asc
	`, d, propertyID, d, d, d, d)
}

func queryClosedInHouseFolioRows(ctx context.Context, propertyID int64, d date.Date) ([]stayReadinessRow, error) {
	return db.Select[stayReadinessRow](ctx, `
		select distinct s.id, s.reference, g.name as guest_name,
			coalesce(u.name, bu.name || ' · ' || b.label, 'Unassigned') as unit_name,
			s.arrival_date, s.departure_date
		from stays s
		join stay_nights sn on sn.stay_id = s.id and sn.date = ?
		join folios f on f.stay_id = s.id and f.status = 'closed'
		join guests g on g.id = s.guest_id
		left join units u on u.id = s.unit_id
		left join beds b on b.id = s.bed_id
		left join units bu on bu.id = b.unit_id
		where s.property_id = ?
		  and s.status = 'checked_in'
		  and not exists (select 1 from folio_lines fl where fl.idempotency_key = 'night:' || sn.id)
		order by s.id asc
	`, d, propertyID)
}

func collectAuditWarnings(ctx context.Context, prop *models.Property, d date.Date) ([]AuditReadinessItem, error) {
	items := []AuditReadinessItem{}

	// Warning 1: Confirmed arrivals on or before D with late_arrival_expected off.
	arrivals, err := db.Select[stayReadinessRow](ctx, `
		select s.id, s.reference, g.name as guest_name,
			coalesce(u.name, bu.name || ' · ' || b.label, 'Unassigned') as unit_name,
			s.arrival_date, s.departure_date, s.day_use_start, s.day_use_end
		from stays s
		join guests g on g.id = s.guest_id
		left join units u on u.id = s.unit_id
		left join beds b on b.id = s.bed_id
		left join units bu on bu.id = b.unit_id
		where s.property_id = ? and s.status = 'confirmed'
		  and s.arrival_date <= ? and s.late_arrival_expected = false
		order by s.arrival_date asc, s.id asc
	`, prop.ID, d)
	if err != nil {
		return nil, err
	}
	for _, r := range arrivals {
		item := makeReadinessItem(prop.Code, r, "arrival_not_checked_in", "Not checked in", false,
			r.arrivalDetail(), "The missed-arrival policy applies during audit.")
		item.Fix = AuditFixNoShow
		items = append(items, item)
	}

	// Warning 2: CheckedIn departures on or before D.
	departures, err := db.Select[stayReadinessRow](ctx, `
		select s.id, s.reference, g.name as guest_name,
			coalesce(u.name, bu.name || ' · ' || b.label, 'Unassigned') as unit_name,
			s.arrival_date, s.departure_date, s.day_use_start, s.day_use_end
		from stays s
		join guests g on g.id = s.guest_id
		left join units u on u.id = s.unit_id
		left join beds b on b.id = s.bed_id
		left join units bu on bu.id = b.unit_id
		where s.property_id = ? and s.status = 'checked_in' and s.departure_date <= ?
		order by s.departure_date asc, s.id asc
	`, prop.ID, d)
	if err != nil {
		return nil, err
	}
	for _, r := range departures {
		item := makeReadinessItem(prop.Code, r, "departure_not_checked_out", "Not checked out", false,
			r.departureDetail(), "The overdue-departure policy applies during audit.")
		if r.DepartureDate == d && r.DayUseStart == nil {
			item.Fix = AuditFixExtend
		}
		items = append(items, item)
	}

	folioWarnings, err := collectFolioWarnings(ctx, prop)
	if err != nil {
		return nil, err
	}
	exceptions, err := collectCarriedExceptions(ctx, prop, d)
	return append(append(items, folioWarnings...), exceptions...), err
}

func collectFolioWarnings(ctx context.Context, prop *models.Property) ([]AuditReadinessItem, error) {
	items := []AuditReadinessItem{}

	type folioWarnRow struct {
		ID        int64           `db:"id"`
		Reference string          `db:"reference"`
		GuestName string          `db:"guest_name"`
		Status    string          `db:"status"`
		Balance   numeric.Decimal `db:"balance"`
	}
	rows, err := db.Select[folioWarnRow](ctx, `
		select s.id, s.reference, g.name as guest_name, s.status, coalesce(sum(fl.amount), 0) as balance
		from folios f
		join stays s on s.id = f.stay_id
		join guests g on g.id = s.guest_id
		left join folio_lines fl on fl.folio_id = f.id
		where f.property_id = ? and f.status = 'open'
		  and s.status in ('checked_out', 'cancelled', 'no_show')
		group by s.id, s.reference, g.name, s.status
		having coalesce(sum(fl.amount), 0) <> 0
		order by s.id asc
	`, prop.ID)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		check, label, detail := "folio_open_after_check_out", "Folio still open", fmt.Sprintf("Balance %s %s.", prop.Currency, r.Balance.Round(2).String())
		if r.Status != "checked_out" && r.Balance.Sign() < 0 {
			check, label = "money_held_on_closed_booking", "Money held on closed booking"
			detail = fmt.Sprintf("Credit of %s %s held.", prop.Currency, r.Balance.Neg().Round(2).String())
		}
		items = append(items, AuditReadinessItem{
			Check: check, Label: label, Blocker: false, StayID: new(r.ID), StayRef: r.Reference, GuestName: r.GuestName,
			Detail: detail, Advice: "The audit does not touch it; settle or refund on the folio.",
			StayURL:  fmt.Sprintf("/p/%s/stays/%d", prop.Code, r.ID),
			FolioURL: fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, r.ID),
		})
	}
	return items, nil
}

func makeReadinessItem(code string, r stayReadinessRow, check, label string, blocker bool, detail, advice string) AuditReadinessItem {
	return AuditReadinessItem{
		Check: check, Label: label, Blocker: blocker, StayID: new(r.ID),
		StayRef: r.Reference, GuestName: r.GuestName, Detail: detail, Advice: advice,
		StayURL:  fmt.Sprintf("/p/%s/stays/%d", code, r.ID),
		FolioURL: fmt.Sprintf("/p/%s/stays/%d/folio", code, r.ID),
	}
}

func (r stayReadinessRow) arrivalDetail() string {
	if r.DayUseStart != nil {
		return fmt.Sprintf("Day use · %s–%s", models.ClockLabel(*r.DayUseStart), models.ClockLabel(*r.DayUseEnd))
	}
	return fmt.Sprintf("%s expected on %s.", r.UnitName, r.ArrivalDate.String())
}

func (r stayReadinessRow) departureDetail() string {
	if r.DayUseEnd != nil {
		return "Day use · ended " + models.ClockLabel(*r.DayUseEnd)
	}
	return fmt.Sprintf("%s was due to depart on %s.", r.UnitName, r.DepartureDate.String())
}
