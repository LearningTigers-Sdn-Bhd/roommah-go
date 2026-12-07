package staff

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

type memberRow struct {
	UserID   int64  `json:"userId"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	RoleName string `json:"roleName"`
	Active   bool   `json:"active"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	if err := access.SeedDefaultRoles(r, prop); err != nil {
		return web.Fail(err)
	}

	memberships, err := model.Query[models.PropertyMembership]().
		WhereEq("property_id", prop.ID).
		With("user", "role").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	invitations, err := model.Query[models.StaffInvitation]().
		WhereEq("property_id", prop.ID).
		WhereNull("accepted_at").
		WhereNull("revoked_at").
		With("role").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	roles, err := model.Query[models.Role]().
		WhereEq("property_id", prop.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Staff", inertia.Props{
		"members":     toMemberRows(memberships),
		"invitations": invitations,
		"roles":       roles,
		"inviteUrl":   fmt.Sprintf("/p/%s/settings/invitations", prop.Code),
		"bulkUrl":     fmt.Sprintf("/p/%s/settings/staff/bulk", prop.Code),
		"canManage":   guards.HasPermission(r, models.PermStaffManage),
	})
}

func toMemberRows(memberships []models.PropertyMembership) []memberRow {
	rows := make([]memberRow, 0, len(memberships))
	for _, m := range memberships {
		row := memberRow{UserID: m.UserID, Active: m.IsActive()}
		if m.User != nil {
			row.Name = m.User.Name
			row.Email = m.User.Email
		}
		if m.Role != nil {
			row.RoleName = m.Role.Name
		}
		rows = append(rows, row)
	}
	return rows
}
