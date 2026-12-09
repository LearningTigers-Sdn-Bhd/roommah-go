package aiassistant

import (
	"context"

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
	rows, err := ScopeRows(ctx, prop.ID)
	if err != nil {
		return nil, err
	}
	return allowedStaffScopes(ctx, prop, rows)
}

func allowedStaffScopes(ctx context.Context, prop *models.Property, rows map[models.AIScope]models.PropertyAIScope) ([]models.AIScope, error) {
	released, err := ReleasedScopes(ctx)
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

type ScopeChoice struct {
	Scope       models.AIScope `json:"scope"`
	Label       string         `json:"label"`
	Description string         `json:"description"`
	Note        string         `json:"note"`
	Enabled     bool           `json:"enabled"`
}

func ScopeChoices(ctx context.Context, prop *models.Property, kind models.AIScopeKind) ([]ScopeChoice, error) {
	rows, err := ScopeRows(ctx, prop.ID)
	if err != nil {
		return nil, err
	}
	allowed, err := allowedStaffScopes(ctx, prop, rows)
	if err != nil {
		return nil, err
	}
	choices := make([]ScopeChoice, 0, len(allowed))
	for _, scope := range allowed {
		if scope.Kind() == kind {
			choices = append(choices, ScopeChoice{
				Scope: scope, Label: scope.Label(), Description: scope.Description(),
				Note: scope.Note(), Enabled: rows[scope].Enabled,
			})
		}
	}
	return choices, nil
}
