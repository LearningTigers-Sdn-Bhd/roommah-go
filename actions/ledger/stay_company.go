package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

type BookingCompanyOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func BookingCompanyOptions(ctx context.Context, propertyID int64) ([]BookingCompanyOption, error) {
	return db.Select[BookingCompanyOption](ctx, "select id, name from companies where property_id = ? and status = 'active' order by name, id", propertyID)
}

func UpdateStayGroupCompany(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, companyID *int64, reason *string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		return updateStayGroupCompanyTx(ctx, prop, actor, groupID, companyID, creditChangeCompany, reason)
	})
}

func updateStayGroupCompanyTx(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, companyID *int64, action creditAction, reason *string) error {
	group, err := LockStayGroup(ctx, prop.ID, groupID)
	if err != nil {
		return err
	}
	return saveReservationCompany(ctx, prop, actor, &group, companyID, action, reason)
}

func UpdateStayCompany(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, companyID *int64, reason *string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return err
		}
		return updateStayCompanyTx(ctx, prop, actor, &stay, companyID, creditChangeCompany, reason)
	})
}

func updateStayCompanyTx(ctx context.Context, prop *models.Property, actor *models.User, stay *models.Stay, companyID *int64, action creditAction, reason *string) error {
	if stay.StayGroupID != nil {
		return updateStayGroupCompanyTx(ctx, prop, actor, *stay.StayGroupID, companyID, action, reason)
	}
	if companyID == nil {
		return nil
	}
	group := models.StayGroup{PropertyID: prop.ID, BookerID: stay.GuestID, Reference: stay.Reference, BillingMode: models.BillingMasterPays}
	if err := model.Create(ctx, &group); err != nil {
		return err
	}
	stay.StayGroupID = &group.ID
	if err := model.Save(ctx, stay); err != nil {
		return err
	}
	return saveReservationCompany(ctx, prop, actor, &group, companyID, action, reason)
}

func saveReservationCompany(ctx context.Context, prop *models.Property, actor *models.User, group *models.StayGroup, companyID *int64, action creditAction, reason *string) error {
	company, err := bookingCompany(ctx, prop.ID, companyID)
	if err != nil {
		return err
	}
	if distinctCompany(group.CompanyID, companyID) {
		master, err := findGroupMaster(ctx, prop.ID, group.ID)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if master.ID != 0 {
			hasInvoice, err := FolioHasArInvoice(ctx, prop.ID, master.ID)
			if err != nil {
				return err
			}
			if hasInvoice {
				return ErrMasterHasArInvoice
			}
		}
		if err := guardMasterMoney(ctx, prop, group.ID); err != nil {
			return err
		}
		if companyID != nil {
			if err := checkGroupBookingCredit(ctx, prop, actor, *group, company, action, reason); err != nil {
				return err
			}
		}
	}
	group.CompanyID = companyID
	if err := model.Save(ctx, group); err != nil {
		return err
	}
	if err := setReservationPaymentSchedule(ctx, prop, group); err != nil {
		return err
	}
	if err := syncGroupRouting(ctx, prop, *group); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "update folios set payer_company_id = ?, updated_at = now() where property_id = ? and master_stay_group_id = ? and status <> 'voided' and payer_company_id is distinct from ?", companyID, prop.ID, group.ID, companyID); err != nil {
		return err
	}
	return core.LogActivity(ctx, &prop.ID, actor, "reservation.company_updated", "stay_group", group.ID, map[string]any{"company_id": companyID})
}

func distinctCompany(previous, next *int64) bool {
	if previous == nil || next == nil {
		return previous != next
	}
	return *previous != *next
}
