package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

type TaxInput struct {
	Name              string
	Code              string
	RateType          models.TaxRateType
	Rate              numeric.Decimal
	IsInclusive       bool
	ForeignGuestsOnly bool
	CollectAtCheckIn  bool
	CanBeWaived       bool
	Enabled           bool
}

func CreateTax(ctx context.Context, prop *models.Property, actor *models.User, input TaxInput) (models.Tax, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Tax, error) {
		shortCode := strings.ToUpper(strings.TrimSpace(input.Code))
		tc := models.TransactionCode{
			PropertyID: prop.ID,
			Code:       "TAX_" + shortCode,
			Name:       strings.TrimSpace(input.Name),
			Kind:       models.TransactionTax,
			Category:   models.CatTax,
			IsSystem:   false,
			Active:     true,
		}
		if err := model.Create(ctx, &tc); err != nil {
			if db.IsUniqueViolation(err) {
				return models.Tax{}, ErrDuplicateCode
			}
			return models.Tax{}, err
		}

		tax := models.Tax{
			PropertyID:        prop.ID,
			TransactionCodeID: new(tc.ID),
			Name:              strings.TrimSpace(input.Name),
			Code:              shortCode,
			RateType:          input.RateType,
			Rate:              input.Rate.Round(2),
			IsInclusive:       input.IsInclusive,
			ForeignGuestsOnly: input.ForeignGuestsOnly,
			CollectAtCheckIn:  input.CollectAtCheckIn,
			CanBeWaived:       input.CanBeWaived,
			Enabled:           input.Enabled,
		}
		if err := model.Create(ctx, &tax); err != nil {
			if db.IsUniqueViolation(err) {
				return models.Tax{}, ErrDuplicateCode
			}
			return models.Tax{}, err
		}
		if !input.Enabled {
			if _, err := db.Exec(ctx, "update taxes set enabled = false where id = ?", tax.ID); err != nil {
				return models.Tax{}, err
			}
			tax.Enabled = false
		}

		err := core.LogActivity(ctx, new(prop.ID), actor, "tax.created", "tax", tax.ID, map[string]any{"code": tax.Code, "name": tax.Name})
		return tax, err
	})
}

func SetTaxEnabled(ctx context.Context, prop *models.Property, actor *models.User, taxID int64, enabled bool) (models.Tax, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Tax, error) {
		tax, err := db.SelectOne[models.Tax](ctx, "select * from taxes where id = ? and property_id = ? for update", taxID, prop.ID)
		if err != nil {
			return models.Tax{}, err
		}

		tax.Enabled = enabled
		if err := model.Save(ctx, &tax); err != nil {
			return models.Tax{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "tax.updated", "tax", tax.ID, map[string]any{"enabled": enabled})
		return tax, err
	})
}
