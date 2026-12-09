package aiassistant

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/core"
	"app/features"
	"app/models"
)

func IsReleased(ctx context.Context, scope models.AIScope) (bool, error) {
	platform, err := core.GetPlatformSettings(ctx)
	if err != nil {
		return false, err
	}
	return isReleasedWith(platform, scope), nil
}

func isReleasedWith(platform models.PlatformSetting, scope models.AIScope) bool {
	target := scope
	if parent := scope.RequiredScope(); parent != nil {
		target = *parent
	}
	switch target {
	case models.AIScopeBookingEngine:
		return platform.AIBookingWebsiteEnabled
	case models.AIScopeStaff:
		return platform.AIStaffHelperEnabled
	default:
		return true
	}
}

func ReleasedScopes(ctx context.Context) ([]models.AIScope, error) {
	platform, err := core.GetPlatformSettings(ctx)
	if err != nil {
		return nil, err
	}
	var out []models.AIScope
	for _, scope := range models.AllAIScopes() {
		if isReleasedWith(platform, scope) {
			out = append(out, scope)
		}
	}
	return out, nil
}

func HasRequiredFeature(ctx context.Context, prop *models.Property, scope models.AIScope) (bool, error) {
	if scope == models.AIScopeBookingEngine {
		return feature.For(prop).Active(ctx, features.BookingEngine)
	}
	return true, nil
}

func ScopeRows(ctx context.Context, propertyID int64) (map[models.AIScope]models.PropertyAIScope, error) {
	rows, err := model.Query[models.PropertyAIScope]().WhereEq("property_id", propertyID).Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[models.AIScope]models.PropertyAIScope, len(rows))
	for _, row := range rows {
		out[row.Scope] = row
	}
	return out, nil
}

func IsAllowed(ctx context.Context, prop *models.Property, scope models.AIScope) (bool, error) {
	active, err := feature.For(prop).Active(ctx, features.AiAssistant)
	if err != nil || !active {
		return false, err
	}
	released, err := IsReleased(ctx, scope)
	if err != nil || !released {
		return false, err
	}
	hasReq, err := HasRequiredFeature(ctx, prop, scope)
	if err != nil || !hasReq {
		return false, err
	}
	rows, err := ScopeRows(ctx, prop.ID)
	if err != nil {
		return false, err
	}
	return rows[scope].Allowed, nil
}

func IsOn(ctx context.Context, prop *models.Property, scope models.AIScope) (bool, error) {
	active, err := feature.For(prop).Active(ctx, features.AiAssistant)
	if err != nil || !active {
		return false, err
	}
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil || !HasKey(&setting) {
		return false, err
	}
	platform, err := core.GetPlatformSettings(ctx)
	if err != nil {
		return false, err
	}
	rows, err := ScopeRows(ctx, prop.ID)
	if err != nil {
		return false, err
	}
	return isOnWith(ctx, prop, platform, rows, scope)
}

func isOnWith(
	ctx context.Context,
	prop *models.Property,
	platform models.PlatformSetting,
	rows map[models.AIScope]models.PropertyAIScope,
	scope models.AIScope,
) (bool, error) {
	row, ok := rows[scope]
	if !ok || !row.Allowed || (!row.Enabled && !scope.IsAdminOnly()) || !isReleasedWith(platform, scope) {
		return false, nil
	}
	hasReq, err := HasRequiredFeature(ctx, prop, scope)
	if err != nil || !hasReq {
		return false, err
	}
	if parent := scope.RequiredScope(); parent != nil {
		return isOnWith(ctx, prop, platform, rows, *parent)
	}
	return true, nil
}

func ForProperty(ctx context.Context, prop *models.Property) ([]models.AIScope, error) {
	released, err := ReleasedScopes(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := ScopeRows(ctx, prop.ID)
	if err != nil {
		return nil, err
	}
	var out []models.AIScope
	for _, scope := range released {
		if scope.IsAdminOnly() || !rows[scope].Allowed {
			continue
		}
		hasReq, err := HasRequiredFeature(ctx, prop, scope)
		if err != nil {
			return nil, err
		}
		if hasReq {
			out = append(out, scope)
		}
	}
	return out, nil
}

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
		row, err := model.Query[models.PropertyAIScope]().WhereEq("property_id", prop.ID).WhereEq("scope", scope).First(ctx)
		if db.IsNotFound(err) {
			if !allowed {
				return nil
			}
			row = models.PropertyAIScope{PropertyID: prop.ID, Scope: scope, Allowed: true}
			if err := model.Create(ctx, &row); err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else {
			if row.Allowed == allowed {
				return nil
			}
			row.Allowed = allowed
			if err := model.Save(ctx, &row); err != nil {
				return err
			}
		}

		changed = true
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

func SetScopesEnabled(ctx context.Context, actor *models.User, prop *models.Property, enabled map[models.AIScope]bool) (bool, error) {
	allowedScopes, err := ForProperty(ctx, prop)
	if err != nil {
		return false, err
	}
	for scope := range enabled {
		if !slices.Contains(allowedScopes, scope) {
			return false, nil
		}
	}

	var changed []string
	err = db.Transaction(ctx, func(ctx context.Context) error {
		rows, err := ScopeRows(ctx, prop.ID)
		if err != nil {
			return err
		}
		for _, scope := range allowedScopes {
			on, provided := enabled[scope]
			if !provided {
				continue
			}
			row, ok := rows[scope]
			if !ok || row.Enabled == on {
				continue
			}
			row.Enabled = on
			if err := model.Save(ctx, &row); err != nil {
				return err
			}
			changed = append(changed, string(scope))
		}
		if len(changed) == 0 {
			return nil
		}
		return core.LogActivity(ctx, &prop.ID, actor, "ai-assistant.scopes-updated", "property", prop.ID, map[string]any{
			"property_id": prop.ID,
			"changed":     changed,
		})
	})
	return true, err
}
