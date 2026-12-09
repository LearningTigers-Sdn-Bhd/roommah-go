package guestapp

import (
	"context"

	"go.laravel.com/model"

	"app/actions/ledger"
	"app/models"
)

func ConciergeStayFacts(ctx context.Context, prop *models.Property, stayID int64) (map[string]any, error) {
	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", stayID).
		With("unit_type", "unit").First(ctx)
	if err != nil {
		return nil, err
	}
	facts := formatConciergeStay(stay)
	delete(facts, "guestName")
	delete(facts, "shortCode")
	if stay.Status != models.StayCheckedIn {
		delete(facts, "unitName")
	}
	folio, err := ledger.BuildFolioStatement(ctx, prop, &stay)
	if err != nil {
		return nil, err
	}
	facts["currency"] = folio.Currency
	facts["balanceDue"] = "0.00"
	if folio.Balance != nil {
		facts["balanceDue"] = *folio.Balance
	}
	return facts, nil
}
