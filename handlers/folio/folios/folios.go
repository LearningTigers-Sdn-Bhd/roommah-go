package folios

import (
	"fmt"
	"maps"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
	"app/services"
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
	StayLabel     string       `json:"stayLabel"`
	Nights        int          `json:"nights"`
	Adults        int          `json:"adults"`
	Status        models.Badge `json:"status"`
}

type chargeItemOption struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	DefaultAmount *string `json:"defaultAmount"`
	AllowOverride bool    `json:"allowOverride"`
}

type paymentMethodOption struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	Type              string `json:"type"`
	RequiresReference bool   `json:"requiresReference"`
}

type folioPermissions struct {
	PostCharge        bool `json:"postCharge"`
	Reverse           bool `json:"reverse"`
	RecordPayment     bool `json:"recordPayment"`
	Refund            bool `json:"refund"`
	RefundOtherMethod bool `json:"refundOtherMethod"`
	Close             bool `json:"close"`
	Reopen            bool `json:"reopen"`
	VoidFolio         bool `json:"voidFolio"`
	PrintInvoice      bool `json:"printInvoice"`
	NightAudit        bool `json:"nightAudit"`
	Discount          bool `json:"discount"`
	DiscountOpen      bool `json:"discountOpen"`
	WaiveTax          bool `json:"waiveTax"`
	LineTaxes         bool `json:"lineTaxes"`
}

func Show(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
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

	statement, err := ledger.BuildFolioStatement(r, prop, &stay)
	if err != nil {
		return web.Fail(err)
	}

	perms := resolveFolioPermissions(r)
	applyPermissionsToStatement(&statement, perms)

	chargeItems, paymentMethods, refundMethods, err := loadFolioFormOptions(r, prop.ID, perms)
	if err != nil {
		return web.Fail(err)
	}

	invoice, err := einvoiceProps(r, prop, stay, &statement)
	if err != nil {
		return web.Fail(err)
	}
	extra, err := ledgerEditProps(r, prop, stay.ID, perms, statement.IsOpen)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{
		"einvoice":              invoice,
		"stay":                  buildStayDetail(stay),
		"folio":                 statement,
		"can":                   perms,
		"onlinePaymentsEnabled": services.From(r).CurlecConfigured(),
		"businessDate":          prop.BusinessDate.String(),
		"paymentPurposes":       models.PaymentPurposeOptions(),
		"chargeItems":           chargeItems,
		"paymentMethods":        paymentMethods,
		"refundMethods":         refundMethods,
		"urls": map[string]string{
			"index":         fmt.Sprintf("/p/%s/stays", prop.Code),
			"postNight":     fmt.Sprintf("/p/%s/stays/%d/night-charges", prop.Code, stay.ID),
			"postCharge":    fmt.Sprintf("/p/%s/stays/%d/charges", prop.Code, stay.ID),
			"discountQuote": fmt.Sprintf("/p/%s/stays/%d/discount-quotes", prop.Code, stay.ID),
			"applyDiscount": fmt.Sprintf("/p/%s/stays/%d/discounts", prop.Code, stay.ID),
			"recordPayment": fmt.Sprintf("/p/%s/stays/%d/payments", prop.Code, stay.ID),
			"curlecOrder":   fmt.Sprintf("/p/%s/stays/%d/curlec-orders", prop.Code, stay.ID),
			"closeFolio":    fmt.Sprintf("/p/%s/stays/%d/folio-closures", prop.Code, stay.ID),
			"voidFolio":     fmt.Sprintf("/p/%s/stays/%d/folio-voids", prop.Code, stay.ID),
			"invoice":       fmt.Sprintf("/p/%s/stays/%d/invoice", prop.Code, stay.ID),
			"nightAudit":    fmt.Sprintf("/p/%s/night-audit", prop.Code),
			"creditRefund":  fmt.Sprintf("/p/%s/stays/%d/credit-refunds", prop.Code, stay.ID),
			"manualFolio":   fmt.Sprintf("/p/%s/stays/%d/manual-folio", prop.Code, stay.ID),
		},
	}
	maps.Copy(props, extra)
	return inertia.Render("Stays/Folio", props)
}

func resolveFolioPermissions(r *web.Request) folioPermissions {
	return folioPermissions{
		PostCharge:        guards.HasPermission(r, models.PermFolioPostCharge),
		Reverse:           guards.HasPermission(r, models.PermFolioReverse),
		RecordPayment:     guards.HasPermission(r, models.PermPaymentRecord),
		Refund:            guards.HasPermission(r, models.PermPaymentRefund),
		RefundOtherMethod: guards.HasPermission(r, models.PermPaymentRefundOtherMethod),
		Close:             guards.HasPermission(r, models.PermFolioClose),
		Reopen:            guards.HasPermission(r, models.PermFolioReopen),
		VoidFolio:         guards.HasPermission(r, models.PermFolioVoid),
		PrintInvoice:      guards.HasPermission(r, models.PermFolioPrintVoucher),
		NightAudit:        guards.HasPermission(r, models.PermNightAuditRun),
		Discount:          guards.HasPermission(r, models.PermFolioDiscount),
		DiscountOpen:      guards.HasPermission(r, models.PermFolioDiscountOpen),
		WaiveTax:          guards.HasPermission(r, models.PermFolioWaiveTax),
		LineTaxes:         guards.HasPermission(r, models.PermFolioManual),
	}
}

func applyPermissionsToStatement(stmt *ledger.FolioStatement, perms folioPermissions) {
	stmt.CanPostNext = stmt.CanPostNext && perms.PostCharge
	stmt.CanClose = stmt.CanClose && perms.Close
	stmt.CanReopen = stmt.CanReopen && perms.Reopen
	stmt.CanVoid = stmt.CanVoid && perms.VoidFolio
	stmt.CanPrintInvoice = stmt.CanPrintInvoice && perms.PrintInvoice
	for i := range stmt.Rows {
		allowed := perms.Reverse
		if stmt.Rows[i].RemovesDiscount {
			allowed = perms.Discount
		}
		stmt.Rows[i].CanReverse = stmt.Rows[i].CanReverse && allowed
		stmt.Rows[i].CanRefund = stmt.Rows[i].CanRefund && perms.Refund
		stmt.Rows[i].CanVoidPayment = stmt.Rows[i].CanVoidPayment && perms.Refund
		if !perms.LineTaxes {
			stmt.Rows[i].AddTaxURL, stmt.Rows[i].RemoveTaxURL = nil, nil
		}
	}
}

func loadFolioFormOptions(r *web.Request, propertyID int64, perms folioPermissions) ([]chargeItemOption, []paymentMethodOption, []paymentMethodOption, error) {
	items := []chargeItemOption{}
	if perms.PostCharge {
		rawItems, err := model.Query[models.ChargeItem]().
			WhereEq("property_id", propertyID).WhereEq("active", true).OrderBy("position").OrderBy("id").Get(r)
		if err != nil {
			return nil, nil, nil, err
		}
		for _, it := range rawItems {
			var def *string
			if it.DefaultAmount != nil {
				s := it.DefaultAmount.Round(2).String()
				def = &s
			}
			items = append(items, chargeItemOption{ID: it.ID, Name: it.Name, DefaultAmount: def, AllowOverride: it.AllowOverride})
		}
	}

	payMethods := []paymentMethodOption{}
	refundMethods := []paymentMethodOption{}
	if perms.RecordPayment || perms.RefundOtherMethod {
		rawMethods, err := model.Query[models.PaymentMethodConfig]().
			WhereEq("property_id", propertyID).WhereEq("active", true).OrderBy("position").OrderBy("id").Get(r)
		if err != nil {
			return nil, nil, nil, err
		}
		for _, m := range rawMethods {
			if m.Type == models.MethodDirectBill || m.Type == models.MethodOldSystem {
				continue
			}
			opt := paymentMethodOption{ID: m.ID, Name: m.Name, Type: string(m.Type), RequiresReference: m.RequiresReference}
			if perms.RecordPayment {
				payMethods = append(payMethods, opt)
			}
			if perms.RefundOtherMethod && m.Type.AddableByStaff() {
				refundMethods = append(refundMethods, opt)
			}
		}
	}
	return items, payMethods, refundMethods, nil
}

func buildStayDetail(stay models.Stay) stayDetail {
	detail := stayDetail{
		ID: stay.ID, Reference: stay.Reference,
		ArrivalDate: stay.ArrivalDate.String(), DepartureDate: stay.DepartureDate.String(),
		StayLabel: stay.DayUseLabel(),
		Nights:    stay.ArrivalDate.DaysUntil(stay.DepartureDate), Adults: stay.Adults,
		Status: stay.Status.Badge(),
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
		if stay.IsDayUse() && stay.RatePlan.PricingBasis != models.PricingDayUse {
			detail.RatePlanName = "Entered price"
		}
	}
	return detail
}
