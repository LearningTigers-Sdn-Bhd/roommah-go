package aiassistant

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/core"
	"app/features"
	"app/models"
)

func SetScopeAllowed(ctx context.Context, admin *models.User, prop *models.Property, scope models.AIScope, allowed bool) (bool, error) {
	active, err := feature.For(prop).Active(ctx, features.AiAssistant)
	if err != nil || !active {
		return false, err
	}
	released, err := IsReleased(ctx, scope)
	if err != nil || !released {
		return false, err
	}

	var changed bool
	err = db.Transaction(ctx, func(ctx context.Context) error {
		changed, err = writeScopeAllowed(ctx, prop.ID, scope, allowed)
		if err != nil || !changed {
			return err
		}

		event := "ai-assistant.scope-stopped"
		if allowed {
			event = "ai-assistant.scope-allowed"
		}
		return core.LogActivity(ctx, &prop.ID, admin, event, "property", prop.ID, map[string]any{
			"property_id": prop.ID,
			"scope":       string(scope),
		})
	})
	return changed, err
}

func writeScopeAllowed(ctx context.Context, propertyID int64, scope models.AIScope, allowed bool) (bool, error) {
	statement := `
		update property_ai_scopes set allowed = false, updated_at = ?
		where property_id = ? and scope = ? and allowed
	`
	if allowed {
		statement = `
			insert into property_ai_scopes (created_at, updated_at, property_id, scope, allowed) values (?, ?, ?, ?, true)
			on conflict (property_id, scope) do update set allowed = true, updated_at = excluded.updated_at
			where not property_ai_scopes.allowed
		`
	}
	now := date.Now(ctx)
	args := []any{now, propertyID, scope}
	if allowed {
		args = append([]any{now}, args...)
	}
	result, err := db.Exec(ctx, statement, args...)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	return affected != 0, err
}

func SetScopesEnabled(ctx context.Context, actor *models.User, prop *models.Property, enabled map[models.AIScope]bool) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		rows, err := model.Query[models.PropertyAIScope]().WhereEq("property_id", prop.ID).
			OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return false, err
		}
		byScope := make(map[models.AIScope]models.PropertyAIScope, len(rows))
		for _, row := range rows {
			byScope[row.Scope] = row
		}
		allowedScopes, err := allowedStaffScopes(ctx, prop, byScope)
		if err != nil {
			return false, err
		}
		for scope := range enabled {
			if !slices.Contains(allowedScopes, scope) {
				return false, nil
			}
		}

		var changed []string
		for _, row := range rows {
			on, provided := enabled[row.Scope]
			if !provided || row.Enabled == on {
				continue
			}
			if err := model.Update(ctx, &row, db.Values{"enabled": on}); err != nil {
				return false, err
			}
			changed = append(changed, string(row.Scope))
		}
		if len(changed) == 0 {
			return true, nil
		}
		err = core.LogActivity(ctx, &prop.ID, actor, "ai-assistant.scopes-updated", "property", prop.ID, map[string]any{
			"property_id": prop.ID,
			"changed":     changed,
		})
		return err == nil, err
	})
}
