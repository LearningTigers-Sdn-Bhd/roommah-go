package access

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrMethodTypeNotAddable = errors.New("only cash, card, bank transfer, and e-wallet methods can be added")
	ErrOldSystemMethodFixed = errors.New("The Old system payment method is reserved for balance imports.")
	ErrInvalidSurcharge     = errors.New("surcharge requires a positive value (<= 100 for percent) and an active charge item")
)

type PaymentMethodInput struct {
	Name                  string
	Code                  string
	Type                  models.PaymentMethodType
	SurchargeType         models.SurchargeType
	SurchargeValue        numeric.Decimal
	SurchargeChargeItemID *int64
	RequiresReference     bool
	Active                bool
}

func CreatePaymentMethod(ctx context.Context, prop *models.Property, actor *models.User, input PaymentMethodInput) (models.PaymentMethodConfig, error) {
	if !input.Type.AddableByStaff() {
		return models.PaymentMethodConfig{}, ErrMethodTypeNotAddable
	}
	if err := validateSurcharge(ctx, prop.ID, input); err != nil {
		return models.PaymentMethodConfig{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.PaymentMethodConfig, error) {
		tc := models.TransactionCode{
			PropertyID: prop.ID,
			Code:       strings.ToUpper(strings.TrimSpace(input.Code)),
			Name:       strings.TrimSpace(input.Name),
			Kind:       models.TransactionPayment,
			Category:   input.Type.Category(),
			IsSystem:   false,
			Active:     true,
		}
		if err := model.Create(ctx, &tc); err != nil {
			if db.IsUniqueViolation(err) {
				return models.PaymentMethodConfig{}, ErrDuplicateCode
			}
			return models.PaymentMethodConfig{}, err
		}

		pm := models.PaymentMethodConfig{
			PropertyID:            prop.ID,
			TransactionCodeID:     tc.ID,
			Name:                  strings.TrimSpace(input.Name),
			Type:                  input.Type,
			SurchargeType:         input.SurchargeType,
			SurchargeValue:        input.SurchargeValue.Round(2),
			SurchargeChargeItemID: input.SurchargeChargeItemID,
			RequiresReference:     input.RequiresReference,
			Active:                true,
		}
		if err := model.Create(ctx, &pm); err != nil {
			return models.PaymentMethodConfig{}, err
		}

		err := core.LogActivity(ctx, new(prop.ID), actor, "payment_method.created", "payment_method", pm.ID, map[string]any{"code": tc.Code, "name": pm.Name})
		return pm, err
	})
}

func UpdatePaymentMethod(ctx context.Context, prop *models.Property, actor *models.User, methodID int64, input PaymentMethodInput) (models.PaymentMethodConfig, error) {
	if err := validateSurcharge(ctx, prop.ID, input); err != nil {
		return models.PaymentMethodConfig{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.PaymentMethodConfig, error) {
		pm, err := db.SelectOne[models.PaymentMethodConfig](ctx, "select * from payment_methods where id = ? and property_id = ? for update", methodID, prop.ID)
		if err != nil {
			return models.PaymentMethodConfig{}, err
		}
		if pm.Type == models.MethodOldSystem {
			return models.PaymentMethodConfig{}, ErrOldSystemMethodFixed
		}
		tc, err := lockTransactionCode(ctx, prop.ID, pm.TransactionCodeID)
		if err != nil {
			return models.PaymentMethodConfig{}, err
		}

		if err := updateCodeWithVersion(ctx, actor, &tc, strings.ToUpper(strings.TrimSpace(input.Code)), strings.TrimSpace(input.Name), input.Active); err != nil {
			return models.PaymentMethodConfig{}, err
		}

		pm.Name = strings.TrimSpace(input.Name)
		pm.SurchargeType = input.SurchargeType
		pm.SurchargeValue = input.SurchargeValue.Round(2)
		pm.SurchargeChargeItemID = input.SurchargeChargeItemID
		pm.RequiresReference = input.RequiresReference
		pm.Active = input.Active
		if err := model.Save(ctx, &pm); err != nil {
			return models.PaymentMethodConfig{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "payment_method.updated", "payment_method", pm.ID, map[string]any{"code": tc.Code, "active": pm.Active})
		return pm, err
	})
}

func validateSurcharge(ctx context.Context, propertyID int64, input PaymentMethodInput) error {
	if input.SurchargeType == "" || input.SurchargeType == models.SurchargeNone {
		if input.SurchargeValue.Sign() != 0 || input.SurchargeChargeItemID != nil {
			return ErrInvalidSurcharge
		}
		return nil
	}

	if input.SurchargeValue.Sign() <= 0 || input.SurchargeChargeItemID == nil {
		return ErrInvalidSurcharge
	}
	if input.SurchargeType == models.SurchargePercent && input.SurchargeValue.Cmp(numeric.FromInt(100)) > 0 {
		return ErrInvalidSurcharge
	}

	ok, err := db.SelectOne[bool](ctx, "select exists(select 1 from charge_items where id = ? and property_id = ? and active = true)", *input.SurchargeChargeItemID, propertyID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrInvalidSurcharge
	}

	return nil
}
