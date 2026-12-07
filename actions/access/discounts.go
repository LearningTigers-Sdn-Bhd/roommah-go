package access

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrDiscountName     = errors.New("a discount with that name already exists")
	ErrDiscountCode     = errors.New("use up to 20 letters, digits or underscores for the code")
	ErrDiscountValue    = errors.New("enter a valid discount value with up to two decimal places")
	ErrDiscountTargets  = errors.New("select one or more distinct charge codes from this property")
	ErrDiscountOrder    = errors.New("the discounts changed, reload the page and try again")
	discountCodePattern = regexp.MustCompile(`^[A-Z0-9_]{1,20}$`)
)

type DiscountInput struct {
	Name          string               `json:"name"`
	Code          string               `json:"code"`
	Type          models.DiscountType  `json:"type"`
	Value         *numeric.Decimal     `json:"value"`
	AllowOverride bool                 `json:"allow_override"`
	Scope         models.DiscountScope `json:"scope"`
	Active        bool                 `json:"active"`
	TargetIDs     []int64              `json:"transaction_code_ids"`
}

func SaveDiscount(ctx context.Context, propertyID int64, actor *models.User, discountID int64, input DiscountInput) error {
	if err := input.normalize(); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockCatalogueProperty(ctx, propertyID); err != nil {
			return err
		}
		if err := validateDiscountTargets(ctx, propertyID, input.TargetIDs); err != nil {
			return err
		}
		if discountID == 0 {
			return createDiscount(ctx, propertyID, actor, input)
		}
		return updateDiscount(ctx, propertyID, actor, discountID, input)
	})
}

func (input *DiscountInput) normalize() error {
	input.Name = strings.TrimSpace(input.Name)
	input.Code = strings.ToUpper(strings.Join(strings.Fields(input.Code), "_"))
	if !discountCodePattern.MatchString(input.Code) {
		return ErrDiscountCode
	}
	if input.Scope != models.DiscountSelected {
		input.TargetIDs = nil
	} else if len(input.TargetIDs) == 0 {
		return ErrDiscountTargets
	}
	if input.Type == models.DiscountOpen {
		input.Value = nil
		input.AllowOverride = true
		return nil
	}
	value := input.Value
	if value == nil || value.Sign() <= 0 || !value.Equal(value.Round(2)) || value.Cmp(numeric.MustParse("9999999999.99")) > 0 {
		return ErrDiscountValue
	}
	if input.Type == models.DiscountPercent {
		input.AllowOverride = false
		if value.Cmp(numeric.MustParse("1")) < 0 || value.Cmp(numeric.MustParse("100")) > 0 {
			return ErrDiscountValue
		}
	}
	return nil
}

func createDiscount(ctx context.Context, propertyID int64, actor *models.User, input DiscountInput) error {
	if err := checkDiscountName(ctx, propertyID, 0, input.Name); err != nil {
		return err
	}
	code := models.TransactionCode{PropertyID: propertyID, Code: input.Code, Name: input.Name,
		Kind: models.TransactionAdjustment, Category: models.CatDiscount}
	if err := model.Create(ctx, &code); err != nil {
		if db.IsUniqueViolation(err) {
			return ErrDuplicateCode
		}
		return err
	}
	if _, err := model.Query[models.TransactionCode]().WhereEq("property_id", propertyID).WhereEq("id", code.ID).
		Update(ctx, db.Values{"active": input.Active}); err != nil {
		return err
	}
	position, err := nextDiscountPosition(ctx, propertyID)
	if err != nil {
		return err
	}
	discount := models.Discount{PropertyID: propertyID, TransactionCodeID: code.ID, Type: input.Type,
		Value: input.Value, AllowOverride: input.AllowOverride, Scope: input.Scope, Active: input.Active, Position: position}
	if err := model.Create(ctx, &discount); err != nil {
		return err
	}
	if err := insertDiscountTargets(ctx, discount.ID, input.TargetIDs); err != nil {
		return err
	}
	return core.LogActivity(ctx, &propertyID, actor, "discount.created", "discount", discount.ID, map[string]any{"code": code.Code})
}

func updateDiscount(ctx context.Context, propertyID int64, actor *models.User, discountID int64, input DiscountInput) error {
	discount, err := model.Query[models.Discount]().WhereEq("property_id", propertyID).WhereEq("id", discountID).First(ctx)
	if err != nil {
		return err
	}
	code, err := lockTransactionCode(ctx, propertyID, discount.TransactionCodeID)
	if err != nil {
		return err
	}
	if err := checkDiscountName(ctx, propertyID, code.ID, input.Name); err != nil {
		return err
	}
	currentTargets, err := discountTargetIDs(ctx, propertyID, discount.ID)
	if err != nil {
		return err
	}
	targets := slices.Clone(input.TargetIDs)
	slices.Sort(targets)
	targetsChanged := !slices.Equal(currentTargets, targets)
	if !targetsChanged && !discountChanged(discount, code, input) {
		return nil
	}
	if err := updateCodeWithVersion(ctx, actor, &code, input.Code, input.Name, input.Active); err != nil {
		return err
	}
	if input.Active && !discount.Active {
		discount.Position, err = nextDiscountPosition(ctx, propertyID)
		if err != nil {
			return err
		}
	}
	discount.Type, discount.Value, discount.Scope = input.Type, input.Value, input.Scope
	discount.AllowOverride, discount.Active = input.AllowOverride, input.Active
	if err := model.Save(ctx, &discount); err != nil {
		return err
	}
	if targetsChanged {
		if err := replaceDiscountTargets(ctx, propertyID, discount.ID, targets); err != nil {
			return err
		}
	}
	return core.LogActivity(ctx, &propertyID, actor, "discount.updated", "discount", discount.ID, map[string]any{"code": code.Code, "active": discount.Active})
}

func discountChanged(discount models.Discount, code models.TransactionCode, input DiscountInput) bool {
	if code.Name != input.Name || code.Code != input.Code || discount.Type != input.Type || discount.Scope != input.Scope ||
		discount.Active != input.Active || discount.AllowOverride != input.AllowOverride {
		return true
	}
	if discount.Value == nil || input.Value == nil {
		return discount.Value != input.Value
	}
	return !discount.Value.Equal(*input.Value)
}

func checkDiscountName(ctx context.Context, propertyID, codeID int64, name string) error {
	taken, err := model.Query[models.TransactionCode]().WhereEq("property_id", propertyID).
		WhereEq("kind", models.TransactionAdjustment).WhereEq("category", models.CatDiscount).
		WhereRaw("id <> ? and lower(name) = lower(?)", codeID, name).Exists(ctx)
	if err == nil && taken {
		return ErrDiscountName
	}
	return err
}
