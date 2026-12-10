package adminchatapi

import (
	"app/handlers/admin/adminproperties"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/actions/core"
	"app/models"
)

type connectionRow struct {
	ID        int64        `json:"id"`
	Name      string       `json:"name"`
	Status    models.Badge `json:"status"`
	RevokedAt *time.Time   `json:"revokedAt"`
	RevokeURL string       `json:"revokeUrl"`
}

func Index(r *web.Request) *web.Response {
	prop, allowed, err := FindAllowedProperty(r)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusNotFound)
	}

	setting, err := core.EnsurePropertySettings(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	list, err := aiassistant.ListConnections(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}

	base := "/admin/properties/" + prop.Code + "/chat-api"

	if encrypted, ok := r.Session().Pull[string](TokenFlashKey(&prop)); ok {
		token, err := crypt.DecryptString(r, encrypted)
		if err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "aiConnectionToken", token)
	}
	shell, err := adminproperties.BuildShell(r, &prop)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/PropertyChatApi", inertia.Props{
		"shell":       shell,
		"name":        prop.Name,
		"keyStatus":   models.AIKeyBadge(aiassistant.HasKey(&setting), setting.AIKeyStatus),
		"connections": connectionRows(base, list),
		"storeUrl":    base + "/connections",
		"featuresUrl": "/admin/properties/" + prop.Code + "/features",
		"messageUrl":  urls.To(r, "/api/ai/v1/messages"),
	}).WithHeader("Cache-Control", "no-store")
}

func connectionRows(base string, connections []aiassistant.ConnectionSummary) []connectionRow {
	rows := make([]connectionRow, 0, len(connections))
	for _, conn := range connections {
		rows = append(rows, connectionRow{
			ID:        conn.ID,
			Name:      conn.Name,
			Status:    conn.StatusBadge(),
			RevokedAt: conn.RevokedAt,
			RevokeURL: base + "/connections/" + strconv.FormatInt(conn.ID, 10),
		})
	}
	return rows
}

func TokenFlashKey(prop *models.Property) string {
	return "ai-connection.secret." + prop.Code
}

func FindAllowedProperty(r *web.Request) (models.Property, bool, error) {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	prop, err := model.Query[models.Property]().WhereEq("code", code).First(r)
	if db.IsNotFound(err) {
		return models.Property{}, false, nil
	}
	if err != nil {
		return models.Property{}, false, err
	}
	allowed, err := aiassistant.IsAllowed(r, &prop, models.AIScopeAPI)
	return prop, allowed, err
}
