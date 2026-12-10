package adminfeatures

import (
	"app/handlers/admin/adminproperties"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/actions/core"
	"app/features"
	"app/models"
)

type UpdateFeature struct {
	Active bool `json:"active"`
}

type featureRow struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Active      bool   `json:"active"`
}

type aiScopeRow struct {
	Scope       string `json:"scope"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Kind        string `json:"kind"`
	Allowed     bool   `json:"allowed"`
	Enabled     bool   `json:"enabled"`
	AdminOnly   bool   `json:"adminOnly"`
	UpdateURL   string `json:"updateUrl"`
}

type aiAssistantProp struct {
	KeyStatus          models.Badge `json:"keyStatus"`
	Scopes             []aiScopeRow `json:"scopes"`
	ChatAPIOn          bool         `json:"chatApiOn"`
	ChatAPIConnections int64        `json:"chatApiConnections"`
	ChatAPIURL         string       `json:"chatApiUrl"`
}

func Edit(r *web.Request) *web.Response {
	prop, err := findProperty(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]featureRow, 0, len(features.All))
	var aiActive, channelsActive bool
	activeByName := make(map[string]bool, len(features.All))
	for _, item := range features.Catalog() {
		active, err := feature.For(&prop).Active(r, item.Flag)
		if err != nil {
			return web.Fail(err)
		}
		activeByName[item.Name] = active
		if item.Name == "channel-manager" {
			channelsActive = active
		}
		if item.Name == "ai-assistant" {
			aiActive = active
		}
		rows = append(rows, featureRow{Name: item.Name, Label: item.Label, Description: item.Description, Active: active})
	}

	var aiProp *aiAssistantProp
	if aiActive {
		built, err := buildAIAssistantProp(r, &prop)
		if err != nil {
			return web.Fail(err)
		}
		aiProp = &built
	}

	shell, err := adminproperties.BuildShell(r, &prop)
	if err != nil {
		return web.Fail(err)
	}
	providers, bookingMode, err := childSettings(r, &prop, activeByName)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/PropertyFeatures", inertia.Props{
		"doorLocks": providers, "bookingMode": bookingMode,
		"shell": shell, "code": prop.Code, "name": prop.Name, "features": rows, "aiAssistant": aiProp, "channelsActive": channelsActive,
	})
}

func buildAIAssistantProp(r *web.Request, prop *models.Property) (aiAssistantProp, error) {
	setting, err := core.EnsurePropertySettings(r, prop.ID)
	if err != nil {
		return aiAssistantProp{}, err
	}
	released, err := aiassistant.ReleasedScopes(r)
	if err != nil {
		return aiAssistantProp{}, err
	}
	scopeRows, err := aiassistant.ScopeRows(r, prop.ID)
	if err != nil {
		return aiAssistantProp{}, err
	}
	chatAPIOn, err := aiassistant.IsAllowed(r, prop, models.AIScopeAPI)
	if err != nil {
		return aiAssistantProp{}, err
	}
	var activeConns int64
	if chatAPIOn {
		activeConns, err = aiassistant.CountActiveConnections(r, prop.ID)
		if err != nil {
			return aiAssistantProp{}, err
		}
	}

	return aiAssistantProp{
		KeyStatus:          models.AIKeyBadge(aiassistant.HasKey(&setting), setting.AIKeyStatus),
		Scopes:             buildAIScopeRows(prop.Code, released, scopeRows),
		ChatAPIOn:          chatAPIOn,
		ChatAPIConnections: activeConns,
		ChatAPIURL:         "/admin/properties/" + prop.Code + "/chat-api",
	}, nil
}

func buildAIScopeRows(code string, released []models.AIScope, scopeRows map[models.AIScope]models.PropertyAIScope) []aiScopeRow {
	items := make([]aiScopeRow, 0, len(released))
	for _, scope := range released {
		row := scopeRows[scope]
		items = append(items, aiScopeRow{
			Scope:       string(scope),
			Label:       scope.Label(),
			Description: scope.Description(),
			Kind:        string(scope.Kind()),
			Allowed:     row.Allowed,
			Enabled:     row.Enabled,
			AdminOnly:   scope.IsAdminOnly(),
			UpdateURL:   "/admin/properties/" + code + "/ai-scopes/" + string(scope),
		})
	}
	return items
}

func Update(r *web.Request) *web.Response {
	prop, err := findProperty(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Bind[UpdateFeature]()
	if err != nil {
		return web.Fail(err)
	}

	changed, err := core.SetPropertyFeature(r, models.CurrentUser(r), &prop, r.PathValue("feature"), form.Active)
	if errors.Is(err, core.ErrFeatureNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	if changed {
		inertia.Flash(r, "toast", "Feature flag updated.")
	}
	return web.Back()
}

func findProperty(r *web.Request) (models.Property, error) {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	return model.Query[models.Property]().WhereEq("code", code).First(r)
}
