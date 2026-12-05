package testdrive

import (
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	appmiddleware "app/middleware"
)

func Show(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	nightly := numeric.MustParse("320.00")
	nights := 2
	accommodation := nightly.Mul(numeric.FromInt(int64(nights)))
	cleaning := numeric.MustParse("80.00")
	deposit := numeric.MustParse("200.00")
	total := accommodation.Add(cleaning)

	return inertia.Render("Onboarding/TestDrive", inertia.Props{
		"setupUrl": "/p/" + prop.Code + "/onboarding",
		"sample": map[string]any{
			"property": "Riverside Suites", "unit": "Studio 2B", "guest": "Aina Tan", "reference": "SAMPLE-1001",
			"arrival": "18 December", "departure": "20 December", "checkIn": "15:00", "checkOut": "11:00",
			"nights": nights, "currency": "MYR", "nightly": nightly, "accommodation": accommodation,
			"cleaning": cleaning, "deposit": deposit, "balance": total.Sub(deposit),
		},
	})
}
