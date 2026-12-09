package guestrequests

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
	"app/notifications"
)

var (
	ErrStayRequestPending = errors.New("You already have an open request of this type. Your host will respond to that request.")
	ErrDetails            = errors.New("Describe the request in 1 to 1000 characters.")
	ErrType               = errors.New("Choose a request type.")
	ErrSource             = errors.New("Choose how the guest contacted you.")
	ErrLocation           = errors.New("Choose the stay or unit that needs attention.")
	ErrStayStatus         = errors.New("This booking cannot accept this request. Contact your host if you still need help.")
	ErrUnitMismatch       = errors.New("Choose a unit assigned to this stay.")
	ErrTransition         = errors.New("This request has already moved to another status. Refresh the queue and try again.")
	ErrResolutionClosed   = errors.New("This request was resolved on a closed business date. Open a new request.")
	ErrReason             = errors.New("Enter a cancellation reason of 1 to 500 characters.")
	ErrNoteTooLong        = errors.New("Use at most 500 characters for the resolution note.")
	ErrAssignee           = errors.New("Choose an active staff member who can resolve requests.")
)

type Intake struct {
	StayID  *int64
	UnitID  *int64
	Type    models.GuestRequestType
	Source  models.GuestRequestSource
	Details string
}

func Open(ctx context.Context, property *models.Property, actor *models.User, input Intake) (models.GuestRequest, error) {
	if err := validateIntake(actor, &input); err != nil {
		return models.GuestRequest{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.GuestRequest, error) {
		unit, err := requestUnit(ctx, property, input)
		if err != nil {
			return models.GuestRequest{}, err
		}
		g := models.GuestRequest{
			PropertyID: property.ID, StayID: input.StayID, UnitID: unit, Type: input.Type, Source: input.Source,
			Details: input.Details, Status: models.GuestRequestOpen, OpenedAt: date.Now(ctx), OpenedBusinessDate: property.BusinessDate,
		}
		if actor != nil {
			g.OpenedBy = new(actor.ID)
		}
		if err := model.Create(ctx, &g); err != nil {
			return g, err
		}
		if err := log(ctx, property, actor, g, "opened", map[string]any{"type": g.Type, "source": g.Source}); err != nil {
			return g, err
		}
		if actor != nil {
			return g, nil
		}
		return g, db.AfterCommit(ctx, func(ctx context.Context) error {
			staff, err := core.ActiveStaffWithPermission(ctx, property.ID, models.PermGuestRequestsManage, nil)
			if err != nil {
				return err
			}
			return notify(ctx, property, nil, g, staff, models.NotifGuestRequestOpened)
		})
	})
}

func validateIntake(actor *models.User, input *Intake) error {
	input.Details = strings.TrimSpace(input.Details)
	if n := utf8.RuneCountInString(input.Details); n == 0 || n > 1000 {
		return ErrDetails
	}
	if !input.Type.Valid() {
		return ErrType
	}
	if input.StayID == nil && input.UnitID == nil {
		return ErrLocation
	}
	if actor == nil {
		input.Source = models.GuestRequestGuestApp
		return nil
	}
	if !slices.ContainsFunc(models.GuestRequestSourceOptions(), func(option models.EnumOption) bool { return option.Value == string(input.Source) }) {
		return ErrSource
	}
	return nil
}

func requestUnit(ctx context.Context, p *models.Property, input Intake) (*int64, error) {
	unit := input.UnitID
	if input.StayID != nil {
		stay, err := ledger.LockStay(ctx, p.ID, *input.StayID)
		if err != nil {
			return nil, err
		}
		if !input.Type.Accepts(stay.Status) {
			return nil, ErrStayStatus
		}
		if input.Type == models.GuestRequestCheckOut || input.Type == models.GuestRequestRefund {
			exists, err := model.Query[models.GuestRequest]().WhereEq("property_id", p.ID).
				WhereEq("stay_id", stay.ID).WhereEq("type", input.Type).
				WhereIn("status", []models.GuestRequestStatus{models.GuestRequestOpen, models.GuestRequestInProgress}).Exists(ctx)
			if err != nil {
				return nil, err
			}
			if exists {
				return nil, ErrStayRequestPending
			}
		}
		if unit == nil {
			unit = stay.UnitID
		} else if stay.UnitID == nil || *unit != *stay.UnitID {
			matches, err := db.SelectOne[bool](ctx, `select exists(select 1 from stay_nights n
				join units u on u.id=n.unit_id where n.stay_id=? and n.unit_id=? and u.property_id=?)`, stay.ID, *unit, p.ID)
			if err != nil {
				return nil, err
			}
			if !matches {
				return nil, ErrUnitMismatch
			}
		}
	}
	if unit != nil {
		if _, err := model.Query[models.Unit]().WhereEq("property_id", p.ID).WhereEq("id", *unit).First(ctx); err != nil {
			return nil, err
		}
	}
	return unit, nil
}

func log(ctx context.Context, p *models.Property, actor *models.User, g models.GuestRequest, action string, changes map[string]any) error {
	changes["business_date"] = p.BusinessDate.String()
	return core.LogActivity(ctx, new(p.ID), actor, "guest_request."+action, "guest_request", g.ID, changes)
}

func notify(ctx context.Context, p *models.Property, actor *models.User, g models.GuestRequest, recipients []models.User, kind models.NotificationType) error {
	payload := notifications.StaffEventPayload{
		PropertyName: p.Name, Title: kind.Label(), Body: fmt.Sprintf("Request #%d needs attention.", g.ID),
		ActionLabel: "Open requests", ActionURL: fmt.Sprintf("/p/%s/requests?request=%d", p.Code, g.ID),
	}
	return core.DispatchStaffNotification(ctx, p.ID, actor, g.StayID, kind, recipients, payload, notifications.GuestRequest{RequestID: g.ID, StaffEventPayload: payload})
}
