package events

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilityresponses"
	"app/models"
)

type optionItem struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func monthBounds(today date.Date, key string) (*date.Date, *date.Date) {
	first := date.Date{Year: today.Year, Month: today.Month, Day: 1}
	switch key {
	case "all":
		return nil, nil
	case "next_month":
		start := first.AddMonths(1)
		end := start.AddMonths(1).AddDays(-1)
		return &start, &end
	case "last_month":
		start := first.AddMonths(-1)
		end := first.AddDays(-1)
		return &start, &end
	default:
		end := first.AddMonths(1).AddDays(-1)
		return &first, &end
	}
}

func payerOptions(r *web.Request, propertyID int64) ([]optionItem, []optionItem, error) {
	guests, companies := []optionItem{}, []optionItem{}
	var err error
	if guards.HasPermission(r, models.PermGuestsView) {
		guests, err = db.Select[optionItem](r, "select id, name from guests where property_id = ? and merged_into_id is null order by name limit 200", propertyID)
		if err != nil {
			return nil, nil, err
		}
	}
	if guards.HasPermission(r, models.PermCompanyView) {
		companies, err = db.Select[optionItem](r, "select id, name from companies where property_id = ? and status = 'active' order by name", propertyID)
		if err != nil {
			return nil, nil, err
		}
	}
	return guests, companies, nil
}

func buildEventShowProps(r *web.Request, prop *models.Property, event models.Event) (inertia.Props, error) {
	payer, err := ledger.FindEventPayer(r, prop.ID, event)
	if err != nil {
		return nil, err
	}
	statement, err := ledger.BuildEventFolioStatement(r, prop, event)
	if err != nil {
		return nil, err
	}
	bookings, err := ledger.OwnerFacilityBookings(r, prop, "event_id", event.ID)
	if err != nil {
		return nil, err
	}
	facilities, err := ledger.FacilityOptions(r, prop.ID)
	if err != nil {
		return nil, err
	}
	chargeItems, methods, err := eventFolioOptions(r, prop.ID)
	if err != nil {
		return nil, err
	}
	guests, companies, err := payerOptions(r, prop.ID)
	if err != nil {
		return nil, err
	}
	invoice, err := einvoiceProps(r, prop, event, &statement)
	if err != nil {
		return nil, err
	}
	purpose := models.EnumOption{Value: string(models.PurposeSettlement), Label: models.PurposeSettlement.Label()}
	if prop.BusinessDate.Before(event.StartsOn) {
		purpose = models.EnumOption{Value: string(models.PurposeAdvance), Label: models.PurposeAdvance.Label()}
	}
	return inertia.Props{
		"event": event, "statusBadge": event.Status.Badge(), "payer": payer, "folio": statement, "einvoice": invoice,
		"bookings": bookings, "facilities": facilities, "chargeItems": chargeItems, "paymentMethods": methods,
		"paymentPurposes": []models.EnumOption{purpose}, "guests": guests, "companies": companies,
		"businessDate": prop.BusinessDate.String(), "currency": prop.Currency,
		"can":  eventPermissions(r, event),
		"urls": eventURLs(facilityresponses.Base(r), event.ID),
	}, nil
}

func eventPermissions(r *web.Request, event models.Event) map[string]bool {
	return map[string]bool{
		"manage":           guards.HasPermission(r, models.PermEventsManage),
		"book":             event.Status.Open() && guards.HasPermission(r, models.PermFacilitiesBook),
		"postCharge":       guards.HasPermission(r, models.PermFolioPostCharge),
		"postBooking":      guards.HasPermission(r, models.PermFacilitiesBook) && guards.HasPermission(r, models.PermFolioPostCharge),
		"recordPayment":    guards.HasPermission(r, models.PermPaymentRecord),
		"reverse":          guards.HasPermission(r, models.PermFolioReverse),
		"close":            guards.HasPermission(r, models.PermFolioClose),
		"reopen":           guards.HasPermission(r, models.PermFolioReopen),
		"settleCityLedger": event.PayerCompanyID != nil && guards.HasPermission(r, models.PermCityLedgerInvoice),
		"company":          guards.HasPermission(r, models.PermCompanyView),
	}
}

func eventURLs(base string, eventID int64) map[string]string {
	eventBase := fmt.Sprintf("%s/events/%d", base, eventID)
	return map[string]string{
		"index": base + "/events", "update": eventBase, "confirm": eventBase + "/confirmation",
		"cancel": eventBase + "/cancellation", "postCharge": eventBase + "/charges", "payment": eventBase + "/payments",
		"close": eventBase + "/closure", "reopen": eventBase + "/reopening", "cityLedger": eventBase + "/city-ledger",
		"book": base + "/facility-bookings", "quote": base + "/facility-bookings/quote", "base": base,
	}
}

func eventFolioOptions(r *web.Request, propertyID int64) ([]map[string]any, []map[string]any, error) {
	items, err := model.Query[models.ChargeItem]().WhereEq("property_id", propertyID).WhereEq("active", true).OrderBy("position").OrderBy("id").Get(r)
	if err != nil {
		return nil, nil, err
	}
	methods, err := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", propertyID).WhereEq("active", true).OrderBy("position").OrderBy("id").Get(r)
	if err != nil {
		return nil, nil, err
	}
	itemOut := make([]map[string]any, 0, len(items))
	for _, it := range items {
		var amt *string
		if it.DefaultAmount != nil {
			amt = new(it.DefaultAmount.Round(2).String())
		}
		itemOut = append(itemOut, map[string]any{"id": it.ID, "name": it.Name, "defaultAmount": amt, "allowOverride": it.AllowOverride})
	}
	methodOut := make([]map[string]any, 0, len(methods))
	for _, m := range methods {
		if m.Type == models.MethodOtaCollected || m.Type == models.MethodOldSystem || m.Type == models.MethodDirectBill {
			continue
		}
		methodOut = append(methodOut, map[string]any{"id": m.ID, "name": m.Name, "type": string(m.Type), "requiresReference": m.RequiresReference})
	}
	return itemOut, methodOut, nil
}
