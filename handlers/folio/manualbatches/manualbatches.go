package manualbatches

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type rowPayload struct {
	Key             string  `json:"key"`
	Type            string  `json:"type"`
	FolioID         *int64  `json:"folio_id"`
	StayID          *int64  `json:"stay_id"`
	ServiceDate     string  `json:"service_date"`
	ChargeItemID    *int64  `json:"charge_item_id"`
	Description     string  `json:"description"`
	Quantity        int     `json:"quantity"`
	Amount          string  `json:"amount"`
	TaxIDs          []int64 `json:"tax_ids"`
	OverrideTaxes   bool    `json:"override_taxes"`
	PaymentMethodID *int64  `json:"payment_method_id"`
	Purpose         string  `json:"purpose"`
	PaymentID       *int64  `json:"payment_id"`
	Reference       *string `json:"reference"`
}

type storePayload struct {
	ReasonOption   string       `json:"reason_option"`
	ReasonDetails  string       `json:"reason_details"`
	Reason         string       `json:"reason"`
	Rows           []rowPayload `json:"rows"`
	CloseFolio     bool         `json:"close_folio"`
	IdempotencyKey string       `json:"idempotency_key"`
}

func Show(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	stay, err := model.Query[models.Stay]().WhereEq("id", stayID).WhereEq("property_id", prop.ID).With("guest", "unit").First(r)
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
	items, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("active", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	methods, err := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", prop.ID).WhereEq("active", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	taxes, err := model.Query[models.Tax]().WhereEq("property_id", prop.ID).WhereEq("enabled", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Stays/ManualFolio", inertia.Props{
		"stay": map[string]any{
			"id": stay.ID, "reference": stay.Reference, "arrivalDate": stay.ArrivalDate.String(), "departureDate": stay.DepartureDate.String(),
		},
		"folio":           statement,
		"businessDate":    prop.BusinessDate.String(),
		"reasons":         models.ManualFolioReasonOptions(),
		"paymentPurposes": models.PaymentPurposeOptions(),
		"chargeItems":     items,
		"paymentMethods":  methods,
		"taxes":           taxes,
		"postUrl":         fmt.Sprintf("/p/%s/stays/%d/manual-folio", prop.Code, stay.ID),
		"folioUrl":        fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stay.ID),
	})
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	payload, err := r.Bind[storePayload]()
	if err != nil {
		return web.Fail(err)
	}
	rows, err := parseRows(payload.Rows)
	if err != nil {
		return web.Invalid("manual_batch", err.Error())
	}
	res, err := ledger.PostManualBatch(r, prop, models.CurrentUser(r), stayID, ledger.ManualBatchInput{
		ReasonOption: models.ManualFolioReason(strings.TrimSpace(payload.ReasonOption)), ReasonDetails: payload.ReasonDetails,
		Reason: payload.Reason, Rows: rows, CloseFolio: payload.CloseFolio, IdempotencyKey: payload.IdempotencyKey,
	})
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case isManualBatchInputError(err):
		return web.Invalid("manual_batch", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	if !res.Replayed {
		inertia.Flash(r, "toast", fmt.Sprintf("Posted %d manual line(s).", len(rows)))
	}
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}

func parseRows(raw []rowPayload) ([]ledger.ManualBatchRowInput, error) {
	out := make([]ledger.ManualBatchRowInput, 0, len(raw))
	for i, r := range raw {
		var sd date.Date
		if strings.TrimSpace(r.ServiceDate) != "" {
			parsed, err := date.Parse(strings.TrimSpace(r.ServiceDate))
			if err != nil {
				return nil, fmt.Errorf("row %d: invalid service date", i+1)
			}
			sd = parsed
		}
		amt, err := numeric.Parse(strings.TrimSpace(r.Amount))
		if err != nil {
			return nil, fmt.Errorf("row %d: invalid amount", i+1)
		}
		out = append(out, ledger.ManualBatchRowInput{
			Key: r.Key, Type: ledger.ManualBatchRowType(strings.TrimSpace(r.Type)),
			FolioID: r.FolioID, StayID: r.StayID, ServiceDate: sd,
			ChargeItemID: r.ChargeItemID, Description: r.Description, Quantity: r.Quantity,
			Amount: amt, TaxIDs: r.TaxIDs, OverrideTaxes: r.OverrideTaxes,
			PaymentMethodID: r.PaymentMethodID, Purpose: models.PaymentPurpose(strings.TrimSpace(r.Purpose)),
			PaymentID: r.PaymentID, Reference: r.Reference,
		})
	}
	return out, nil
}

func isManualBatchInputError(err error) bool {
	for _, target := range []error{
		ledger.ErrManualBatchEmpty, ledger.ErrManualBatchTooManyRows, ledger.ErrManualReasonRequired,
		ledger.ErrManualUnitRequired, ledger.ErrManualBatchKeyMismatch, ledger.ErrManualRowTypeInvalid,
		ledger.ErrDepositOnUnitOnly, ledger.ErrPurposeNotOffered, ledger.ErrServiceDateBeforeGoLive,
		ledger.ErrChargeServiceDateInvalid, ledger.ErrChargeQuantityInvalid, ledger.ErrChargeAmountInvalid,
		ledger.ErrChargeNotFound, ledger.ErrChargeOverrideNotAllowed, ledger.ErrStayNotPostable,
		ledger.ErrTaxNotAvailable, ledger.ErrFolioNotOpen, ledger.ErrBalanceNotZero, ledger.ErrOnlineRefundPending,
		ledger.ErrAmountInvalid, ledger.ErrPurposeInvalid, ledger.ErrMethodNotAvailable, ledger.ErrReferenceRequired,
		ledger.ErrNotRefundable, ledger.ErrRefundExceedsPayment, ledger.ErrBusinessDateClosed, ledger.ErrBusinessDateAuditing,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}
