package ledger

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func postUndatedAddOns(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay) error {
	query := model.Query[models.StayAddOn]().WhereEq("stay_id", stay.ID).WhereNull("folio_line_id").OrderBy("id")
	if !stay.IsDayUse() {
		query = query.WhereNull("service_date")
	}
	rows, err := query.Get(ctx)
	if err != nil || len(rows) == 0 {
		return err
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return err
	}
	for _, row := range rows {
		if err := postStayAddOnLocked(ctx, prop, actor, stay, row); err != nil {
			return err
		}
	}
	return nil
}

func postStayAddOnLocked(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, row models.StayAddOn) error {
	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("id", row.ChargeItemID).First(ctx)
	if err != nil {
		return err
	}
	description := item.Name
	if row.AgeGroupID != nil {
		label, err := db.SelectOne[string](ctx, "select label from property_age_groups where property_id = ? and id = ?", prop.ID, *row.AgeGroupID)
		if err != nil {
			return err
		}
		description += " · " + label
	}
	label, err := stayTransportAddOnLabel(ctx, prop.ID, row.ID)
	if err != nil {
		return err
	}
	if label != "" {
		description += " · " + label
	}
	target, err := itemChargeRoutingKey(ctx, prop.ID, &item)
	if err != nil {
		return err
	}
	folio, err := targetFolioForCharge(ctx, prop, stay, target)
	if err != nil {
		return err
	}
	if err := requireChargeFolioOpen(ctx, prop.ID, folio); err != nil {
		return err
	}
	taxes, err := PostingTaxesForStayItem(ctx, prop, stay, &item)
	if err != nil {
		return err
	}
	serviceDate := prop.BusinessDate
	if row.ServiceDate != nil {
		serviceDate = *row.ServiceDate
	}
	lines, err := writeFolioChargeLines(ctx, prop, actor, folio.ID, "stay_add_on", row.ID, &item, description,
		row.Quantity, row.UnitAmount, serviceDate, fmt.Sprintf("addon:%d", row.ID), taxes)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, "update stay_add_ons set folio_line_id = ?, updated_at = now() where stay_id = ? and id = ?", lines[0].ID, stay.ID, row.ID)
	return err
}

func postScheduledAddOn(ctx context.Context, prop *models.Property, stayID, rowID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := EnsureBusinessDateNotClosed(ctx, prop.ID, prop.BusinessDate); err != nil {
			return err
		}
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil || stay.Status != models.StayCheckedIn {
			return err
		}
		row, err := model.Query[models.StayAddOn]().WhereEq("stay_id", stay.ID).WhereEq("id", rowID).
			WhereEq("service_date", prop.BusinessDate).WhereNull("folio_line_id").First(ctx)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		return postStayAddOnLocked(ctx, prop, nil, stay, row)
	})
}

func runPostScheduledAddOnsStep(ctx context.Context, prop *models.Property, auditID int64, day date.Date) (int, error) {
	const step = "post_scheduled_add_ons"
	if done, _, failed, err := auditStepCompleted(ctx, auditID, step); err != nil || done {
		return failed, err
	}
	if err := resetStepExceptions(ctx, auditID, step); err != nil {
		return 0, err
	}
	type dueRow struct{ ID, StayID int64 }
	rows, err := db.Select[dueRow](ctx, `
		select a.id, a.stay_id from stay_add_ons a join stays s on s.id = a.stay_id
		where s.property_id = ? and s.status = ? and a.service_date = ? and a.folio_line_id is null order by a.id
	`, prop.ID, models.StayCheckedIn, day)
	if err != nil {
		return 0, err
	}
	failed := 0
	for _, row := range rows {
		if err := postScheduledAddOn(ctx, prop, row.StayID, row.ID); err != nil {
			failed++
			if err := createAuditException(ctx, prop.ID, auditID, step, row.StayID, fmt.Sprintf("add_on_%d", row.ID), err.Error()); err != nil {
				return failed, err
			}
		}
	}
	return failed, upsertAuditStep(ctx, prop.ID, auditID, step, len(rows)-failed, failed)
}
