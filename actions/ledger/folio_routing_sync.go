package ledger

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var ErrMasterHasPayments = errors.New("The Master folio holds payments.")

func syncGroupRouting(ctx context.Context, prop *models.Property, group models.StayGroup) error {
	master, err := findGroupMaster(ctx, prop.ID, group.ID)
	if err != nil && !db.IsNotFound(err) {
		return err
	}
	if master.ID == 0 && (group.CompanyID != nil || group.BillingMode != models.BillingEachPays) {
		count, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("stay_group_id", group.ID).
			WhereIn("status", []models.StayStatus{models.StayConfirmed, models.StayCheckedIn, models.StayCheckedOut}).Count(ctx)
		if err != nil {
			return err
		}
		if group.CompanyID != nil || count >= 2 {
			master, err = insertGroupFolio(ctx, prop, models.Folio{MasterStayGroupID: &group.ID, PayerCompanyID: group.CompanyID})
			if err != nil {
				return err
			}
		}
	}
	return syncAutomaticRules(ctx, group, master)
}

func syncAutomaticRules(ctx context.Context, group models.StayGroup, master models.Folio) error {
	var category *models.TransactionCategory
	if group.BillingMode == models.BillingMasterPays {
		category = new(models.CatUnit)
	}
	keep := master.ID != 0 && group.BillingMode != models.BillingEachPays
	if _, err := db.Exec(ctx, `
		delete from folio_routing_rules where stay_group_id = ? and source = 'billing_mode' and
			(not ? or target_folio_id <> ? or category is distinct from ?)
	`, group.ID, keep, master.ID, category); err != nil || !keep {
		return err
	}
	_, err := db.Exec(ctx, `
		insert into folio_routing_rules(stay_group_id, category, target_folio_id, source)
		values (?, ?, ?, 'billing_mode') on conflict do nothing
	`, group.ID, category, master.ID)
	return err
}

func findGroupMaster(ctx context.Context, propertyID, groupID int64) (models.Folio, error) {
	return db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and master_stay_group_id = ? and status <> 'voided' for update", propertyID, groupID)
}

func insertGroupFolio(ctx context.Context, prop *models.Property, folio models.Folio) (models.Folio, error) {
	next, err := core.NextPropertySequence(ctx, "folios", prop.ID)
	if err != nil {
		return models.Folio{}, err
	}
	folio.PropertyID, folio.Number, folio.Status = prop.ID, fmt.Sprintf("F-%s-%05d", prop.Code, next), models.FolioOpen
	err = model.Create(ctx, &folio)
	return folio, err
}

func guardMasterMoney(ctx context.Context, prop *models.Property, groupID int64) error {
	master, err := findGroupMaster(ctx, prop.ID, groupID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	paid, err := db.SelectOne[numeric.Decimal](ctx, `
		select coalesce(sum(case when refund_of_id is null then amount else -amount end), 0)
		from payments where property_id = ? and folio_id = ? and status = 'completed'
	`, prop.ID, master.ID)
	if err != nil {
		return err
	}
	if paid.Sign() > 0 {
		return fmt.Errorf("%w of %s %s. Refund them before changing billing.", ErrMasterHasPayments, prop.Currency, paid.Round(2))
	}
	return nil
}
