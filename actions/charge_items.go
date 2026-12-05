package actions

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
	ErrDuplicateCode     = errors.New("a transaction code with that code already exists for this property")
	ErrAutoAddNeedsPrice = errors.New("auto-add charge items require a positive default amount")
)

type ChargeItemInput struct {
	Name          string
	Code          string
	Category      models.TransactionCategory
	Description   *string
	DefaultAmount *numeric.Decimal
	ChargingUnit  models.ChargingUnit
	AllowOverride bool
	AutoAdd       bool
	Active        bool
}

func CreateChargeItem(ctx context.Context, prop *models.Property, actor *models.User, input ChargeItemInput) (models.ChargeItem, error) {
	if input.AutoAdd && input.DefaultAmount == nil {
		return models.ChargeItem{}, ErrAutoAddNeedsPrice
	}
	allowOverride := input.AllowOverride || input.DefaultAmount == nil

	return db.TransactionValue(ctx, func(ctx context.Context) (models.ChargeItem, error) {
		code := strings.ToUpper(strings.TrimSpace(input.Code))
		tc := models.TransactionCode{
			PropertyID: prop.ID,
			Code:       code,
			Name:       strings.TrimSpace(input.Name),
			Kind:       models.TransactionCharge,
			Category:   input.Category,
			IsSystem:   false,
			Active:     true,
		}
		if err := model.Create(ctx, &tc); err != nil {
			if db.IsUniqueViolation(err) {
				return models.ChargeItem{}, ErrDuplicateCode
			}
			return models.ChargeItem{}, err
		}

		item := models.ChargeItem{
			PropertyID:        prop.ID,
			TransactionCodeID: tc.ID,
			Name:              strings.TrimSpace(input.Name),
			Description:       core.TrimOptional(input.Description),
			DefaultAmount:     input.DefaultAmount,
			ChargingUnit:      input.ChargingUnit,
			AllowOverride:     allowOverride,
			AutoAdd:           input.AutoAdd,
			Active:            true,
		}
		if err := model.Create(ctx, &item); err != nil {
			return models.ChargeItem{}, err
		}

		err := core.LogActivity(ctx, new(prop.ID), actor, "charge_item.created", "charge_item", item.ID, map[string]any{"code": tc.Code, "name": item.Name})
		return item, err
	})
}

func UpdateChargeItem(ctx context.Context, prop *models.Property, actor *models.User, itemID int64, input ChargeItemInput) (models.ChargeItem, error) {
	if input.AutoAdd && input.DefaultAmount == nil {
		return models.ChargeItem{}, ErrAutoAddNeedsPrice
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.ChargeItem, error) {
		item, err := db.SelectOne[models.ChargeItem](ctx, "select * from charge_items where id = ? and property_id = ? for update", itemID, prop.ID)
		if err != nil {
			return models.ChargeItem{}, err
		}
		tc, err := db.SelectOne[models.TransactionCode](ctx, "select * from transaction_codes where id = ? for update", item.TransactionCodeID)
		if err != nil {
			return models.ChargeItem{}, err
		}

		newCode := strings.ToUpper(strings.TrimSpace(input.Code))
		newName := strings.TrimSpace(input.Name)
		if err := updateCodeWithVersion(ctx, actor, &tc, newCode, newName, input.Active); err != nil {
			return models.ChargeItem{}, err
		}

		item.Name = newName
		item.Description = core.TrimOptional(input.Description)
		item.DefaultAmount = input.DefaultAmount
		item.ChargingUnit = input.ChargingUnit
		item.AllowOverride = input.AllowOverride || input.DefaultAmount == nil
		item.AutoAdd = input.AutoAdd
		item.Active = input.Active
		if err := model.Save(ctx, &item); err != nil {
			return models.ChargeItem{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "charge_item.updated", "charge_item", item.ID, map[string]any{"code": tc.Code, "active": item.Active})
		return item, err
	})
}

func updateCodeWithVersion(ctx context.Context, actor *models.User, tc *models.TransactionCode, newCode, newName string, active bool) error {
	if newCode != tc.Code || newName != tc.Name {
		var changedBy *int64
		if actor != nil {
			changedBy = new(actor.ID)
		}
		version := models.TransactionCodeVersion{
			TransactionCodeID: tc.ID,
			Code:              tc.Code,
			Name:              tc.Name,
			ChangedBy:         changedBy,
		}
		if err := model.Create(ctx, &version); err != nil {
			return err
		}
		tc.Code = newCode
		tc.Name = newName
	}

	tc.Active = active
	if err := model.Save(ctx, tc); err != nil {
		if db.IsUniqueViolation(err) {
			return ErrDuplicateCode
		}
		return err
	}

	return nil
}
