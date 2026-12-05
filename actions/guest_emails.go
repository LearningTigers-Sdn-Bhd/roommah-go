package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/events"
	"app/mails"
	"app/models"
)

var (
	ErrGuestHasNoEmail    = errors.New("this guest has no email address on file")
	ErrGuestEmailInvalid  = errors.New("unknown guest email type")
	ErrUnknownPlaceholder = errors.New("unknown placeholder in email template")
)

type GuestEmailOptions struct {
	BookingCode    *string
	Amount         string
	ActionLabel    string
	ActionURL      string
	IdempotencyKey *string
	SkipIfNoEmail  bool
}

func QueueGuestEmail(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, kind models.GuestEmailKind, opts GuestEmailOptions) (bool, error) {
	if !models.IsValidGuestEmailKind(kind) {
		return false, ErrGuestEmailInvalid
	}

	stay, err := model.Query[models.Stay]().
		WhereEq("id", stayID).WhereEq("property_id", prop.ID).
		With("guest", "unit").First(ctx)
	if err != nil {
		return false, err
	}
	if stay.Guest == nil || stay.Guest.Email == nil || strings.TrimSpace(*stay.Guest.Email) == "" {
		if opts.SkipIfNoEmail {
			return false, nil
		}
		return false, ErrGuestHasNoEmail
	}

	if opts.IdempotencyKey != nil && *opts.IdempotencyKey != "" {
		exists, err := db.SelectOne[bool](ctx, "select exists(select 1 from mail_logs where property_id = ? and idempotency_key = ?)", prop.ID, *opts.IdempotencyKey)
		if err != nil {
			return false, err
		}
		if exists {
			return false, nil
		}
	}

	subject, body, err := loadResolvedGuestTemplate(ctx, prop.ID, kind)
	if err != nil {
		return false, err
	}

	var doorCode, doorWindow string
	if kind == models.EmailCheckInDetails {
		view := DecryptStayActivePasscode(ctx, prop, stay)
		if view.Status == "active" {
			doorCode, doorWindow = view.Code, view.Window
		}
		if opts.ActionURL == "" {
			if link, lErr := BuildGuestConciergeURL(ctx, prop, stay.ID); lErr == nil {
				opts.ActionURL = link
				opts.ActionLabel = "Open your stay page"
			}
		}
	}

	payload := buildGuestEmailPayload(prop, stay, subject, body, doorCode, doorWindow, opts)
	mailable := mailableForKind(kind, payload)
	recipient := mail.Addr(strings.TrimSpace(*stay.Guest.Email), stay.Guest.Name)

	// The mail log row is written first and the mail queued in the same transaction (database queue), so the
	// unique idempotency key stops a second send and a failed log insert never leaves a queued mail behind.
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := recordMailLog(ctx, prop.ID, new(stay.ID), models.RecipientGuest, nil, string(kind), opts.IdempotencyKey, actor); err != nil {
			return err
		}
		if err := mail.To(recipient).Queue(ctx, mailable); err != nil {
			return err
		}
		// Never log guest email, guest name, phone, or document number.
		return LogActivity(ctx, new(prop.ID), actor, "guest_email.queued", "stay", stay.ID, map[string]any{
			"email_type": string(kind), "recipient_kind": string(models.RecipientGuest),
		})
	})
	if opts.IdempotencyKey != nil && db.IsUniqueViolation(err) {
		return false, nil
	}
	return err == nil, err
}

func QueuePreArrivalEmails(ctx context.Context) (int, error) {
	props, err := model.Query[models.Property]().WhereEq("status", models.PropertyLive).OrderBy("id").Get(ctx)
	if err != nil {
		return 0, err
	}
	queued := 0
	var errs []error
	for i := range props {
		n, err := queuePropertyPreArrivals(ctx, &props[i])
		queued += n
		if err != nil {
			// One property failing must not stop reminders for the others.
			errs = append(errs, fmt.Errorf("property %s: %w", props[i].Code, err))
		}
	}
	return queued, errors.Join(errs...)
}

func queuePropertyPreArrivals(ctx context.Context, prop *models.Property) (int, error) {
	tomorrow := prop.BusinessDate.AddDays(1)
	stays, err := model.Query[models.Stay]().
		WhereEq("property_id", prop.ID).
		WhereEq("status", models.StayConfirmed).
		WhereEq("arrival_date", tomorrow).
		OrderBy("id").Get(ctx)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, s := range stays {
		_ = event.Dispatch(ctx, events.StayPasscodeSyncNeeded{PropertyID: prop.ID, StayID: s.ID})
		key := fmt.Sprintf("pre_arrival:%d", s.ID)
		actionURL, err := BuildGuestPreCheckInURL(ctx, prop, s.ID)
		if err != nil {
			return count, err
		}
		sent, err := QueueGuestEmail(ctx, prop, nil, s.ID, models.EmailPreArrival, GuestEmailOptions{
			ActionLabel:    "Complete online pre-check-in",
			ActionURL:      actionURL,
			IdempotencyKey: &key,
			SkipIfNoEmail:  true,
		})
		if err != nil {
			return count, err
		}
		if sent {
			count++
		}
	}
	return count, nil
}

func buildGuestEmailPayload(prop *models.Property, stay models.Stay, subjectTpl, bodyTpl, doorCode, doorWindow string, opts GuestEmailOptions) mails.GuestEmailPayload {
	unitName := ""
	if stay.Unit != nil {
		unitName = stay.Unit.Name
	}
	amount := opts.Amount
	if amount == "" {
		amount = prop.Currency + " 0.00"
	}

	replacer := strings.NewReplacer(
		"{guest_name}", stay.Guest.Name,
		"{property_name}", prop.Name,
		"{reference}", stay.Reference,
		"{unit_name}", unitName,
		"{arrival_date}", stay.ArrivalDate.String(),
		"{departure_date}", stay.DepartureDate.String(),
		"{amount}", amount,
		"{door_code}", doorCode,
	)

	replyTo := ""
	if prop.ContactEmail != nil {
		replyTo = strings.TrimSpace(*prop.ContactEmail)
	}

	return mails.GuestEmailPayload{
		PropertyName:   prop.Name,
		Subject:        replacer.Replace(subjectTpl),
		Body:           replacer.Replace(bodyTpl),
		Reference:      stay.Reference,
		BookingCode:    opts.BookingCode,
		UnitName:       unitName,
		ArrivalDate:    stay.ArrivalDate.String(),
		DepartureDate:  stay.DepartureDate.String(),
		Amount:         opts.Amount,
		DoorCode:       doorCode,
		DoorCodeWindow: doorWindow,
		ActionLabel:    opts.ActionLabel,
		ActionURL:      opts.ActionURL,
		ReplyToEmail:   replyTo,
	}
}

func mailableForKind(kind models.GuestEmailKind, payload mails.GuestEmailPayload) mail.Mailable {
	switch kind {
	case models.EmailBookingCancellation:
		return mails.BookingCancellation{GuestEmailPayload: payload}
	case models.EmailBookingConfirmation:
		return mails.BookingConfirmation{GuestEmailPayload: payload}
	case models.EmailPreArrival:
		return mails.PreArrival{GuestEmailPayload: payload}
	case models.EmailCheckInDetails:
		return mails.CheckInDetails{GuestEmailPayload: payload}
	default:
		return mails.Receipt{GuestEmailPayload: payload}
	}
}

func recordMailLog(
	ctx context.Context,
	propertyID int64,
	stayID *int64,
	recipientKind models.MailRecipientKind,
	recipientUserID *int64,
	emailType string,
	idempotencyKey *string,
	actor *models.User,
) error {
	var triggeredBy *int64
	if actor != nil {
		triggeredBy = new(actor.ID)
	}
	now := date.Now(ctx)
	entry := models.MailLog{
		PropertyID:      propertyID,
		StayID:          stayID,
		RecipientKind:   recipientKind,
		RecipientUserID: recipientUserID,
		EmailType:       emailType,
		Status:          models.MailLogQueued,
		IdempotencyKey:  idempotencyKey,
		TriggeredBy:     triggeredBy,
		QueuedAt:        now,
	}
	return model.Create(ctx, &entry)
}
