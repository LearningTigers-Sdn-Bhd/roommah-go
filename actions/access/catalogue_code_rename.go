package access

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func RenameCatalogueCode(ctx context.Context, propertyID int64, actor *models.User, catalogue string, itemID int64, code string) error {
	code = strings.ToUpper(strings.TrimSpace(code))
	if !transactionCodePattern.MatchString(code) {
		return ErrTransactionCodeFormat
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		id, err := catalogueCodeID(ctx, propertyID, itemID, catalogue)
		if err != nil {
			return err
		}
		current, err := lockTransactionCode(ctx, propertyID, id)
		if err != nil || current.Code == code {
			return err
		}
		if err := updateCodeWithVersion(ctx, actor, &current, code, current.Name, current.Active); err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "transaction_code.renamed", "transaction_code", id, map[string]any{"code": code})
	})
}

func catalogueCodeID(ctx context.Context, propertyID, itemID int64, catalogue string) (int64, error) {
	switch catalogue {
	case "charge-items":
		return db.SelectOne[int64](ctx, `select transaction_code_id from charge_items where property_id = ? and id = ? for update`, propertyID, itemID)
	case "payment-methods":
		return db.SelectOne[int64](ctx, `select transaction_code_id from payment_methods where property_id = ? and id = ? for update`, propertyID, itemID)
	case "taxes":
		return ensureTaxPostingCode(ctx, propertyID, itemID)
	default:
		return 0, &db.NotFoundError{}
	}
}

func ensureTaxPostingCode(ctx context.Context, propertyID, taxID int64) (int64, error) {
	tax, err := model.Query[models.Tax]().WhereEq("property_id", propertyID).WhereEq("id", taxID).LockForUpdate().First(ctx)
	if err != nil {
		return 0, err
	}
	if tax.TransactionCodeID != nil {
		return *tax.TransactionCodeID, nil
	}
	code := models.TransactionCode{PropertyID: propertyID, Kind: models.TransactionTax, Category: models.CatTax,
		Code: "TAX_" + tax.Code, Name: tax.Name, CreatedAt: tax.CreatedAt, Active: true}
	if err := model.Create(ctx, &code); err != nil {
		if db.IsUniqueViolation(err) {
			return 0, ErrDuplicateCode
		}
		return 0, err
	}
	tax.TransactionCodeID = &code.ID
	if err := model.Save(ctx, &tax); err != nil {
		return 0, err
	}
	return code.ID, nil
}
