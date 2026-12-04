package folios

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type stayDetail struct {
	ID            int64        `json:"id"`
	Reference     string       `json:"reference"`
	GuestName     string       `json:"guestName"`
	GuestEmail    *string      `json:"guestEmail"`
	UnitName      string       `json:"unitName"`
	UnitTypeName  string       `json:"unitTypeName"`
	RatePlanName  string       `json:"ratePlanName"`
	ArrivalDate   string       `json:"arrivalDate"`
	DepartureDate string       `json:"departureDate"`
	Nights        int          `json:"nights"`
	Adults        int          `json:"adults"`
	Status        models.Badge `json:"status"`
}

func Show(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}

	stay, err := model.Query[models.Stay]().
		WhereEq("id", stayID).
		WhereEq("property_id", prop.ID).
		With("guest", "unit", "unit_type", "rate_plan").
		First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	statement, err := actions.BuildFolioStatement(r, prop, &stay)
	if err != nil {
		return web.Fail(err)
	}

	detail := stayDetail{
		ID:            stay.ID,
		Reference:     stay.Reference,
		ArrivalDate:   stay.ArrivalDate.String(),
		DepartureDate: stay.DepartureDate.String(),
		Nights:        stay.ArrivalDate.DaysUntil(stay.DepartureDate),
		Adults:        stay.Adults,
		Status:        stay.Status.Badge(),
	}
	if stay.Guest != nil {
		detail.GuestName = stay.Guest.Name
		detail.GuestEmail = stay.Guest.Email
	}
	if stay.Unit != nil {
		detail.UnitName = stay.Unit.Name
	}
	if stay.UnitType != nil {
		detail.UnitTypeName = stay.UnitType.Name
	}
	if stay.RatePlan != nil {
		detail.RatePlanName = stay.RatePlan.Name
	}

	return inertia.Render("Stays/Folio", inertia.Props{
		"stay":            detail,
		"folio":           statement,
		"businessDate":    prop.BusinessDate.String(),
		"paymentPurposes": models.PaymentPurposeOptions(),
		"urls": map[string]string{
			"index":               fmt.Sprintf("/p/%s/stays", prop.Code),
			"postNight":           fmt.Sprintf("/p/%s/stays/%d/night-charges", prop.Code, stay.ID),
			"recordPayment":       fmt.Sprintf("/p/%s/stays/%d/payments", prop.Code, stay.ID),
			"closeFolio":          fmt.Sprintf("/p/%s/stays/%d/folio-closures", prop.Code, stay.ID),
			"advanceBusinessDate": fmt.Sprintf("/p/%s/business-date", prop.Code),
		},
	})
}
