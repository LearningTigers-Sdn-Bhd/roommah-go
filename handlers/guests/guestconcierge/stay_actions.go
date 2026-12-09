package guestconcierge

import (
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/einvoice"
	"app/actions/guestapp"
	"app/actions/guestrequests"
	"app/actions/kiosk"
	"app/guards"
	"app/models"
	"app/services"
)

func addStayActions(r *web.Request, props inertia.Props, view guestapp.GuestConciergeView) error {
	gs := guards.CurrentGuestStay(r)
	settings, err := guestapp.LoadConciergeSettings(r, &gs.Property)
	if err != nil {
		return err
	}
	due, err := kiosk.ConciergePaymentDue(r, &gs.Property, gs.Stay, settings, view.Folio.Balance)
	if err != nil {
		return err
	}
	actions := map[string]any{}
	if gs.Stay.Status == models.StayConfirmed {
		actions["checkInUrl"], err = stayActionURL(r, "guest.concierge.check-in")
		if err != nil {
			return err
		}
	}
	if due.Sign() > 0 && !view.Folio.IsClosed {
		gateway, _, _ := services.From(r).CurlecFor(kiosk.ConciergePaymentMode(gs.Stay, settings))
		if gateway != nil {
			actions["paymentUrl"], err = stayActionURL(r, "guest.concierge.payments.store")
			if err != nil {
				return err
			}
		}
		actions["amountDue"] = due.String()
		if gs.Stay.ConciergeWalkInKey != nil && gs.Stay.KioskWalkInExpiresAt != nil {
			actions["holdEndsAt"] = gs.Stay.KioskWalkInExpiresAt.In(core.PropertyLocation(r, gs.Property.ID)).Format("15:04")
		}
		actions["testPayment"] = settings.TestPaymentsEnabled || gs.Stay.TestBooking
	}
	if gs.Stay.Status == models.StayCheckedIn {
		actions["checkout"], err = stayRequest(r, models.GuestRequestCheckOut, "guest.concierge.check-out-request")
	}
	if gs.Stay.Status == models.StayCheckedOut && settings.RefundRequestsEnabled {
		actions["refund"], err = stayRequest(r, models.GuestRequestRefund, "guest.concierge.refund-request")
	}
	if err != nil {
		return err
	}
	invoice, err := einvoice.GuestFolioEInvoice(r, &gs.Property, gs.Stay)
	if err != nil {
		return err
	}
	if invoice.CanRequest {
		actions["invoiceUrl"], err = stayActionURL(r, "guest.concierge.e-invoice.show")
	}
	actions["invoice"] = invoice
	props["actions"] = actions
	return err
}

type stayRequestView struct {
	URL        string  `json:"url,omitempty"`
	Status     string  `json:"status,omitempty"`
	Resolution *string `json:"resolution,omitempty"`
}

func stayRequest(r *web.Request, kind models.GuestRequestType, name string) (stayRequestView, error) {
	gs := guards.CurrentGuestStay(r)
	row, err := model.Query[models.GuestRequest]().WhereEq("property_id", gs.Property.ID).
		WhereEq("stay_id", gs.Stay.ID).WhereEq("type", kind).OrderByDesc("id").First(r)
	if err != nil && !db.IsNotFound(err) {
		return stayRequestView{}, err
	}
	var view stayRequestView
	if row.ID != 0 {
		view.Status = row.Status.Label()
		if row.Status == models.GuestRequestResolved {
			view.Resolution = row.ResolutionNote
		}
	}
	if !row.Status.Active() {
		view.URL, err = stayActionURL(r, name)
	}
	return view, err
}

func CheckIn(r *web.Request) *web.Response {
	gs := guards.CurrentGuestStay(r)
	if err := kiosk.CheckInConciergeStay(r, &gs.Property, gs.Stay.ID); err != nil {
		var refused *kiosk.RefusalError
		if errors.As(err, &refused) {
			return web.Invalid("check_in", refused.Message)
		}
		return web.Fail(err)
	}
	return backToStay(r, "You are checked in. See your door access details below.")
}

type stayRequestForm struct {
	Details string `json:"details"`
}

func (f *stayRequestForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Details, rule.Max(1000)))
}

func RequestCheckOut(r *web.Request) *web.Response {
	return submitStayRequest(r, models.GuestRequestCheckOut)
}

func RequestRefund(r *web.Request) *web.Response {
	gs := guards.CurrentGuestStay(r)
	settings, err := guestapp.LoadConciergeSettings(r, &gs.Property)
	if err != nil {
		return web.Fail(err)
	}
	if !settings.RefundRequestsEnabled {
		return web.Invalid("request_refund", "Online refund requests are off. Contact your host to ask for a refund.")
	}
	return submitStayRequest(r, models.GuestRequestRefund)
}

func submitStayRequest(r *web.Request, kind models.GuestRequestType) *web.Response {
	form, err := r.Validate[stayRequestForm]()
	if err != nil {
		return web.Fail(err)
	}
	field := "request_check_out"
	if kind == models.GuestRequestRefund {
		field = "request_refund"
	} else if form.Details == "" {
		form.Details = "Guest asked to check out."
	}
	gs := guards.CurrentGuestStay(r)
	_, err = guestrequests.Open(r, &gs.Property, nil, guestrequests.Intake{
		StayID: &gs.Stay.ID, Type: kind, Details: form.Details,
	})
	if err != nil {
		if errors.Is(err, guestrequests.ErrDetails) || errors.Is(err, guestrequests.ErrStayStatus) || errors.Is(err, guestrequests.ErrStayRequestPending) {
			return web.Invalid(field, err.Error())
		}
		return web.Fail(err)
	}
	return backToStay(r, "Request sent to your host.")
}

func stayActionURL(r *web.Request, route string) (string, error) {
	gs := guards.CurrentGuestStay(r)
	return urls.TemporarySignedRouteUntil(r, route, gs.ExpiresAt, "code", gs.Property.Code, "stay", gs.Stay.ID)
}

func backToStay(r *web.Request, message string) *web.Response {
	link, err := stayActionURL(r, "guest.concierge.show")
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", message)
	return web.Redirect(link).WithHeader("Referrer-Policy", "no-referrer")
}
