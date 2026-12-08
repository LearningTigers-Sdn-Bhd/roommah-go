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
	AgeLabel string
}

type agentChargeProjection struct {
	Label      string
	Taxes      []models.Tax
	Company    bool
	GuestTaxes map[int64]bool
}

func scheduledAgentBill(ctx context.Context, prop *models.Property, group models.StayGroup) ([]agentBillEntry, error) {
	stays, err := liveGroupStays(ctx, prop.ID, group.ID)
	if err != nil {
		return nil, err
	}
	var entries []agentBillEntry
	for _, stay := range stays {
		rows, err := projectStayCharges(ctx, prop, stay)
		if err != nil {
			return nil, err
		}
		entries = append(entries, rows...)
	}
	return entries, nil
}

func liveGroupStays(ctx context.Context, propertyID, groupID int64) ([]models.Stay, error) {
	return model.Query[models.Stay]().WhereEq("property_id", propertyID).WhereEq("stay_group_id", groupID).
		WhereIn("status", []models.StayStatus{models.StayConfirmed, models.StayCheckedIn}).OrderBy("id").Get(ctx)
}

func projectStayCharges(ctx context.Context, prop *models.Property, stay models.Stay) ([]agentBillEntry, error) {
	charges, err := projectedAgentCharges(ctx, prop.ID, stay.ID)
	if err != nil {
		return nil, err
	}
	projections := map[int64]agentChargeProjection{}
	var entries []agentBillEntry
	for _, charge := range charges {
		var itemID int64
		if charge.ItemID != nil {
			itemID = *charge.ItemID
		}
		projection, ok := projections[itemID]
		if !ok {
			projection, err = loadAgentChargeProjection(ctx, prop, stay, charge.ItemID)
			if err != nil {
				return nil, err
			}
			projections[itemID] = projection
		}
		rows, err := projection.billEntries(charge)
		if err != nil {
			return nil, err
		}
		entries = append(entries, rows...)
	}
	return entries, nil
}

func loadAgentChargeProjection(ctx context.Context, prop *models.Property, stay models.Stay, itemID *int64) (agentChargeProjection, error) {
	label, key, taxes, err := agentChargeDetails(ctx, prop, stay, itemID)
	if err != nil {
		return agentChargeProjection{}, err
	}
	folio, err := routedChargeFolio(ctx, prop.ID, stay, key, false)
	if db.IsNotFound(err) {
		folio, _, err = loadActiveFolio(ctx, prop.ID, stay.ID)
	}
	if err != nil {
		return agentChargeProjection{}, err
	}
	projection := agentChargeProjection{Label: label, Taxes: taxes, Company: folio.PayerCompanyID != nil}
	if projection.Company && itemID == nil {
		projection.GuestTaxes, err = guestCollectedTaxIDs(ctx, prop, stay, folio.ID)
	}
	return projection, err
}

func (p agentChargeProjection) billEntries(charge scheduledAgentCharge) ([]agentBillEntry, error) {
	result, err := access.CalculateTaxes(charge.Amount, charge.Quantity, p.Taxes)
	if err != nil {
		return nil, err
	}
	rows := []agentBillEntry{{p.Label + charge.AgeLabel, charge.Quantity, result.Net, models.TransactionCharge, p.Company}}
	for _, tax := range result.Taxes {
		rows = append(rows, agentBillEntry{tax.Name, 1, tax.Amount, models.TransactionTax, p.Company && !p.GuestTaxes[tax.TaxID]})
	}
	return rows, nil
}

func agentChargeDetails(ctx context.Context, prop *models.Property, stay models.Stay, itemID *int64) (string, chargeRoutingKey, []models.Tax, error) {
	if itemID == nil {
		key, err := nightlyChargeRoutingKey(ctx, prop.ID)
		if err != nil {
			return "", key, nil, err
		}
		taxes, err := TaxesForStay(ctx, prop, stay)
		return "Unit nights", key, taxes, err
	}
	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("id", *itemID).First(ctx)
	if err != nil {
		return "", chargeRoutingKey{}, nil, err
	}
	key, err := itemChargeRoutingKey(ctx, prop.ID, &item)
	if err != nil {
		return "", key, nil, err
	}
	taxes, err := TaxesForStayItem(ctx, prop, stay, &item)
	return item.Name, key, taxes, err
}

func projectedAgentCharges(ctx context.Context, propertyID, stayID int64) ([]scheduledAgentCharge, error) {
	return db.Select[scheduledAgentCharge](ctx, `
		select n.amount, 1 as quantity, null::bigint as charge_item_id, '' as age_label
		from stay_nights n join stays s on s.id = n.stay_id
		where s.property_id = ? and s.id = ? and n.amount > 0 and not exists (
			select 1 from folio_lines l join folios f on f.id = l.folio_id
			where f.property_id = s.property_id and f.status <> 'voided' and l.source_type = 'stay_night' and l.source_id = n.id
		)
		union all
		select s.day_use_amount, 1, null::bigint, ''
 from stays s where s.property_id = ? and s.id = ? and s.stay_type = 'day_use' and not exists (
  select 1 from folio_lines l join folios f on f.id = l.folio_id
  where f.property_id = s.property_id and f.status <> 'voided' and l.idempotency_key = 'dayuse:' || s.id
 )
 union all
 select a.unit_amount * a.quantity, a.quantity, a.charge_item_id, coalesce(' · ' || g.label, '')
		from stay_add_ons a join stays s on s.id = a.stay_id
		left join property_age_groups g on g.property_id = s.property_id and g.id = a.age_group_id
		where s.property_id = ? and s.id = ? and a.folio_line_id is null
	`, propertyID, stayID, propertyID, stayID, propertyID, stayID)
}
