package platform

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrPartnerCannotCreate = errors.New("property creation is disabled for this partner")
	ErrPartnerToPartner    = errors.New("Move the property back to direct before assigning it to another partner.")
)

func MovePropertyToPartner(ctx context.Context, actor *models.User, propertyID int64, partnerID *int64) (models.Property, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Property, error) {
		property, err := db.SelectOne[models.Property](ctx, "select * from properties where id=? for update", propertyID)
		if err != nil {
			return models.Property{}, err
		}
		if samePartner(property.PartnerID, partnerID) {
			return property, nil
		}
		if property.PartnerID != nil && partnerID != nil {
			return models.Property{}, ErrPartnerToPartner
		}
		prefix := "RM"
		if partnerID != nil {
			partner, err := model.Query[models.Partner]().WhereEq("id", *partnerID).WhereEq("status", models.PartnerActive).First(ctx)
			if err != nil {
				return models.Property{}, err
			}
			prefix = partner.CodePrefix
		}
		oldCode, oldPartner := property.Code, property.PartnerID
		code, err := core.IssuePropertyCode(ctx, prefix)
		if err != nil {
			return models.Property{}, err
		}
		property.PartnerID, property.Code = partnerID, code
		if err := model.Save(ctx, &property); err != nil {
			return models.Property{}, err
		}
		err = core.LogActivity(ctx, &property.ID, actor, "property.partner-moved", "property", property.ID, map[string]any{
			"from_partner_id": oldPartner, "to_partner_id": partnerID, "from_code": oldCode, "to_code": code,
		})
		return property, err
	})
}

func samePartner(a, b *int64) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

func UpdatePartner(ctx context.Context, actor *models.User, id int64, allow bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		partner, err := db.SelectOne[models.Partner](ctx, "select * from partners where id=? for update", id)
		if err != nil || partner.CanCreateProperties == allow {
			return err
		}
		partner.CanCreateProperties = allow
		if err := model.Save(ctx, &partner); err != nil {
			return err
		}
		return core.LogActivity(ctx, nil, actor, "partner.property-creation-updated", "partner", id, map[string]any{"allowed": allow})
	})
}

func PropertiesForPartner(ctx context.Context, partnerID int64, page int) ([]models.Property, bool, error) {
	rows, err := model.Query[models.Property]().WhereEq("partner_id", partnerID).
		OrderByDesc("id").Limit(26).Offset((page - 1) * 25).Get(ctx)
	return rows[:min(25, len(rows))], len(rows) > 25, err
}
