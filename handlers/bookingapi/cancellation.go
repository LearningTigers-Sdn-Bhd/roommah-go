package bookingapi

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions/booking"
	"app/models"
)

var errBookingNotFound = errors.New("booking not found")

type CancellationAcceptance struct {
	ExpectedRefund string `json:"expected_refund"`
}

func PreviewCancellation(r *web.Request) *web.Response {
	hold, stay, err := confirmedBooking(r)
	if err != nil {
		return cancellationError(err)
	}
	s := scope(r)
	plan, err := booking.PreviewBookingCancellation(r, &s.Property, hold, stay)
	if err != nil {
		return cancellationError(err)
	}
	return web.JSON(plan).WithHeader("Cache-Control", "no-store")
}

func Cancel(r *web.Request) *web.Response {
	hold, _, err := confirmedBooking(r)
	if err != nil {
		return cancellationError(err)
	}
	form, err := r.Bind[CancellationAcceptance]()
	if err != nil {
		return web.Fail(err)
	}
	expected, err := numeric.Parse(form.ExpectedRefund)
	if err != nil || expected.Sign() < 0 || !expected.Equal(expected.Round(2)) {
		return apiError(http.StatusUnprocessableEntity, "invalid_fields", "Accept the refund amount shown by the cancellation preview.")
	}
	s := scope(r)
	result, err := booking.CancelDirectBooking(r, &s.Property, hold, expected)
	if errors.Is(err, booking.ErrBookingRefundAttention) {
		return web.JSON(map[string]any{
			"status": "cancelled", "cancellation": result, "message": booking.ErrBookingRefundAttention.Error(),
		}).WithHeader("Cache-Control", "no-store")
	}
	if err != nil {
		return cancellationError(err)
	}
	return web.JSON(map[string]any{"status": "cancelled", "cancellation": result}).WithHeader("Cache-Control", "no-store")
}

func confirmedBooking(r *web.Request) (models.BookingHold, models.Stay, error) {
	s := scope(r)
	if s.ClientID == nil {
		return models.BookingHold{}, models.Stay{}, booking.ErrBookingClientUnauthorized
	}
	hold, err := findHold(r)
	if err != nil || hold.StayID == nil || hold.Status != models.BookingConfirmed {
		if err == nil {
			err = errBookingNotFound
		}
		return hold, models.Stay{}, err
	}
	stay, err := model.Query[models.Stay]().WhereEq("property_id", s.Property.ID).WhereEq("id", *hold.StayID).First(r)
	return hold, stay, err
}

func cancellationError(err error) *web.Response {
	var changed *booking.BookingRefundChanged
	switch {
	case errors.As(err, &changed):
		return web.JSON(map[string]any{"error": map[string]any{
			"code": "refund_changed", "message": changed.Error(), "current_refund": changed.Cancellation.Refund,
		}}).WithStatus(http.StatusConflict)
	case errors.Is(err, booking.ErrBookingAlreadyCancelled):
		return apiError(http.StatusConflict, "already_cancelled", err.Error())
	case errors.Is(err, booking.ErrBookingContactProperty):
		return apiError(http.StatusUnprocessableEntity, "contact_property", err.Error())
	case errors.Is(err, errBookingNotFound), db.IsNotFound(err):
		return apiError(http.StatusNotFound, "booking_not_found", "This booking could not be found. Open your signed booking link.")
	default:
		return bookingError(err)
	}
}
