package admingolivereviews

import (
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/onboarding"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	prop, err := model.Query[models.Property]().WhereEq("code", strings.ToUpper(r.PathValue("code"))).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	review, err := onboarding.LatestGoLiveReview(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	if prop.Status != models.PropertyPendingApproval || review == nil || review.Decision != nil {
		return web.RedirectRoute("admin.properties.index")
	}
	progress, err := onboarding.OnboardingProgress(r, &prop)
	if err != nil {
		return web.Fail(err)
	}
	location, err := onboarding.OnboardingPropertyLocation(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	channels, err := onboarding.PlannedOnboardingChannels(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	submitter, err := model.Find[models.User](r, review.SubmittedBy)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/GoLiveReview", inertia.Props{
		"property": map[string]any{
			"name": prop.Name, "code": prop.Code, "city": prop.City, "address": prop.AddressLine1,
			"country": prop.CountryCode, "currency": prop.Currency,
		},
		"submitter": submitter.Name, "submittedAt": review.SubmittedAt.In(location).Format("2 Jan 2006, 15:04 MST"), "openingDate": date.TodayIn(r, location),
		"plannedChannels": channels,
		"reviewId":        review.ID, "progress": progress,
		"decisionUrl": "/admin/properties/" + prop.Code + "/go-live-decisions",
	})
}
