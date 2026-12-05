package bookingpolicies

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions/booking"
	"app/guards"
	"app/models"
)

type PolicyForm struct {
	Mode  models.BookingCancellationMode  `json:"mode"`
	Basis models.BookingCancellationBasis `json:"basis"`
	Steps []PolicyStep                    `json:"steps"`
}

type PolicyStep struct {
	DaysBefore int    `json:"days_before"`
	Value      string `json:"value"`
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	policy, err := booking.CurrentBookingPolicy(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	if policy == nil {
		settings, err := booking.LoadBookingWebsite(r, prop.ID)
		if err != nil {
			return web.Fail(err)
		}
		policy = legacyPolicy(settings)
	}
	return inertia.Render("Settings/BookingPolicy", inertia.Props{
		"policy": policy, "modes": models.BookingCancellationModes(), "bases": models.BookingCancellationBases(),
		"base":     "/p/" + prop.Code + "/settings/booking-website",
		"currency": prop.Currency,
	})
}

func legacyPolicy(settings models.BookingWebsiteSetting) *booking.BookingPolicy {
	policy := &booking.BookingPolicy{
		BookingCancellationPolicy: models.BookingCancellationPolicy{Mode: models.BookingCancellationFree, Basis: models.BookingCancellationWholeStay},
		Steps:                     []models.BookingCancellationStep{},
	}
	if settings.CancellationDays > 0 && settings.CancellationPercent.Sign() > 0 {
		policy.Mode = models.BookingCancellationPercent
		policy.Steps = []models.BookingCancellationStep{
			{DaysBefore: settings.CancellationDays, Value: numeric.FromInt(0)},
			{DaysBefore: 0, Value: settings.CancellationPercent},
		}
	}
	return policy
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[PolicyForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Steps) > 20 {
		return web.Invalid("steps", booking.ErrBookingPolicy.Error())
	}
	policy := booking.BookingPolicy{BookingCancellationPolicy: models.BookingCancellationPolicy{Mode: form.Mode, Basis: form.Basis}}
	for _, input := range form.Steps {
		amount, err := numeric.Parse(input.Value)
		if err != nil {
			return web.Invalid("steps", "Enter a fee for every step.")
		}
		policy.Steps = append(policy.Steps, models.BookingCancellationStep{DaysBefore: input.DaysBefore, Value: amount})
	}
	if err := booking.SaveBookingPolicy(r, guards.CurrentProperty(r), models.CurrentUser(r), policy); err != nil {
		if errors.Is(err, booking.ErrBookingPolicy) || errors.Is(err, booking.ErrBookingPolicyAmount) {
			return web.Invalid("steps", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Booking cancellation policy saved.")
	return web.Back()
}
