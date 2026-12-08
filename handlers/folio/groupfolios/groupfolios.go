package groupfolios

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type payerForm struct {
	GuestID   *int64 `json:"guest_id"`
	CompanyID *int64 `json:"company_id"`
}

func Show(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	group, err := ledger.FindStayGroup(r, prop.ID, groupID)
	if err != nil {
		return Respond(r, groupID, err)
	}
	folios, err := ledger.GroupFolioViews(r, prop.ID, groupID)
	if err != nil {
		return web.Fail(err)
	}
	rules, err := ledger.GroupRoutingRules(r, prop.ID, groupID)
	if err != nil {
		return web.Fail(err)
	}
	options, err := routingOptions(r, prop.ID, groupID)
	if err != nil {
		return web.Fail(err)
	}
	scheduledStays, err := ledger.GroupScheduledMoveOptions(r, prop, groupID)
	if err != nil {
		return web.Fail(err)
	}
	options["group"], options["folios"], options["rules"], options["scheduledStays"] = group, folios, rules, scheduledStays
	options["groupUrl"] = fmt.Sprintf("/p/%s/stay-groups/%d", prop.Code, groupID)
	options["canTransfer"] = guards.HasPermission(r, models.PermFolioTransfer)
	options["canRecordPayment"] = guards.HasPermission(r, models.PermPaymentRecord)
	proofs, methods, err := paymentProofReview(r, prop, groupID)
	if err != nil {
		return web.Fail(err)
	}
	options["paymentProofs"], options["proofMethods"] = proofs, methods
	if err := addCityLedgerOptions(r, prop, folios, options); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Stays/Groups/Folios", options)
}

func paymentProofReview(r *web.Request, prop *models.Property, groupID int64) ([]models.PaymentProof, []models.PaymentMethodConfig, error) {
	proofs, err := ledger.PaymentProofs(r, ledger.PaymentProofScope{PropertyID: prop.ID, GroupID: groupID})
	if err != nil || len(proofs) == 0 || !guards.HasPermission(r, models.PermPaymentRecord) {
		return proofs, nil, err
	}
	methods, err := ledger.PaymentProofMethods(r, prop.ID)
	return proofs, methods, err
}

func addCityLedgerOptions(r *web.Request, prop *models.Property, folios []ledger.GroupFolioView, options inertia.Props) error {
	cityFolios, err := ledger.CityLedgerFolioViews(r, prop, folios)
	if err != nil {
		return err
	}
	canInvoice := guards.HasPermission(r, models.PermCityLedgerInvoice)
	if !canInvoice {
		for id, folio := range cityFolios {
			folio.Warning = ""
			cityFolios[id] = folio
		}
	}
	options["cityLedgerFolios"], options["propertyCode"], options["currency"] = cityFolios, prop.Code, prop.Currency
	options["canInvoice"] = canInvoice
	options["canViewInvoice"] = guards.HasPermission(r, models.PermCompanyView)
	options["canCloseFolio"] = guards.HasPermission(r, models.PermFolioClose)
	options["canReopenFolio"] = guards.HasPermission(r, models.PermFolioReopen)
	options["canReverseFolio"] = guards.HasPermission(r, models.PermFolioReverse)
	return nil
}

func Store(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[payerForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	return Respond(r, groupID, ledger.CreateThirdPartyFolio(r, prop, models.CurrentUser(r), groupID, form.GuestID, form.CompanyID))
}

func routingOptions(r *web.Request, propertyID, groupID int64) (inertia.Props, error) {
	stays, err := model.Query[models.Stay]().WhereEq("property_id", propertyID).WhereEq("stay_group_id", groupID).OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	codes, err := model.Query[models.TransactionCode]().WhereEq("property_id", propertyID).WhereEq("kind", models.TransactionCharge).WhereEq("active", true).OrderBy("code").Get(r)
	if err != nil {
		return nil, err
	}
	guests, err := db.Select[ledger.BookingCompanyOption](r, "select id, name from guests where property_id = ? and merged_into_id is null and anonymized_at is null order by name", propertyID)
	if err != nil {
		return nil, err
	}
	companies, err := ledger.BookingCompanyOptions(r, propertyID)
	if err != nil {
		return nil, err
	}
	methods, err := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", propertyID).WhereEq("active", true).OrderBy("position").Get(r)
	if err != nil {
		return nil, err
	}
	return inertia.Props{"stays": stays, "codes": codes, "guests": guests, "companies": companies, "paymentMethods": methods}, nil
}

func Respond(r *web.Request, groupID int64, err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrRoutingSelectors), errors.Is(err, ledger.ErrRoutingOutsideGroup), errors.Is(err, ledger.ErrRoutingRuleExists),
		errors.Is(err, ledger.ErrRoutingRuleManual), errors.Is(err, ledger.ErrFolioNotOpen), errors.Is(err, ledger.ErrThirdPartyPayer),
		errors.Is(err, ledger.ErrBookingCompany), errors.Is(err, ledger.ErrGroupBookerInvalid), errors.Is(err, ledger.ErrReferenceRequired),
		errors.Is(err, ledger.ErrAmountInvalid), errors.Is(err, ledger.ErrPaymentKeyConflict), errors.Is(err, ledger.ErrMethodNotAvailable),
		errors.Is(err, ledger.ErrNotRefundable), errors.Is(err, ledger.ErrRefundExceedsPayment),
		errors.Is(err, ledger.ErrBusinessDateAuditing), errors.Is(err, ledger.ErrBusinessDateClosed),
		errors.Is(err, ledger.ErrNothingToMove), errors.Is(err, ledger.ErrTooManyCharges), errors.Is(err, ledger.ErrLineNotMovable),
		errors.Is(err, ledger.ErrMoveTargetNotGroup), errors.Is(err, ledger.ErrNothingScheduled), errors.Is(err, ledger.ErrInvalidMoveSchedule),
		errors.Is(err, ledger.ErrNotATaxMove), errors.Is(err, ledger.ErrAlreadyReversed),
		errors.Is(err, ledger.ErrSplitParts), errors.Is(err, ledger.ErrSplitTotalMismatch),
		errors.Is(err, ledger.ErrLineHasDiscount), errors.Is(err, access.ErrInclusiveTaxExceedsAmount):
		return web.Invalid("folio", err.Error())
	case err != nil:
		return web.Fail(err)
	default:
		return web.Redirect(fmt.Sprintf("/p/%s/stay-groups/%d/folios", guards.CurrentProperty(r).Code, groupID))
	}
}
