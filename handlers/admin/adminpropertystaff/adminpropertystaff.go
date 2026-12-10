package adminpropertystaff

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/admin/adminproperties"
	"app/models"
)

type staffRow struct {
	Name          string     `json:"name"`
	Email         string     `json:"email"`
	Role          string     `json:"role"`
	Verified      bool       `json:"verified"`
	Deactivated   bool       `json:"deactivated"`
	JoinedAt      time.Time  `json:"joined_at"`
	DeactivatedAt *time.Time `json:"deactivated_at"`
}

// Index lists everyone with access to one property, active people first.
func Index(r *web.Request) *web.Response {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	p, err := model.Query[models.Property]().WhereEq("code", code).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	shell, err := adminproperties.BuildShell(r, &p)
	if err != nil {
		return web.Fail(err)
	}
	staff, err := db.Select[staffRow](r, `
		select u.name, u.email, ro.name as role, u.email_verified_at is not null as verified,
			m.deactivated_at is not null as deactivated, m.created_at as joined_at, m.deactivated_at
		from property_memberships m
		join users u on u.id = m.user_id
		join roles ro on ro.id = m.role_id and ro.property_id = m.property_id
		where m.property_id = ?
		order by m.deactivated_at is not null, lower(u.name), u.id`, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/PropertyStaff", inertia.Props{"shell": shell, "staff": staff})
}
