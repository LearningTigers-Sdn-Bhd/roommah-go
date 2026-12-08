package ledger

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrRoutingSelectors    = errors.New("Select one charge code, one category, or all charges.")
	ErrRoutingOutsideGroup = errors.New("Select a unit and folio from this reservation.")
	ErrRoutingRuleExists   = errors.New("A rule already exists for these selectors.")
	ErrRoutingRuleManual   = errors.New("Change the billing mode to remove this rule.")
)

type chargeRoutingKey struct {
	CodeID   *int64
	Category models.TransactionCategory
}

func nightlyChargeRoutingKey(ctx context.Context, propertyID int64) (chargeRoutingKey, error) {
	id, err := db.SelectOne[int64](ctx, "select id from transaction_codes where property_id = ? and system_key = 'unit_revenue'", propertyID)
	if db.IsNotFound(err) {
		return chargeRoutingKey{Category: models.CatUnit}, nil
	}
	return chargeRoutingKey{CodeID: &id, Category: models.CatUnit}, err
}

func itemChargeRoutingKey(ctx context.Context, propertyID int64, item *models.ChargeItem) (chargeRoutingKey, error) {
	if item == nil {
		return chargeRoutingKey{Category: models.CatFee}, nil
	}
	code, err := model.Query[models.TransactionCode]().WhereEq("id", item.TransactionCodeID).WhereEq("property_id", propertyID).First(ctx)
	return chargeRoutingKey{CodeID: &code.ID, Category: code.Category}, err
}

func targetFolioForCharge(ctx context.Context, prop *models.Property, stay models.Stay, key chargeRoutingKey) (models.Folio, error) {
	folio, err := routedChargeFolio(ctx, prop.ID, stay, key, true)
	if !db.IsNotFound(err) {
		return folio, err
	}
	return FindOrCreateFolio(ctx, prop, &stay)
}

func routedChargeFolio(ctx context.Context, propertyID int64, stay models.Stay, key chargeRoutingKey, lock bool) (models.Folio, error) {
	if stay.StayGroupID == nil {
		return models.Folio{}, sql.ErrNoRows
	}
	query := `
		select f.* from folio_routing_rules r
		join stay_groups g on g.id = r.stay_group_id and g.property_id = ?
		join folios f on f.id = r.target_folio_id and f.property_id = g.property_id
		where g.id = ? and (r.stay_id is null or r.stay_id = ?)
			and (r.transaction_code_id is null or r.transaction_code_id = ?)
			and (r.category is null or r.category = ?)
		order by (r.transaction_code_id is not null) desc, (r.category is not null) desc, (r.stay_id is not null) desc
		limit 1`
	if lock {
		query += " for update of f"
	}
	return db.SelectOne[models.Folio](ctx, query, propertyID, *stay.StayGroupID, stay.ID, key.CodeID, key.Category)
}

func lockGroupFolio(ctx context.Context, propertyID, groupID, folioID int64) (models.Folio, error) {
	return db.SelectOne[models.Folio](ctx, `
		select f.* from folios f where f.property_id = ? and f.id = ? and (
			f.master_stay_group_id = ? or f.third_party_stay_group_id = ? or exists(
				select 1 from stays s where s.id = f.stay_id and s.property_id = f.property_id and s.stay_group_id = ?))
		for update
	`, propertyID, folioID, groupID, groupID, groupID)
}
