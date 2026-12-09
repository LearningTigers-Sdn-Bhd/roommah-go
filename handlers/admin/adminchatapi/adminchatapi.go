package adminchatapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/actions/core"
	"app/models"
)

type connectionRow struct {
	ID         int64        `json:"id"`
	Name       string       `json:"name"`
	Status     models.Badge `json:"status"`
	LastUsedAt *time.Time   `json:"lastUsedAt"`
	RevokedAt  *time.Time   `json:"revokedAt"`
	CreatedAt  time.Time    `json:"createdAt"`
	RevokeURL  string       `json:"revokeUrl"`
}

func Index(r *web.Request) *web.Response {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	prop, err := model.Query[models.Property]().WhereEq("code", code).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	allowed, err := aiassistant.IsAllowed(r, &prop, models.AIScopeAPI)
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
	rows := make([]connectionRow, 0, len(list))
	for _, conn := range list {
		rows = append(rows, connectionRow{
			ID:         conn.ID,
			Name:       conn.Name,
			Status:     conn.StatusBadge(),
			LastUsedAt: conn.LastUsedAt,
			RevokedAt:  conn.RevokedAt,
			CreatedAt:  conn.CreatedAt,
			RevokeURL:  base + "/connections/" + strconv.FormatInt(conn.ID, 10),
		})
	}

	hasKey := aiassistant.HasKey(&setting)
	return inertia.Render("Admin/PropertyChatApi", inertia.Props{
		"code":        prop.Code,
		"name":        prop.Name,
		"hasKey":      hasKey,
		"keyStatus":   models.AIKeyBadge(hasKey, setting.AIKeyStatus),
		"connections": rows,
		"storeUrl":    base + "/connections",
		"featuresUrl": "/admin/properties/" + prop.Code + "/features",
		"apiUrl":      strings.TrimRight(config.From(r).App.URL, "/") + "/api/ai/v1/messages",
	}).WithHeader("Cache-Control", "no-store")
}
