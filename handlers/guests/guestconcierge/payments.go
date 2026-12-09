package guestconcierge

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/actions/ledger"
	"app/guards"
)

func StartPayment(r *web.Request) *web.Response {
	gs := guards.CurrentGuestStay(r)
	order, err := kiosk.StartConciergePayment(r, &gs.Property, gs.Stay.ID)
	switch {
	case errors.Is(err, ledger.ErrCurlecNothingDue):
		return paymentProblem("No payment is due here. Refresh your stay page or contact your host for help.")
	case errors.Is(err, ledger.ErrCurlecNotConfigured), errors.Is(err, ledger.ErrCurlecGuestOrderUnavailable):
		return paymentProblem("Online checkout is unavailable. Try again or ask your host how to pay.")
	case errors.Is(err, ledger.ErrCurlecGuestOrderPending):
		return paymentProblem(err.Error())
	case errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing):
		return paymentProblem("The property is closing its accounts. Try again in a few minutes.")
	case err != nil:
		return web.Fail(err)
	}
	order.CallbackURL, err = stayActionURL(r, "guest.concierge.payments.return")
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(order).WithStatus(http.StatusCreated).WithHeader("Cache-Control", "no-store")
}

type paymentReturn struct {
	OrderID   string `json:"razorpay_order_id"`
	PaymentID string `json:"razorpay_payment_id"`
	Signature string `json:"razorpay_signature"`
}

func PaymentReturn(r *web.Request) *web.Response {
	form, err := r.Bind[paymentReturn]()
	if err != nil {
		return web.Fail(err)
	}
	if form.OrderID == "" || form.PaymentID == "" || len(form.OrderID) > 100 || len(form.PaymentID) > 100 {
		return web.Abort(http.StatusBadRequest)
	}
	gs := guards.CurrentGuestStay(r)
	err = ledger.ConfirmCurlecGuestOrder(r, &gs.Property, gs.Stay.ID, form.OrderID, form.PaymentID, form.Signature)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, ledger.ErrCurlecBadSignature) {
		return web.Abort(http.StatusBadRequest)
	}
	if err != nil && !errors.Is(err, ledger.ErrCurlecGuestPaymentPending) {
		return web.Fail(err)
	}
	link, err := stayActionURL(r, "guest.concierge.show")
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(link).WithStatus(http.StatusSeeOther).WithHeader("Referrer-Policy", "no-referrer")
}

func paymentProblem(message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(http.StatusUnprocessableEntity)
}
