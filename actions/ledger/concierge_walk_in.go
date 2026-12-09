package ledger

import (
	"context"
	"fmt"

	"go.laravel.com/event"

	"app/actions/core"
	"app/events"
	"app/models"
)

// CreateGuestWalkInTx uses the standard booking rules. The caller announces the stay when its payment condition is met.
func CreateGuestWalkInTx(ctx context.Context, p *models.Property, input CreateStayInput) (models.Stay, error) {
	input.deferBookingAnnouncement = true
	stay, err := createStayTx(ctx, p, nil, input)
	if err != nil {
		return stay, err
	}
	if _, err := FindOrCreateFolio(ctx, p, &stay); err != nil {
		return stay, err
	}
	if stay.IsDayUse() {
		return stay, nil
	}
	return stay, event.Dispatch(ctx, events.ChannelARIDirty{
		PropertyID: p.ID, UnitTypeID: stay.UnitTypeID, Kind: models.ARIKindAvailability,
		From: stay.ArrivalDate, To: stay.DepartureDate.AddDays(-1),
	})
}

func AnnounceGuestWalkInTx(ctx context.Context, p *models.Property, stay models.Stay) error {
	if err := RecordBookingWebhook(ctx, p, stay, models.WebhookBookingCreated); err != nil {
		return err
	}
	link, err := core.BuildGuestConciergeURL(ctx, p, stay.ID)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("booking_confirmation:%d", stay.ID)
	if _, err := QueueGuestEmail(ctx, p, nil, stay.ID, models.EmailBookingConfirmation, GuestEmailOptions{
		IdempotencyKey: &key, ActionURL: link, ActionLabel: "Open your stay", BookingCode: stay.ShortCode, SkipIfNoEmail: true,
	}); err != nil {
		return err
	}
	return core.NotifyBookingCreated(ctx, p, nil, stay)
}
