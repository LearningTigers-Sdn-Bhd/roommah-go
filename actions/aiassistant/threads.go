package aiassistant

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrThreadUnavailable = errors.New("This chat is unavailable. Start a new chat or contact the property.")
	ErrThreadClosed      = errors.New("This chat has ended. Start a new chat to ask another question.")
)

// ThreadAccess comes from the application's authenticated staff or signed guest context.
type ThreadAccess struct {
	Place           models.AIPlace
	StayID          *int64
	UserID          *int64
	AIConnectionID  *int64
	BookingClientID *int64
}

func OpenThread(ctx context.Context, prop *models.Property, access ThreadAccess, language string) (models.AIThread, error) {
	if err := authorizePlace(ctx, prop, access); err != nil {
		return models.AIThread{}, err
	}
	thread := models.AIThread{
		PropertyID: prop.ID, Place: access.Place, StayID: access.StayID, UserID: access.UserID, AIConnectionID: access.AIConnectionID, BookingClientID: access.BookingClientID,
		Status: models.AIThreadOpen, LastMessageAt: date.Now(ctx), Language: chatLanguage(language),
	}
	err := model.Create(ctx, &thread)
	return thread, err
}

func authorizePlace(ctx context.Context, prop *models.Property, access ThreadAccess) error {
	scope := placeScope(access.Place)
	if scope == "" || (access.BookingClientID != nil && access.Place != models.AIPlaceBookingEngine) || (access.AIConnectionID != nil && access.Place != models.AIPlaceAPI) || (access.Place == models.AIPlaceConciergeStay) != (access.StayID != nil) ||
		(access.Place == models.AIPlaceStaff) != (access.UserID != nil) {
		return ErrThreadUnavailable
	}
	on, err := IsOn(ctx, prop, scope)
	if err != nil {
		return err
	}
	if !on {
		return ErrThreadUnavailable
	}
	if access.StayID != nil {
		_, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", *access.StayID).First(ctx)
		if db.IsNotFound(err) {
			return ErrThreadUnavailable
		}
		return err
	}
	if access.UserID != nil {
		member, err := model.Query[models.PropertyMembership]().WhereEq("property_id", prop.ID).
			WhereEq("user_id", *access.UserID).WhereNull("deactivated_at").With("user").First(ctx)
		if db.IsNotFound(err) {
			return ErrThreadUnavailable
		}
		if err != nil {
			return err
		}
		if member.User == nil || !member.User.IsActive() || member.User.IsCompanyUser || member.User.IsUnitOwner {
			return ErrThreadUnavailable
		}
	}
	return nil
}

func placeScope(place models.AIPlace) models.AIScope {
	switch place {
	case models.AIPlaceConciergeLobby, models.AIPlaceConciergeStay:
		return models.AIScopeConcierge
	case models.AIPlaceStaff:
		return models.AIScopeStaff
	case models.AIPlaceBookingEngine:
		return models.AIScopeBookingEngine
	case models.AIPlaceAPI:
		return models.AIScopeAPI
	default:
		return ""
	}
}

func threadQuery(propertyID int64) *model.Builder[models.AIThread] {
	return model.Query[models.AIThread]().WhereEq("property_id", propertyID)
}

func lockThread(ctx context.Context, propertyID int64, id string) (models.AIThread, error) {
	thread, err := threadQuery(propertyID).WhereEq("id", id).LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		return thread, ErrThreadUnavailable
	}
	return thread, err
}

func lockActiveThread(ctx context.Context, thread *models.AIThread) (models.AIThread, error) {
	current, err := lockThread(ctx, thread.PropertyID, thread.ID)
	if err == nil && current.Status == models.AIThreadClosed {
		err = ErrThreadClosed
	}
	return current, err
}

func chatLanguage(raw string) *string {
	language, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(raw)), "-")
	if len(language) != 2 || language[0] < 'a' || language[0] > 'z' || language[1] < 'a' || language[1] > 'z' {
		return nil
	}
	return &language
}
