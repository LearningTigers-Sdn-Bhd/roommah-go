package webhookendpoints

import (
	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"strconv"

	"app/actions/core"
	"app/guards"
	"app/integrations/outgoingwebhooks"
	"app/models"
)

type endpointForm struct {
	Name     string                `json:"name"`
	URL      string                `json:"url"`
	IsActive bool                  `json:"is_active"`
	Events   []models.WebhookEvent `json:"events"`
}

func (f *endpointForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.URL, rule.Required, rule.Max(2048)),
	)
}

func Path(r *web.Request) string {
	return "/p/" + guards.CurrentProperty(r).Code + "/settings/webhooks"
}

func Index(r *web.Request) *web.Response {
	endpoints, err := core.WebhookEndpointQuery(guards.CurrentProperty(r).ID).
		With("events").OrderBy("name").OrderBy("id").SimplePaginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	if encrypted, ok := r.Session().Pull[string](secretFlashKey(r)); ok {
		secret, err := crypt.DecryptString(r, encrypted)
		if err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "webhookSecret", secret)
	}
	return inertia.Render("Settings/Webhooks", inertia.Props{
		"base": Path(r), "endpoints": endpoints, "events": models.WebhookEventOptions(),
	}).WithHeader("Cache-Control", "private, no-store")
}

func Create(r *web.Request) *web.Response {
	return renderForm(r, nil)
}

func Edit(r *web.Request) *web.Response {
	id, err := r.PathInt("endpoint")
	if err != nil {
		return web.Fail(err)
	}
	endpoint, err := core.WebhookEndpointQuery(guards.CurrentProperty(r).ID).With("events").WhereEq("id", id).First(r)
	if err != nil {
		return web.Fail(err)
	}
	return renderForm(r, &endpoint)
}

func renderForm(r *web.Request, endpoint *models.WebhookEndpoint) *web.Response {
	action := Path(r)
	if endpoint != nil {
		action += "/endpoints/" + strconv.FormatInt(endpoint.ID, 10)
	}
	return inertia.Render("Settings/WebhookEndpointForm", inertia.Props{
		"base": Path(r), "action": action, "endpoint": endpoint, "events": models.WebhookEventOptions(),
	}).WithHeader("Cache-Control", "private, no-store")
}

func Store(r *web.Request) *web.Response { return save(r, 0) }

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("endpoint")
	if err != nil {
		return web.Fail(err)
	}
	if id <= 0 {
		return web.Abort(404)
	}
	return save(r, id)
}

func save(r *web.Request, id int64) *web.Response {
	propertyID := guards.CurrentProperty(r).ID
	form, err := r.Validate[endpointForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !core.ValidWebhookSubscriptions(form.Events) {
		return web.Invalid("events", "Choose one or more supported events.")
	}
	checkDestination := true
	if id != 0 {
		endpoint, err := core.WebhookEndpointQuery(propertyID).WhereEq("id", id).First(r)
		if err != nil {
			return web.Fail(err)
		}
		checkDestination = endpoint.URL != form.URL || (form.IsActive && !endpoint.IsActive)
	}
	if checkDestination {
		if err := outgoingwebhooks.ValidateURL(r, form.URL); err != nil {
			return web.Invalid("url", err.Error())
		}
	}

	secret, err := core.SaveWebhookEndpoint(r, propertyID, id, core.WebhookEndpointInput(form))
	if err != nil {
		return web.Fail(err)
	}
	return RedirectWithSecret(r, secret)
}

func RedirectWithSecret(r *web.Request, secret string) *web.Response {
	if secret != "" {
		encrypter, err := crypt.From(r)
		if err != nil {
			return web.Fail(err)
		}
		r.Session().Flash(secretFlashKey(r), encrypter.EncryptString(secret))
	}
	return web.Redirect(Path(r)).WithHeader("Cache-Control", "private, no-store")
}

func secretFlashKey(r *web.Request) string {
	return "outgoing-webhooks.secret." + guards.CurrentProperty(r).Code
}
