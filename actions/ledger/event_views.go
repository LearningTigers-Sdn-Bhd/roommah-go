package ledger

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

// EventRow is one event on the Non-room reservations list.
type EventRow struct {
	ID          int64              `json:"id"`
	Number      string             `json:"number"`
	Name        string             `json:"name"`
	Payer       string             `json:"payer"`
	StartsOn    date.Date          `json:"starts_on"`
	EndsOn      date.Date          `json:"ends_on"`
	Status      models.EventStatus `json:"status"`
	Balance     numeric.Decimal    `json:"balance"`
	StatusBadge models.Badge       `json:"status_badge" db:"-"`
}

// EventFilter narrows the list: a search on number, name or payer, a status, and dates that overlap from–to.
type EventFilter struct {
	Search string
	Status models.EventStatus
	From   *date.Date
	To     *date.Date
}

// EventRows lists events by first day, then number. The balance is the event folio's posted lines.
func EventRows(ctx context.Context, propertyID int64, filter EventFilter) ([]EventRow, error) {
	search := "%" + strings.ToLower(strings.TrimSpace(filter.Search)) + "%"
	rows, err := db.Select[EventRow](ctx, `
		select e.id, e.number, e.name, coalesce(c.name, g.name, '') as payer, e.starts_on, e.ends_on, e.status,
			coalesce((select sum(l.amount) from folios f join folio_lines l on l.folio_id = f.id
				where f.event_id = e.id and f.status <> 'voided'), 0) as balance
		from events e left join guests g on g.id = e.payer_guest_id left join companies c on c.id = e.payer_company_id
		where e.property_id = ? and (lower(e.number) like ? or lower(e.name) like ? or lower(coalesce(c.name, g.name, '')) like ?)
			and (? = '' or e.status = ?) and (?::date is null or e.ends_on >= ?::date) and (?::date is null or e.starts_on <= ?::date)
		order by e.starts_on, e.number limit 200`,
		propertyID, search, search, search, filter.Status, filter.Status, filter.From, filter.From, filter.To, filter.To)
	for i := range rows {
		rows[i].StatusBadge = rows[i].Status.Badge()
	}
	return rows, err
}

// EventPayer is the event's payer name and phone for the summary.
type EventPayer struct {
	Name  string  `json:"name"`
	Phone *string `json:"phone"`
	Kind  string  `json:"kind"`
}

func FindEventPayer(ctx context.Context, propertyID int64, event models.Event) (EventPayer, error) {
	if event.PayerCompanyID != nil {
		return db.SelectOne[EventPayer](ctx, "select name, null::text as phone, 'company' as kind from companies where property_id = ? and id = ?", propertyID, *event.PayerCompanyID)
	}
	return db.SelectOne[EventPayer](ctx, "select name, phone, 'guest' as kind from guests where property_id = ? and id = ?", propertyID, *event.PayerGuestID)
}

// BuildEventFolioStatement builds the event folio's posted and scheduled rows with event-scoped action URLs.
func BuildEventFolioStatement(ctx context.Context, prop *models.Property, event models.Event) (FolioStatement, error) {
	folio, err := eventFolio(ctx, prop.ID, event.ID, false)
	if err != nil {
		return FolioStatement{}, err
	}
	posted, err := summarizePostedFolio(ctx, prop, 0, folio, true)
	if err != nil {
		return FolioStatement{}, err
	}
	for i := range posted.rows {
		r := &posted.rows[i]
		r.AddTaxURL, r.RemoveTaxURL, r.RefundURL, r.VoidPaymentURL = nil, nil, nil, nil
		r.CanRefund, r.CanVoidPayment = false, false
		if r.CanReverse && r.LineID != nil && !r.RemovesDiscount {
			r.ReverseURL = new(fmt.Sprintf("/p/%s/events/%d/lines/%d/reversal", prop.Code, event.ID, *r.LineID))
		} else {
			r.CanReverse, r.ReverseURL = false, nil
		}
	}
	schedRows, schedTotal, err := scheduledFacilityRows(ctx, prop, folio, posted.keys)
	if err != nil {
		return FolioStatement{}, err
	}
	return FolioStatement{
		Status: posted.status, Number: posted.number, InvoiceNumber: folio.InvoiceNumber,
		Balance: posted.balance, ProjectedTotal: posted.total.Add(schedTotal).Round(2).String(),
		LineCount: posted.count, Currency: prop.Currency,
		IsOpen: folio.Status == models.FolioOpen, IsClosed: folio.Status == models.FolioClosed,
		CanClose:  folio.Status == models.FolioOpen && posted.total.IsZero(),
		CanReopen: folio.Status == models.FolioClosed,
		Rows:      append(posted.rows, schedRows...),
	}, nil
}
