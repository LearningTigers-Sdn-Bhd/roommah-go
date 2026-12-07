package staffbatches

import (
	"context"
	"errors"
	"io"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

type bulkForm struct {
	Rows   []access.StaffBulkRow `json:"rows"`
	Format outputFormat          `json:"format"`
}

func Create(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	roles, err := access.GrantableStaffRoles(r, prop.ID, isOwner(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/StaffBulk", inertia.Props{
		"roles": roles, "maxRows": access.MaxStaffBulkRows, "staffUrl": "/p/" + prop.Code + "/settings/staff",
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[bulkForm]()
	if err != nil {
		return web.Fail(err)
	}
	format := form.Format
	if format == "" {
		format = csvFormat
	}
	if !format.valid() {
		return web.Invalid("format", "Choose CSV, XLSX, PDF or copyable text.")
	}
	prop := guards.CurrentProperty(r)
	data, err := db.TransactionValue(r, func(ctx context.Context) ([]byte, error) {
		staff, err := access.BulkCreateStaff(ctx, prop, models.CurrentUser(r), isOwner(r), form.Rows, string(format))
		if err != nil {
			return nil, err
		}
		return format.credentials(prop.Code, urls.To(r, "/login"), staff)
	})
	if invalid, ok := errors.AsType[*access.InvalidStaffRows](err); ok {
		return web.InvalidErrors(invalid.Fields)
	}
	if err != nil {
		return web.Fail(err)
	}
	if format == copyFormat {
		return web.Text(string(data)).WithHeader("Cache-Control", "private, no-store")
	}
	return web.StreamDownload("roommah-staff."+string(format), func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	}).WithHeader("Content-Type", format.contentType()).WithHeader("Cache-Control", "private, no-store")
}

func isOwner(r *web.Request) bool {
	role := guards.CurrentRole(r)
	return role != nil && role.IsOwner()
}
