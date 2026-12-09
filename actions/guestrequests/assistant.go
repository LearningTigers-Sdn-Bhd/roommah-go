package guestrequests

import (
	"context"
	"errors"

	"go.laravel.com/db"

	"app/actions/ledger"
	"app/models"
)

var ErrOpenRequestLimit = errors.New("You have five open requests. Contact the property if you need help with an urgent issue.")

func OpenFromAssistant(ctx context.Context, prop *models.Property, stayID int64, kind models.GuestRequestType, details string) (models.GuestRequest, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.GuestRequest, error) {
		if _, err := ledger.LockStay(ctx, prop.ID, stayID); err != nil {
			return models.GuestRequest{}, err
		}
		count, err := db.Table("guest_requests").WhereEq("property_id", prop.ID).WhereEq("stay_id", stayID).
			WhereIn("status", []models.GuestRequestStatus{models.GuestRequestOpen, models.GuestRequestInProgress}).Count(ctx)
		if err != nil {
			return models.GuestRequest{}, err
		}
		if count >= 5 {
			return models.GuestRequest{}, ErrOpenRequestLimit
		}
		return Open(ctx, prop, nil, Intake{StayID: &stayID, Type: kind, Details: details})
	})
}
