package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

type RoutingRuleInput struct {
	StayID            *int64                      `json:"stay_id"`
	Category          *models.TransactionCategory `json:"category"`
	TransactionCodeID *int64                      `json:"transaction_code_id"`
	TargetFolioID     int64                       `json:"target_folio_id"`
}

func CreateRoutingRule(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, input RoutingRuleInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		group, err := LockStayGroup(ctx, prop.ID, groupID)
		if err != nil {
			return err
		}
		if err := validateRoutingRule(ctx, prop.ID, group.ID, input); err != nil {
			return err
		}
		rule := models.FolioRoutingRule{StayGroupID: group.ID, StayID: input.StayID, Category: input.Category,
			TransactionCodeID: input.TransactionCodeID, TargetFolioID: input.TargetFolioID, Source: models.RoutingManual}
		if err := model.Create(ctx, &rule); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrRoutingRuleExists
			}
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "routing_rule.created", "stay_group", group.ID, map[string]any{"id": rule.ID})
	})
}

func validateRoutingRule(ctx context.Context, propertyID, groupID int64, input RoutingRuleInput) error {
	if input.Category != nil && (input.TransactionCodeID != nil || !routableCategory(*input.Category)) {
		return ErrRoutingSelectors
	}
	if input.TransactionCodeID != nil {
		_, err := model.Query[models.TransactionCode]().WhereEq("property_id", propertyID).WhereEq("id", *input.TransactionCodeID).
			WhereEq("kind", models.TransactionCharge).WhereEq("active", true).First(ctx)
		if db.IsNotFound(err) {
			return ErrRoutingSelectors
		}
		if err != nil {
			return err
		}
	}
	if input.StayID != nil {
		_, err := model.Query[models.Stay]().WhereEq("id", *input.StayID).WhereEq("property_id", propertyID).WhereEq("stay_group_id", groupID).First(ctx)
		if db.IsNotFound(err) {
			return ErrRoutingOutsideGroup
		}
		if err != nil {
			return err
		}
	}
	folio, err := lockGroupFolio(ctx, propertyID, groupID, input.TargetFolioID)
	if db.IsNotFound(err) {
		return ErrRoutingOutsideGroup
	}
	if err != nil {
		return err
	}
	if folio.Status != models.FolioOpen {
		return ErrFolioNotOpen
	}
	return nil
}

func routableCategory(category models.TransactionCategory) bool {
	switch category {
	case models.CatUnit, models.CatFee, models.CatCleaning, models.CatLaundry, models.CatOther:
		return true
	default:
		return false
	}
}

func DeleteRoutingRule(ctx context.Context, prop *models.Property, actor *models.User, groupID, ruleID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		group, err := LockStayGroup(ctx, prop.ID, groupID)
		if err != nil {
			return err
		}
		rule, err := model.Query[models.FolioRoutingRule]().WhereEq("stay_group_id", group.ID).WhereEq("id", ruleID).First(ctx)
		if err != nil {
			return err
		}
		if rule.Source != models.RoutingManual {
			return ErrRoutingRuleManual
		}
		if _, err := db.Exec(ctx, "delete from folio_routing_rules where stay_group_id = ? and id = ?", group.ID, rule.ID); err != nil {
			return err
		}
		if err := syncGroupRouting(ctx, prop, group); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "routing_rule.removed", "stay_group", group.ID, map[string]any{"id": rule.ID})
	})
}
