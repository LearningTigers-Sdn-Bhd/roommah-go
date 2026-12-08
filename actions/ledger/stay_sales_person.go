package ledger

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var ErrSalesPersonUnavailable = errors.New("choose an active staff member of this property")

type SalesPersonOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

const availableStaffQuery = `from property_memberships m join users u on u.id = m.user_id
	where m.property_id = ? and m.deactivated_at is null and u.deactivated_at is null
	and not u.is_admin and not u.is_unit_owner and not u.is_company_user`

func AvailableSalesPeople(ctx context.Context, propertyID int64) ([]SalesPersonOption, error) {
	return db.Select[SalesPersonOption](ctx, "select u.id, u.name "+availableStaffQuery+" order by lower(u.name), u.id", propertyID)
}

func validateSalesPerson(ctx context.Context, propertyID int64, id *int64) error {
	if id == nil {
		return nil
	}
	_, err := db.SelectOne[int64](ctx, "select u.id "+availableStaffQuery+" and u.id = ?", propertyID, *id)
	if db.IsNotFound(err) {
		return ErrSalesPersonUnavailable
	}
	return err
}

func SetStaySalesPerson(ctx context.Context, propertyID, stayID int64, actor *models.User, id *int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		stay, err := LockStay(ctx, propertyID, stayID)
		if err != nil || equalOptionalID(stay.SalesPersonID, id) {
			return err
		}
		if err := validateSalesPerson(ctx, propertyID, id); err != nil {
			return err
		}
		before := stay.SalesPersonID
		stay.SalesPersonID = id
		if err := model.Save(ctx, &stay); err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "reservation.sales_person_updated", "stay", stayID,
			map[string]any{"old_sales_person_id": before, "sales_person_id": id})
	})
}

func staySalesPerson(ctx context.Context, stay models.Stay) (*SalesPersonOption, error) {
	if stay.SalesPersonID == nil {
		return nil, nil
	}
	staff, err := db.SelectOne[SalesPersonOption](ctx, `select u.id, u.name from stays s join users u on u.id = s.sales_person_id
		where s.property_id = ? and s.id = ?`, stay.PropertyID, stay.ID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &staff, err
}
