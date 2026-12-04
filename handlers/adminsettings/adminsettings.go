package adminsettings

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdateSettings struct {
	RequireGoLiveApproval   validation.Sometimes[bool]   `json:"require_go_live_approval"`
	MediaDisk               validation.Sometimes[string] `json:"media_disk"`
	AIBookingWebsiteEnabled validation.Sometimes[bool]   `json:"ai_booking_website_enabled"`
	AIStaffHelperEnabled    validation.Sometimes[bool]   `json:"ai_staff_helper_enabled"`
}

func (f *UpdateSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MediaDisk, rule.In("local", "r2")),
	)
}

func Edit(r *web.Request) *web.Response {
	settings, err := actions.GetPlatformSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Settings", inertia.Props{
		"settings":         settings,
		"mediaDiskOptions": models.MediaDiskOptions(),
		"updateUrl":        "/admin/settings",
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	input := actions.UpdatePlatformSettingsInput{}
	if v, ok := form.RequireGoLiveApproval.Get(); ok {
		input.RequireGoLiveApproval = &v
	}
	if v, ok := form.MediaDisk.Get(); ok {
		disk := models.MediaDisk(v)
		input.MediaDisk = &disk
	}
	if v, ok := form.AIBookingWebsiteEnabled.Get(); ok {
		input.AIBookingWebsiteEnabled = &v
	}
	if v, ok := form.AIStaffHelperEnabled.Get(); ok {
		input.AIStaffHelperEnabled = &v
	}

	_, changed, err := actions.UpdatePlatformSettings(r, models.CurrentUser(r), input)
	if err != nil {
		if errors.Is(err, actions.ErrInvalidMediaDisk) {
			return web.Invalid("media_disk", err.Error())
		}
		return web.Fail(err)
	}

	if changed {
		inertia.Flash(r, "toast", "Platform settings saved.")
	}
	return web.RedirectRoute("admin.settings.edit")
}
