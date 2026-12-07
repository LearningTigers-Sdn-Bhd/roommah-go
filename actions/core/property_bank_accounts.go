package core

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func AvailableBankAccounts(ctx context.Context, propertyID int64) ([]models.PropertyBankAccount, error) {
	return model.Query[models.PropertyBankAccount]().WhereEq("property_id", propertyID).WhereNull("deleted_at").
		WhereEq("active", true).OrderBy("position").OrderBy("id").Get(ctx)
}
