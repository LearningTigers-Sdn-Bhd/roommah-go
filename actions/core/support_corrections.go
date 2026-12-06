package core

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

func RecordSupportCorrection(ctx context.Context, prop *models.Property, folio *models.Folio, kind models.SupportCorrectionKind, amount numeric.Decimal) error {
	session := CurrentSupportSession(ctx)
	if session == nil {
		return nil
	}
	correction := models.SupportMoneyCorrection{
		PropertyID: prop.ID, SupportSessionID: session.ID, FolioID: folio.ID,
		Kind: kind, Amount: amount.Abs(), CreatedAt: date.Now(ctx),
	}
	if err := model.Create(ctx, &correction); err != nil {
		return err
	}
	owners, err := ActivePropertyOwners(ctx, prop.ID)
	if err != nil {
		return err
	}
	for _, owner := range owners {
		notif := models.StaffNotification{
			PropertyID: prop.ID, UserID: owner.ID, NotificationType: models.NotifSupportCorrection,
			Title:     kind.Label() + " during support access",
			Body:      fmt.Sprintf("%s %s · Folio %s. Support reason: %s", prop.Currency, amount.Abs().Round(2).String(), folio.Number, session.Reason),
			ActionURL: fmt.Sprintf("/p/%s/stays/%d", prop.Code, folio.StayID),
		}
		if err := model.Create(ctx, &notif); err != nil {
			return err
		}
	}
	return nil
}
