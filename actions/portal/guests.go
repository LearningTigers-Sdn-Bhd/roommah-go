package portal

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

var (
	ErrGuestEditClosed = errors.New("Guest details can be changed until check-in on the arrival date.")
	ErrGuestCapacity   = errors.New("This unit has reached its guest capacity.")
	ErrGuestShared     = errors.New("This guest is on another booking. Contact the property to update their details.")
)

type BookingGuest struct {
	ID      int64 `json:"id"`
	StayID  int64 `json:"stay_id"`
	Primary bool  `json:"primary" db:"is_primary"`
	GuestInput
}

func BookingGuests(ctx context.Context, propertyID, groupID int64) ([]BookingGuest, error) {
	return db.Select[BookingGuest](ctx, `
		select g.id, sg.stay_id, sg.is_primary as is_primary, g.name, g.email, g.phone,
			g.nationality_code as nationality, g.date_of_birth as birth_date, g.gender,
			g.address_line1 as address, g.city, g.country_code as country
		from stay_guests sg join stays s on s.id = sg.stay_id
		join guests g on g.property_id = s.property_id and g.id = sg.guest_id
		where s.property_id = ? and s.stay_group_id = ? order by s.id, sg.is_primary desc, g.id`, propertyID, groupID)
}

func GuestEditAllowed(today date.Date, company models.Company, stay models.Stay) bool {
	return company.Status == models.CompanyActive && stay.Status == models.StayConfirmed && !today.After(stay.ArrivalDate)
}

func SaveBookingGuest(ctx context.Context, prop *models.Property, actor *models.User, companyID, groupID, stayID, guestID int64, input GuestInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		company, err := lockActiveCompany(ctx, prop.ID, companyID, actor.ID)
		if err != nil {
			return err
		}
		if _, err := lockBooking(ctx, prop.ID, company.ID, groupID); err != nil {
			return err
		}
		stay, err := ledger.LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return err
		}
		if stay.StayGroupID == nil || *stay.StayGroupID != groupID {
			return &db.NotFoundError{}
		}
		if !GuestEditAllowed(prop.BusinessDate, company, stay) {
			return ErrGuestEditClosed
		}
		if guestID == 0 {
			return addBookingGuest(ctx, prop, actor, stay, input)
		}
		return updateBookingGuest(ctx, prop, actor, stay, guestID, input)
	})
}

func addBookingGuest(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, input GuestInput) error {
	unit, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereEq("id", stay.UnitTypeID).First(ctx)
	if err != nil {
		return err
	}
	guestCount, err := model.Query[models.StayGuest]().WhereEq("stay_id", stay.ID).Count(ctx)
	if err != nil {
		return err
	}
	if int(guestCount) >= unit.MaxAdults+unit.MaxChildren {
		return ErrGuestCapacity
	}
	guest, err := ledger.CreateGuest(ctx, prop, actor, input.LedgerInput())
	if err != nil {
		return err
	}
	if err := ledger.SavePortalGuestIdentity(ctx, prop, actor, guest.ID, input.DocumentType, input.DocumentNumber); err != nil {
		return err
	}
	if err := model.Create(ctx, &models.StayGuest{StayID: stay.ID, GuestID: guest.ID}); err != nil {
		return err
	}
	return core.LogActivity(ctx, &prop.ID, actor, "reservation.guests_updated", "stay", stay.ID, map[string]any{"guest_id": guest.ID})
}

func updateBookingGuest(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, guestID int64, input GuestInput) error {
	_, err := model.Query[models.StayGuest]().WhereEq("stay_id", stay.ID).WhereEq("guest_id", guestID).First(ctx)
	if err != nil {
		return err
	}
	shared, err := db.SelectOne[bool](ctx, `select exists(select 1 from stay_guests sg
		join stays s on s.id = sg.stay_id
		where s.property_id = ? and sg.guest_id = ? and s.stay_group_id is distinct from ?)
		or exists(select 1 from stay_groups g where g.property_id = ? and g.booker_id = ? and g.id <> ?)`,
		prop.ID, guestID, *stay.StayGroupID, prop.ID, guestID, *stay.StayGroupID)
	if err != nil {
		return err
	}
	if shared {
		return ErrGuestShared
	}
	if _, err := ledger.UpdateGuest(ctx, prop, actor, guestID, input.LedgerInput()); err != nil {
		return err
	}
	return ledger.SavePortalGuestIdentity(ctx, prop, actor, guestID, input.DocumentType, input.DocumentNumber)
}
