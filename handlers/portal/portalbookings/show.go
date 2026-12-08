package portalbookings

import (
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/ledger"
	"app/actions/portal"
	"app/guards"
	"app/models"
)

type unitRow struct {
	ID          int64             `json:"id"`
	Name        string            `json:"name"`
	Guest       string            `json:"guest"`
	Adults      int               `json:"adults"`
	Children    int               `json:"children"`
	Status      models.StayStatus `json:"-"`
	StatusLabel string            `json:"status"`
}

func Show(r *web.Request) *web.Response {
	scope := guards.CurrentPortal(r)
	id, err := r.PathInt("group")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	group, err := portal.FindBooking(r, scope.Property.ID, scope.Company.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	stays, err := db.Select[models.Stay](r, "select * from stays where property_id = ? and stay_group_id = ? order by id", scope.Property.ID, group.ID)
	if err != nil {
		return web.Fail(err)
	}
	canCancel, free := portal.CancellationOptions(scope.Property.BusinessDate, scope.Company, stays)
	props := inertia.Props{
		"id": group.ID, "bookingName": group.Name, "reference": group.Reference, "externalReference": group.ExternalReference,
		"canCancel": canCancel, "freeCancel": free, "cancellationRequested": group.CancellationRequestedAt != nil,
	}
	switch {
	case strings.HasSuffix(r.URL.Path, "/guests"):
		err = guestProps(r, scope, group.ID, stays, props)
	case strings.HasSuffix(r.URL.Path, "/payments"):
		err = paymentProps(r, scope, group, props)
	default:
		props["tab"] = "units"
		props["units"], err = unitRows(r, scope.Property.ID, group.ID)
	}
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Portal/Booking", props)
}

func unitRows(r *web.Request, propertyID, groupID int64) ([]unitRow, error) {
	rows, err := db.Select[unitRow](r, `
		select s.id, t.name, g.name as guest, s.adults, s.children, s.status from stays s
		join unit_types t on t.property_id = s.property_id and t.id = s.unit_type_id
		join guests g on g.property_id = s.property_id and g.id = s.guest_id
		where s.property_id = ? and s.stay_group_id = ? order by s.id`, propertyID, groupID)
	for i := range rows {
		rows[i].StatusLabel = rows[i].Status.Label()
	}
	return rows, err
}

func guestProps(r *web.Request, scope guards.PortalScope, groupID int64, stays []models.Stay, props inertia.Props) error {
	guests, err := portal.BookingGuests(r, scope.Property.ID, groupID)
	if err != nil {
		return err
	}
	editable := make(map[int64]bool, len(stays))
	for _, stay := range stays {
		editable[stay.ID] = portal.GuestEditAllowed(scope.Property.BusinessDate, scope.Company, stay)
	}
	props["tab"], props["guests"], props["editable"] = "guests", guests, editable
	props["identityTypes"] = models.IdentityDocumentOptions()
	return nil
}

func paymentProps(r *web.Request, scope guards.PortalScope, group models.StayGroup, props inertia.Props) error {
	schedule, err := ledger.ViewReservationPaymentSchedule(r, &scope.Property, group)
	if err != nil {
		return err
	}
	if schedule.Bill != nil && len(schedule.Stages) == 0 {
		schedule.Total, schedule.Paid = schedule.Bill.Agent.Total, schedule.Bill.Paid
		schedule.LeftToPay = schedule.Total.Sub(schedule.Paid)
		if schedule.LeftToPay.Sign() < 0 {
			schedule.LeftToPay = numeric.FromInt(0)
		}
	}
	proofs, err := ledger.PortalBookingProofs(r, scope.Property.ID, scope.Company.ID, group.ID)
	if err != nil {
		return err
	}
	slips, err := ledger.PortalBookingSlips(r, scope.Property.ID, scope.Company.ID, group.ID)
	if err != nil {
		return err
	}
	props["slips"] = slips
	banks, err := core.AvailableBankAccounts(r, scope.Property.ID)
	if err != nil {
		return err
	}
	canUpload, err := ledger.PortalBookingProofAvailable(r, scope.Company, group.ID, schedule.LeftToPay)
	if err != nil {
		return err
	}
	props["tab"], props["schedule"], props["proofs"], props["banks"], props["canUpload"] = "payments", schedule, proofs, banks, canUpload
	return nil
}
