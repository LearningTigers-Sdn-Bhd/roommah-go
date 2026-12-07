package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/models"
)

type scheduledAgentCharge struct {
	Amount   numeric.Decimal
	Quantity int
	ItemID   *int64 `db:"charge_item_id"`
}

func agentScheduledAmounts(ctx context.Context, prop *models.Property, group models.StayGroup) (numeric.Decimal, error) {
	total := numeric.FromInt(0).Round(2)
	if group.BillingMode == models.BillingEachPays {
		return total, nil
	}
	stays, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("stay_group_id", group.ID).
		WhereIn("status", []models.StayStatus{models.StayConfirmed, models.StayCheckedIn}).Get(ctx)
	if err != nil {
		return total, err
	}
	for _, stay := range stays {
		charges, err := projectedAgentCharges(ctx, prop.ID, stay.ID, group.BillingMode == models.BillingMasterPaysAll)
		if err != nil {
			return total, err
		}
		for _, charge := range charges {
			taxes, err := projectedChargeTaxes(ctx, prop, stay, charge.ItemID)
			if err != nil {
				return total, err
			}
			result, err := access.CalculateTaxes(charge.Amount, charge.Quantity, taxes)
			if err != nil {
				return total, err
			}
			total = total.Add(result.Gross)
		}
	}
	return total, nil
}

func projectedChargeTaxes(ctx context.Context, prop *models.Property, stay models.Stay, itemID *int64) ([]models.Tax, error) {
	if itemID == nil {
		return TaxesForStay(ctx, prop, stay)
	}
	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("id", *itemID).First(ctx)
	if err != nil {
		return nil, err
	}
	return TaxesForStayItem(ctx, prop, stay, &item)
}

func projectedAgentCharges(ctx context.Context, propertyID, stayID int64, withAddOns bool) ([]scheduledAgentCharge, error) {
	return db.Select[scheduledAgentCharge](ctx, `
		select n.amount, 1 as quantity, null::bigint as charge_item_id from stay_nights n join stays s on s.id = n.stay_id
		where s.property_id = ? and s.id = ? and n.amount > 0 and not exists (
			select 1 from folio_lines l join folios f on f.id = l.folio_id
			where f.property_id = s.property_id and f.status <> 'voided' and l.source_type = 'stay_night' and l.source_id = n.id
		)
		union all
		select a.unit_amount * a.quantity, a.quantity, a.charge_item_id from stay_add_ons a join stays s on s.id = a.stay_id
		where ? and s.property_id = ? and s.id = ? and a.folio_line_id is null
	`, propertyID, stayID, withAddOns, propertyID, stayID)
}
