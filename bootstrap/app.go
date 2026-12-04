package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/features"
	"app/jobs"
	"app/listeners"
	appmiddleware "app/middleware"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(appmiddleware.LogoutDeactivatedUsers{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Features:  features.All,

		Services: laravel.BuildServices(services.New),
	}
}

type authUserProp struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	IsAdmin bool   `json:"isAdmin"`
}

type authPropertyProp struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	Currency     string `json:"currency"`
	BusinessDate string `json:"businessDate"`
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":             config.From(r).App.Name,
		"status":           r.Session().Get("status"),
		"toast":            r.Session().Get("toast"),
		"supportTwoFactor": nil,
		"auth":             map[string]any{"user": nil, "property": nil},
	}

	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}

	if stf := appmiddleware.SupportTwoFactorProp(r, user); stf != nil {
		props["supportTwoFactor"] = stf
	}

	authData := map[string]any{
		"user": authUserProp{
			ID:      user.ID,
			Name:    user.Name,
			Email:   user.Email,
			IsAdmin: user.IsAdmin,
		},
		"property": nil,
	}

	if prop := appmiddleware.CurrentProperty(r); prop != nil {
		authData["property"] = propToShared(prop)
	} else if user.PropertyID != nil {
		if prop, err := model.Find[models.Property](r, *user.PropertyID); err == nil {
			authData["property"] = propToShared(&prop)
		}
	}

	props["auth"] = authData
	return props, nil
}

func propToShared(prop *models.Property) authPropertyProp {
	return authPropertyProp{
		Code:         prop.Code,
		Name:         prop.Name,
		Currency:     prop.Currency,
		BusinessDate: prop.BusinessDate.String(),
	}
}
