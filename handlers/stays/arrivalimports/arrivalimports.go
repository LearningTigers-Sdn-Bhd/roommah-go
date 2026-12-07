package arrivalimports

import (
	"errors"
	"fmt"
	"io"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/integrations/arrivalfile"
	"app/models"
)

type importForm struct {
	File   *web.Upload `json:"file"`
	Reason string      `json:"reason"`
}

func Create(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	view, err := ledger.PlanArrivalImport(r, prop, nil)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Stays/ImportArrivals", inertia.Props{"url": "/p/" + prop.Code + "/stays/import", "dates": view})
}

func Preview(r *web.Request) *web.Response {
	form, err := r.Bind[importForm]()
	if err != nil {
		return web.Fail(err)
	}
	rows, err := readFile(form.File)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	plan, err := ledger.PlanArrivalImport(r, guards.CurrentProperty(r), rows)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(plan).WithHeader("Cache-Control", "private, no-store")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[importForm]()
	if err != nil {
		return web.Fail(err)
	}
	rows, err := readFile(form.File)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	prop := guards.CurrentProperty(r)
	result, err := ledger.ImportArrivals(r, prop, models.CurrentUser(r), form.File.Name, form.Reason,
		guards.HasPermission(r, models.PermRatesOverride), rows)
	var rowErr *ledger.ArrivalImportError
	switch {
	case errors.Is(err, ledger.ErrArrivalImportReason):
		return web.Invalid("reason", err.Error())
	case errors.Is(err, ledger.ErrArrivalImportEmpty), errors.As(err, &rowErr):
		return web.Invalid("file", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%d bookings imported (%d units).", result.Bookings, result.Units))
	return web.Redirect("/p/" + prop.Code + "/stays")
}

func readFile(upload *web.Upload) ([]arrivalfile.Row, error) {
	if upload == nil || upload.Size > arrivalfile.MaxBytes {
		return nil, errors.New("Choose a CSV or XLSX file up to 2 MB.")
	}
	f, err := upload.Open()
	if err != nil {
		return nil, errors.New("The arrival file could not be opened.")
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, arrivalfile.MaxBytes+1))
	if err != nil {
		return nil, errors.New("The arrival file could not be read.")
	}
	return arrivalfile.Read(upload.Name, raw)
}
