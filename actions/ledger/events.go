package ledger

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

// EventInput is the New event and Edit event form. A new guest payer sends NewGuestName (and phone) instead of an id.
type EventInput struct {
	Name           string
	StartsOn       date.Date
	EndsOn         date.Date
	Status         models.EventStatus
	PayerGuestID   *int64
	PayerCompanyID *int64
	NewGuestName   string
	NewGuestPhone  *string
	Notes          *string
}

// CreateEvent takes the next event number and creates the event and its folio in one transaction.
func CreateEvent(ctx context.Context, prop *models.Property, actor *models.User, input EventInput) (models.Event, error) {
	if input.Status != models.EventTentative {
		input.Status = models.EventConfirmed
	}
	if input.Status == models.EventTentative && !input.StartsOn.After(prop.BusinessDate) {
		return models.Event{}, errEventTentativeStart
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Event, error) {
		guestID, companyID, err := resolveEventPayer(ctx, prop, input)
		if err != nil {
			return models.Event{}, err
		}
		if input.EndsOn.Before(input.StartsOn) {
			return models.Event{}, errEventDatesInvalid
		}
		next, err := core.NextPropertySequence(ctx, "events", prop.ID)
		if err != nil {
			return models.Event{}, err
		}
		event := models.Event{
			PropertyID: prop.ID, Number: fmt.Sprintf("EV-%s-%05d", prop.Code, next), Name: strings.TrimSpace(input.Name),
			PayerGuestID: guestID, PayerCompanyID: companyID, StartsOn: input.StartsOn, EndsOn: input.EndsOn,
			Status: input.Status, Notes: core.TrimOptional(input.Notes),
		}
		if err := model.Create(ctx, &event); err != nil {
			return event, err
		}
		if _, err := createEventFolio(ctx, prop, event); err != nil {
			return event, err
		}
		return event, core.LogActivity(ctx, new(prop.ID), actor, "events.created", "event", event.ID, map[string]any{
			"number": event.Number, "name": event.Name, "status": string(event.Status),
		})
	})
}

// UpdateEvent changes name, payer, dates and notes. New dates must keep every live booking inside.
func UpdateEvent(ctx context.Context, prop *models.Property, actor *models.User, eventID int64, input EventInput) (models.Event, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Event, error) {
		event, err := lockEvent(ctx, prop.ID, eventID)
		if err != nil {
			return event, err
		}
		if !event.Status.Open() {
			return event, errEventNotOpen
		}
		if input.EndsOn.Before(input.StartsOn) {
			return event, errEventDatesInvalid
		}
		outside, err := db.SelectOne[bool](ctx, `select exists(select 1 from facility_bookings where event_id = ? and status <> 'cancelled'
			and (booking_date < ? or booking_date > ?))`, event.ID, input.StartsOn, input.EndsOn)
		if err != nil {
			return event, err
		}
		if outside {
			return event, errBookingOutsideEvent
		}
		guestID, companyID, err := resolveEventPayer(ctx, prop, input)
		if err != nil {
			return event, err
		}
		event.Name, event.StartsOn, event.EndsOn, event.Notes = strings.TrimSpace(input.Name), input.StartsOn, input.EndsOn, core.TrimOptional(input.Notes)
		event.PayerGuestID, event.PayerCompanyID = guestID, companyID
		if err := model.Save(ctx, &event); err != nil {
			return event, err
		}
		if _, err := db.Exec(ctx, "update folios set payer_guest_id = ?, payer_company_id = ?, updated_at = now() where event_id = ? and status = 'open'",
			guestID, companyID, event.ID); err != nil {
			return event, err
		}
		return event, core.LogActivity(ctx, new(prop.ID), actor, "events.updated", "event", event.ID, map[string]any{"name": event.Name})
	})
}

// ConfirmEvent moves a Tentative event and its bookings to Confirmed, running the clash check for each booking in
// turn. A refusal confirms nothing.
func ConfirmEvent(ctx context.Context, prop *models.Property, actor *models.User, eventID int64) (models.Event, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Event, error) {
		event, err := lockEvent(ctx, prop.ID, eventID)
		if err != nil || event.Status != models.EventTentative {
			if err == nil {
				err = facilityRefusal("event_not_tentative", "Only a Tentative event can be confirmed.")
			}
			return event, err
		}
		bookings, err := db.Select[models.FacilityBooking](ctx, "select * from facility_bookings where event_id = ? and status = 'tentative' order by booking_date, starts_at, id for update", event.ID)
		if err != nil {
			return event, err
		}
		for _, b := range bookings {
			f, err := lockFacility(ctx, prop.ID, b.FacilityID)
			if err != nil {
				return event, err
			}
			fits, err := facilityFits(ctx, f, b.BookingDate, b.StartsAt, b.EndsAt, b.Quantity, b.Private, b.ID)
			if err != nil {
				return event, err
			}
			if !fits {
				return event, errFacilityFull(f.Name)
			}
			if _, err := db.Exec(ctx, "update facility_bookings set status = 'confirmed', updated_at = now() where id = ?", b.ID); err != nil {
				return event, err
			}
		}
		return event, setEventStatusTx(ctx, prop, actor, &event, models.EventConfirmed, "events.confirmed")
	})
}

// CancelEvent cancels the event and its bookings. The folio stays Open for staff to refund or charge a fee by hand.
func CancelEvent(ctx context.Context, prop *models.Property, actor *models.User, eventID int64) (models.Event, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Event, error) {
		event, err := lockEvent(ctx, prop.ID, eventID)
		if err != nil {
			return event, err
		}
		if !event.Status.CanTransitionTo(models.EventCancelled) {
			return event, errEventNotOpen
		}
		if _, err := cancelOwnerFacilityBookingsTx(ctx, prop, actor, "event_id", event.ID); err != nil {
			return event, err
		}
		now := date.Now(ctx)
		event.CancelledAt, event.CancelledBy = &now, actorID(actor)
		return event, setEventStatusTx(ctx, prop, actor, &event, models.EventCancelled, "events.cancelled")
	})
}

func setEventStatusTx(ctx context.Context, prop *models.Property, actor *models.User, event *models.Event, next models.EventStatus, logEvent string) error {
	from := event.Status
	event.Status = next
	if err := model.Save(ctx, event); err != nil {
		return err
	}
	return core.LogActivity(ctx, new(prop.ID), actor, logEvent, "event", event.ID, map[string]any{"from": string(from), "to": string(next)})
}

func lockEvent(ctx context.Context, propertyID, eventID int64) (models.Event, error) {
	return db.SelectOne[models.Event](ctx, "select * from events where property_id = ? and id = ? for update", propertyID, eventID)
}

// FindEvent loads one event of the property.
func FindEvent(ctx context.Context, propertyID, eventID int64) (models.Event, error) {
	return model.Query[models.Event]().WhereEq("property_id", propertyID).WhereEq("id", eventID).First(ctx)
}

func resolveEventPayer(ctx context.Context, prop *models.Property, input EventInput) (*int64, *int64, error) {
	name := strings.TrimSpace(input.NewGuestName)
	switch {
	case input.PayerCompanyID != nil && input.PayerGuestID == nil && name == "":
		ok, err := db.SelectOne[bool](ctx, "select exists(select 1 from companies where property_id = ? and id = ?)", prop.ID, *input.PayerCompanyID)
		if err != nil || !ok {
			return nil, nil, firstErr(err, errEventPayer)
		}
		return nil, input.PayerCompanyID, nil
	case input.PayerGuestID != nil && input.PayerCompanyID == nil:
		ok, err := db.SelectOne[bool](ctx, "select exists(select 1 from guests where property_id = ? and id = ? and merged_into_id is null)", prop.ID, *input.PayerGuestID)
		if err != nil || !ok {
			return nil, nil, firstErr(err, errEventPayer)
		}
		return input.PayerGuestID, nil, nil
	case name != "" && input.PayerCompanyID == nil:
		guest, err := FindOrCreateGuest(ctx, prop.ID, name, nil, input.NewGuestPhone, nil)
		return &guest.ID, nil, err
	default:
		return nil, nil, errEventPayer
	}
}

func firstErr(err, fallback error) error {
	if err != nil {
		return err
	}
	return fallback
}
