package staygroups

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

func Create(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	guests, err := db.Select[guestOption](r, "select id, name from guests where property_id = ? and anonymized_at is null and merged_into_id is null order by name, id", prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	props, err := bookingOptions(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	props["guests"] = guests
	return inertia.Render("Stays/Groups/Create", props)
}

type guestOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[GroupForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	units := make([]ledger.CreateStayInput, len(form.Units))
	for i, unit := range form.Units {
		units[i] = unit.Input(r)
	}
	group, err := ledger.CreateStayGroup(r, prop, models.CurrentUser(r), ledger.CreateStayGroupInput{
		BookerID: form.BookerID, Name: form.Name, BillingMode: form.BillingMode, CompanyID: form.CompanyID, CreditOverrideReason: form.CreditOverrideReason,
		BookingSourceID: form.BookingSourceID, ExternalReference: form.ExternalReference, Units: units,
	})
	if err != nil {
		return invalidGroup(err)
	}
	return web.Redirect(groupURL(prop, group.ID))
}

func Show(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	group, err := ledger.FindStayGroup(r, prop.ID, groupID)
	if err != nil {
		return invalidGroup(err)
	}
	booker, err := model.Query[models.Guest]().WhereEq("property_id", prop.ID).WhereEq("id", group.BookerID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	stays, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("stay_group_id", group.ID).
		With("unit_type", "unit", "rate_plan").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	props, err := bookingOptions(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	allowAdd, err := ledger.IsStayGroupOpen(r, prop.ID, group.ID)
	if err != nil {
		return web.Fail(err)
	}
	props["group"], props["stays"], props["bookerName"] = group, stays, booker.Name
	props["canManage"] = guards.HasPermission(r, models.PermReservationsManage)
	props["allowAdd"] = allowAdd
	props["groupUrl"] = groupURL(prop, group.ID)
	schedule, err := ledger.ViewReservationPaymentSchedule(r, prop, group)
	if err != nil {
		return web.Fail(err)
	}
	props["agentBill"] = schedule.Bill
	props["paymentSchedule"] = schedule
	pending, err := db.SelectOne[int](r, `select count(*) from payment_proofs where property_id = ?
		and stay_group_id = ? and status = ?`, prop.ID, group.ID, models.PaymentProofSubmitted)
	if err != nil {
		return web.Fail(err)
	}
	props["pendingPaymentProofs"] = pending
	return inertia.Render("Stays/Groups/Show", props)
}

func Update(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[GroupForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if err := ledger.UpdateStayGroup(r, prop, models.CurrentUser(r), groupID, form.Name, form.BillingMode); err != nil {
		return invalidGroup(err)
	}
	return web.Redirect(groupURL(prop, groupID))
}

func bookingOptions(r *web.Request, prop *models.Property) (inertia.Props, error) {
	types, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereNull("archived_at").OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}
	plans, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereNull("archived_at").WhereEq("active", true).OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}
	extras, err := ledger.StayAddOnOptions(r, prop.ID)
	if err != nil {
		return nil, err
	}
	companies, err := ledger.BookingCompanyOptions(r, prop.ID)
	if err != nil {
		return nil, err
	}
	return inertia.Props{
		"unitTypes": types, "ratePlans": plans, "billingModes": models.BillingModeOptions(), "addOnOptions": extras,
		"companies": companies, "canOverrideCredit": guards.HasPermission(r, models.PermCompanyCreditOverride),
		"today": core.PropertyToday(r, prop.ID), "staysUrl": fmt.Sprintf("/p/%s/stays", prop.Code),
		"storeUrl": fmt.Sprintf("/p/%s/stay-groups", prop.Code),
	}, nil
}

func groupURL(prop *models.Property, groupID int64) string {
	return fmt.Sprintf("/p/%s/stay-groups/%d", prop.Code, groupID)
}
