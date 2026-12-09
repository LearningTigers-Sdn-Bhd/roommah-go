package apitokens

import (
	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	tokens "app/actions/access/apitokens"
	"app/guards"
	"app/models"
)

type TokenForm struct {
	Name    string            `json:"name"`
	Ability models.APIAbility `json:"ability"`
}

func (f *TokenForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Ability, rule.Required, rule.In(models.APIAbilityKiosk)),
	)
}

func Index(r *web.Request) *web.Response {
	property := guards.CurrentProperty(r)
	tokens, err := model.Query[models.APIToken]().WhereEq("property_id", property.ID).
		WhereEq("ability", models.APIAbilityKiosk).Latest("id").SimplePaginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	if encrypted, ok := r.Session().Pull[string](secretFlashKey(property)); ok {
		secret, err := crypt.DecryptString(r, encrypted)
		if err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "apiToken", secret)
	}
	return inertia.Render("Settings/ApiTokens", inertia.Props{
		"base":      path(property),
		"tokens":    tokens.Items(),
		"abilities": models.APIAbilityOptions(),
		"previous":  tokens.PreviousPageURL(),
		"next":      tokens.NextPageURL(),
	}).WithHeader("Cache-Control", "no-store")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TokenForm]()
	if err != nil {
		return web.Fail(err)
	}
	property := guards.CurrentProperty(r)
	encrypter, err := crypt.From(r)
	if err != nil {
		return web.Fail(err)
	}
	secret, err := tokens.Issue(r, property.ID, models.CurrentUser(r), form.Name, form.Ability)
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Flash(secretFlashKey(property), encrypter.EncryptString(secret))
	return web.Redirect(path(property)).WithHeader("Cache-Control", "no-store")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("token")
	if err != nil {
		return web.Fail(err)
	}
	property := guards.CurrentProperty(r)
	if _, err := model.Query[models.APIToken]().WhereEq("property_id", property.ID).
		WhereEq("ability", models.APIAbilityKiosk).WhereEq("id", id).First(r); err != nil {
		return web.Fail(err)
	}
	if err := tokens.Revoke(r, property.ID, models.CurrentUser(r), id); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "API token revoked.")
	return web.Redirect(path(property)).WithHeader("Cache-Control", "no-store")
}

func path(property *models.Property) string {
	return "/p/" + property.Code + "/settings/api-tokens"
}

func secretFlashKey(property *models.Property) string {
	return "api-token.secret." + property.Code
}
