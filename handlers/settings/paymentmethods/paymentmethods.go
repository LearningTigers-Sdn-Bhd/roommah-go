package paymentmethods

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

type PaymentMethodForm struct {
	Name                  string          `json:"name"`
	Code                  string          `json:"code" transform:"uppercase"`
	Type                  string          `json:"type"`
	SurchargeType         string          `json:"surcharge_type"`
	SurchargeValue        numeric.Decimal `json:"surcharge_value"`
	SurchargeChargeItemID *int64          `json:"surcharge_charge_item_id"`
	RequiresReference     bool            `json:"requires_reference"`
	Active                bool            `json:"active"`
}

func (f *PaymentMethodForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Code, rule.Required, rule.Max(20)),
		rule.Field(&f.SurchargeType, rule.In("none", "fixed", "percent")),
	)
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[PaymentMethodForm]()
	if err != nil {
		return web.Fail(err)
	}

	pm, err := access.CreatePaymentMethod(r, prop, models.CurrentUser(r), toPaymentMethodInput(form))
	if err != nil {
		return mapPaymentMethodError(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Payment method %s created.", pm.Name))
	return web.Redirect(fmt.Sprintf("/p/%s/settings/catalogues", prop.Code))
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	methodID, err := r.PathInt("method")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PaymentMethodForm]()
	if err != nil {
		return web.Fail(err)
	}

	pm, err := access.UpdatePaymentMethod(r, prop, models.CurrentUser(r), methodID, toPaymentMethodInput(form))
	if err != nil {
		return mapPaymentMethodError(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Payment method %s saved.", pm.Name))
	return web.Redirect(fmt.Sprintf("/p/%s/settings/catalogues", prop.Code))
}

func toPaymentMethodInput(form PaymentMethodForm) access.PaymentMethodInput {
	st := models.SurchargeType(form.SurchargeType)
	if st == "" {
		st = models.SurchargeNone
	}
	return access.PaymentMethodInput{
		Name:                  form.Name,
		Code:                  form.Code,
		Type:                  models.PaymentMethodType(form.Type),
		SurchargeType:         st,
		SurchargeValue:        form.SurchargeValue,
		SurchargeChargeItemID: form.SurchargeChargeItemID,
		RequiresReference:     form.RequiresReference,
		Active:                form.Active,
	}
}

func mapPaymentMethodError(err error) *web.Response {
	switch {
	case errors.Is(err, access.ErrDuplicateCode), errors.Is(err, access.ErrTransactionCodeFormat):
		return web.Invalid("code", err.Error())
	case errors.Is(err, access.ErrMethodTypeNotAddable), errors.Is(err, access.ErrOldSystemMethodFixed):
		return web.Invalid("type", err.Error())
	case errors.Is(err, access.ErrInvalidSurcharge):
		return web.Invalid("surcharge_value", err.Error())
	default:
		return web.Fail(err)
	}
}
