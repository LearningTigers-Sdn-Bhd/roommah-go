package ledger

import (
	"context"
	"errors"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

var ErrThirdPartyPayer = errors.New("Choose one guest or company as the payer.")

func CreateThirdPartyFolio(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, guestID, companyID *int64) error {
	if (guestID == nil) == (companyID == nil) {
		return ErrThirdPartyPayer
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		group, err := LockStayGroup(ctx, prop.ID, groupID)
		if err != nil {
			return err
		}
		if guestID != nil {
			if _, err := findGroupBooker(ctx, prop.ID, *guestID); err != nil {
				return err
			}
		}
		if _, err := bookingCompany(ctx, prop.ID, companyID); err != nil {
			return err
		}
		folio, err := insertGroupFolio(ctx, prop, models.Folio{ThirdPartyStayGroupID: &group.ID, PayerGuestID: guestID, PayerCompanyID: companyID})
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "folio.third_party_created", "stay_group", group.ID, map[string]any{"folio_id": folio.ID})
	})
}
