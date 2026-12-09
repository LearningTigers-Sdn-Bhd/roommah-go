package aichats

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/actions/core"
	"app/guards"
	"app/models"
)

type inboxQuery struct {
	Tab    string         `json:"tab"`
	Thread string         `json:"thread"`
	Place  models.AIPlace `json:"place"`
	From   string         `json:"from"`
	To     string         `json:"to"`
	Page   int            `json:"page"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	q, err := r.Query[inboxQuery]()
	if err != nil {
		return web.Fail(err)
	}
	filters, err := listFilters(r, prop, q)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := aiassistant.InboxRows(r, prop.ID, filters)
	if err != nil {
		return web.Fail(err)
	}
	count, err := aiassistant.InboxCount(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{
		"base": base(prop), "rows": rows[:min(len(rows), aiassistant.InboxPageSize)],
		"query": q, "waiting": count, "page": filters.Offset/aiassistant.InboxPageSize + 1,
		"more": len(rows) > aiassistant.InboxPageSize, "places": inboxPlaces(),
		"canClose": guards.HasPermission(r, models.PermAIChatsClose),
	}
	if q.Thread != "" {
		conversation, err := aiassistant.InboxThread(r, prop.ID, q.Thread)
		if err != nil {
			return web.Fail(err)
		}
		props["thread"] = conversation
	}
	return inertia.Render("Operations/AiChats", props).WithHeader("Cache-Control", "no-store")
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	ok, err := aiassistant.ResolveThread(r, prop, models.CurrentUser(r), r.PathValue("thread"))
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		inertia.Flash(r, "error", "This chat is no longer waiting for a handover.")
	} else {
		inertia.Flash(r, "toast", "Handover resolved.")
	}
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	ok, err := aiassistant.CloseThread(r, prop, models.CurrentUser(r), r.PathValue("thread"))
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		inertia.Flash(r, "error", "This chat has already ended.")
	} else {
		inertia.Flash(r, "toast", "Chat closed.")
	}
	return web.Back()
}

func base(prop *models.Property) string {
	return "/p/" + prop.Code + "/ai-chats"
}

func inboxPlaces() []models.EnumOption {
	places := []models.AIPlace{models.AIPlaceConciergeLobby, models.AIPlaceConciergeStay, models.AIPlaceBookingEngine, models.AIPlaceAPI}
	options := make([]models.EnumOption, 0, len(places))
	for _, place := range places {
		options = append(options, models.EnumOption{Value: string(place), Label: place.Label()})
	}
	return options
}

func listFilters(r *web.Request, prop *models.Property, q inboxQuery) (aiassistant.InboxFilters, error) {
	filters := aiassistant.InboxFilters{All: q.Tab == "all", Place: q.Place, Offset: (max(1, min(10000, q.Page)) - 1) * aiassistant.InboxPageSize}
	if q.From == "" && q.To == "" {
		return filters, nil
	}
	settings, err := core.EnsurePropertySettings(r, prop.ID)
	if err != nil {
		return filters, err
	}
	local, err := time.LoadLocation(settings.TimeZone)
	if err != nil || settings.TimeZone == "" {
		local = time.UTC
	}
	if from, err := time.ParseInLocation(time.DateOnly, q.From, local); err == nil {
		filters.From = &from
	}
	if to, err := time.ParseInLocation(time.DateOnly, q.To, local); err == nil {
		filters.Until = new(to.AddDate(0, 0, 1))
	}
	return filters, nil
}
