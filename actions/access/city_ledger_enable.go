package access

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func EnableCityLedger(ctx context.Context, prop *models.Property, actor *models.User) (bool, error) {
	pm, err := model.Query[models.PaymentMethodConfig]().
		WhereEq("property_id", prop.ID).
		WhereEq("type", string(models.MethodDirectBill)).
		With("transaction_code").
		First(ctx)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if pm.Active || pm.TransactionCode == nil {
		return false, nil
	}
	_, err = UpdatePaymentMethod(ctx, prop, actor, pm.ID, PaymentMethodInput{
		Name:                  pm.Name,
		Code:                  pm.TransactionCode.Code,
		Type:                  pm.Type,
		SurchargeType:         pm.SurchargeType,
		SurchargeValue:        pm.SurchargeValue,
		SurchargeChargeItemID: pm.SurchargeChargeItemID,
		RequiresReference:     pm.RequiresReference,
		Active:                true,
	})
	if err != nil {
		return false, err
	}
	return true, nil
}
