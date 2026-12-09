package cleaningexports

import (
	"slices"

	"go.laravel.com/web"

	"app/actions/operations"
	"app/actions/reports"
	"app/guards"
	"app/handlers/reports/reportdownloads"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	filter, err := r.Bind[operations.CleaningExportFilter]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	layout, err := operations.LoadCleaningLayout(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := operations.CleaningExportRows(r, prop, models.CurrentUser(r), layout.Columns, filter)
	if err != nil {
		return web.Fail(err)
	}
	headers := make([]string, 0, len(layout.Columns))
	for _, key := range layout.Columns {
		index := slices.IndexFunc(operations.CleaningColumns, func(c models.EnumOption) bool { return c.Value == key })
		if index >= 0 {
			headers = append(headers, operations.CleaningColumns[index].Label)
		}
	}
	return reportdownloads.Send(r, prop, reportdownloads.Download{
		Key: "cleaning-tasks", Title: "Cleaning turnovers", Format: r.PathValue("format"),
		From: prop.BusinessDate, To: prop.BusinessDate, Landscape: &layout.Landscape,
		Sections: []reports.Section{reportdownloads.Section(headers, rows)},
	})
}
