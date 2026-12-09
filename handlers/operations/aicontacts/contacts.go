package aicontacts

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/actions/core"
	"app/guards"
	"app/models"
)

type filters struct {
	Channel models.AIChannel `json:"channel"`
	Search  string           `json:"q"`
	From    string           `json:"from"`
	To      string           `json:"to"`
	Page    int              `json:"page"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	query, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	query.Page = max(1, min(query.Page, 10000))
	from, until, err := contactDates(r, prop, query)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := aiassistant.ListContacts(r, prop.ID, aiassistant.ContactFilters{
		NameOrPhone: query.Search, Channel: query.Channel, From: from, Until: until,
		Offset: (query.Page - 1) * aiassistant.InboxPageSize,
	})
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Operations/AiContacts", inertia.Props{
		"base": base(prop), "query": query, "rows": rows[:min(len(rows), aiassistant.InboxPageSize)],
		"more": len(rows) > aiassistant.InboxPageSize,
	}).WithHeader("Cache-Control", "no-store")
}

func contactDates(r *web.Request, prop *models.Property, query filters) (*time.Time, *time.Time, error) {
	if query.From == "" && query.To == "" {
		return nil, nil, nil
	}
	setting, err := core.EnsurePropertySettings(r, prop.ID)
	if err != nil {
		return nil, nil, err
	}
	loc, err := time.LoadLocation(setting.TimeZone)
	if err != nil {
		loc = time.UTC
	}
	var from, until *time.Time
	if at, err := time.ParseInLocation(time.DateOnly, query.From, loc); err == nil {
		from = &at
	}
	if at, err := time.ParseInLocation(time.DateOnly, query.To, loc); err == nil {
		until = new(at.AddDate(0, 0, 1))
	}
	return from, until, nil
}

type detailQuery struct {
	Page   int    `json:"page"`
	Search string `json:"guest"`
	Thread string `json:"thread"`
}

func Show(r *web.Request) *web.Response {
	return show(r, false)
}

func Details(r *web.Request) *web.Response {
	return show(r, true)
}

func show(r *web.Request, details bool) *web.Response {
	prop := guards.CurrentProperty(r)
	id, err := r.PathInt("contact")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	contact, err := aiassistant.ContactDetails(r, prop.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	query, err := r.Query[detailQuery]()
	if err != nil {
		return web.Fail(err)
	}
	query.Page = max(1, min(query.Page, 10000))
	manage := guards.HasPermission(r, models.PermGuestsManage)
	props := inertia.Props{
		"base": base(prop), "href": fmt.Sprintf("%s/%d", base(prop), id),
		"contact": contact, "details": details, "canManage": manage, "query": query,
		"canClose": guards.HasPermission(r, models.PermAIChatsClose),
	}
	if manage && contact.GuestID == nil {
		props["choices"], err = aiassistant.ContactGuestChoices(r, prop.ID, contact.Phone, strings.TrimSpace(query.Search))
		if err != nil {
			return web.Fail(err)
		}
	}
	if !details {
		if failure := loadThreads(r, prop.ID, id, query, props); failure != nil {
			return failure
		}
	}
	return inertia.Render("Operations/AiContact", props).WithHeader("Cache-Control", "no-store")
}

func loadThreads(r *web.Request, propertyID, contactID int64, query detailQuery, props inertia.Props) *web.Response {
	rows, err := aiassistant.ContactThreads(r, propertyID, contactID, (query.Page-1)*aiassistant.InboxPageSize)
	if err != nil {
		return web.Fail(err)
	}
	props["threads"], props["more"] = rows[:min(len(rows), aiassistant.InboxPageSize)], len(rows) > aiassistant.InboxPageSize
	if query.Thread != "" {
		contactIDForThread, err := aiassistant.ContactIDForThread(r, propertyID, query.Thread)
		if err != nil {
			return web.Fail(err)
		}
		if contactIDForThread == nil || *contactIDForThread != contactID {
			return web.Abort(http.StatusNotFound)
		}
		props["thread"], err = aiassistant.InboxThread(r, propertyID, query.Thread)
		if err != nil {
			return web.Fail(err)
		}
	}
	return nil
}

func base(prop *models.Property) string {
	return "/p/" + prop.Code + "/ai-chats/contacts"
}
