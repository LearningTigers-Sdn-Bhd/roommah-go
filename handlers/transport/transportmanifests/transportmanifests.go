package transportmanifests

import (
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions/reports"
	"app/guards"
	"app/handlers/reports/reportdownloads"
	"app/handlers/transport/transporthttp"
	"app/models"
)

type manifestForm struct {
	Date      date.Date                 `json:"date"`
	Direction models.TransportDirection `json:"direction"`
	Format    string                    `json:"format"`
	LegIDs    []int64                   `json:"leg_ids"`
}

func Store(mode models.TransportMode) web.Handler {
	return func(r *web.Request) *web.Response {
		input, err := r.Bind[manifestForm]()
		if err != nil {
			return web.Fail(err)
		}
		if input.Date.IsZero() {
			return web.Invalid("date", "Choose a manifest date.")
		}
		if input.Format != "" && input.Format != "csv" && input.Format != "pdf" {
			return web.Invalid("format", "Choose CSV or PDF.")
		}
		if input.Direction != "" && input.Direction != "both" && !input.Direction.Valid() {
			return web.Invalid("direction", "Choose a direction or both.")
		}
		var sections []reports.Section
		title, key := "Transfer Manifest", "transfer-manifest"
		if mode == models.TransportBoat {
			title, key = "Boat Manifest", "boat-manifest"
			sections, err = boatSections(r, input)
		} else {
			sections, err = transferSections(r, input)
		}
		if err != nil {
			return transporthttp.Fail(err)
		}
		return reportdownloads.Send(r, guards.CurrentProperty(r), reportdownloads.Download{
			Key: key, Title: title, From: input.Date, To: input.Date, Format: input.Format, Sections: sections,
		})
	}
}

func (f manifestForm) includes(id int64, direction models.TransportDirection) bool {
	if f.Direction.Valid() && f.Direction != direction {
		return false
	}
	for _, wanted := range f.LegIDs {
		if id == wanted {
			return true
		}
	}
	return len(f.LegIDs) == 0
}
