package onboarding

import (
	"errors"
	"net/http"

	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/onboarding"
	"app/features"
	"app/guards"
	"app/models"
)

type StepConfirmation struct {
	Intent   string   `json:"intent"`
	Channels []string `json:"channels"`
}

func (f *StepConfirmation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Intent, rule.Required, rule.In("complete", "skip")),
		rule.Field(&f.Channels, rule.Max(len(models.SupportedChannelOTAs()))),
	)
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	if !prop.Status.IsSetup() {
		return web.Redirect("/p/" + prop.Code + "/stays")
	}
	progress, err := onboarding.OnboardingProgress(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(stepURL(prop, progress.Next))
}

func Show(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	key := models.OnboardingStep(r.PathValue("step"))
	if key == models.OnboardingReview && prop.Status == models.PropertyLive {
		return inertia.Render("Onboarding/Live", inertia.Props{
			"propertyName": prop.Name,
			"businessDate": prop.BusinessDate,
			"staysUrl":     "/p/" + prop.Code + "/stays",
		})
	}
	if !prop.Status.IsSetup() {
		return web.Redirect("/p/" + prop.Code + "/stays")
	}

	progress, err := onboarding.OnboardingProgress(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	step, found := progress.Step(key)
	if !found && key != models.OnboardingReview {
		return web.Abort(http.StatusNotFound)
	}

	if key == models.OnboardingDoorLocks {
		enabled, err := feature.For(prop).Active(r, features.DoorLocks)
		if err != nil {
			return web.Fail(err)
		}
		if !enabled {
			step.SettingsPath = ""
		}
	}

	var review *models.GoLiveReview
	if key == models.OnboardingReview {
		review, err = onboarding.LatestGoLiveReview(r, prop.ID)
		if err != nil {
			return web.Fail(err)
		}
	}

	props := inertia.Props{
		"propertyName": prop.Name, "status": prop.Status.Badge(), "progress": progress,
		"step": step, "isReview": key == models.OnboardingReview, "baseUrl": stepURL(prop, ""),
		"review": review,
	}
	if key == models.OnboardingChannels {
		planned, err := onboarding.PlannedOnboardingChannels(r, prop.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["plannedChannels"] = planned
		props["channelOptions"] = models.SupportedChannelOTAs()
	}
	return inertia.Render("Onboarding/Step", props)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StepConfirmation]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	key := models.OnboardingStep(r.PathValue("step"))
	err = onboarding.SaveOnboardingStep(r, prop, models.CurrentUser(r), key, form.Intent == "skip", form.Channels)
	switch {
	case errors.Is(err, onboarding.ErrOnboardingChannelChoice):
		return web.Invalid("channels", err.Error())
	case errors.Is(err, onboarding.ErrOnboardingStepMissing):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, onboarding.ErrOnboardingClosed), errors.Is(err, onboarding.ErrOnboardingStepLocked),
		errors.Is(err, onboarding.ErrOnboardingStepRequired), errors.Is(err, onboarding.ErrOnboardingStepIncomplete):
		return web.Invalid("intent", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	return web.Redirect(stepURL(prop, ""))
}

func stepURL(prop *models.Property, key models.OnboardingStep) string {
	base := "/p/" + prop.Code + "/onboarding"
	if key == "" {
		return base
	}
	return base + "/" + string(key)
}
