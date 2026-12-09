package chargeitems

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

type ChargeItemForm struct {
	Name            string           `json:"name"`
	Code            string           `json:"code" transform:"uppercase"`
	Category        string           `json:"category"`
	Description     *string          `json:"description"`
	DefaultAmount   *numeric.Decimal `json:"default_amount"`
	ChargingUnit    string           `json:"charging_unit"`
	AllowOverride   bool             `json:"allow_override"`
	AutoAdd         bool             `json:"auto_add"`
	AutoAddChannels bool             `json:"auto_add_channels"`
	Active          bool             `json:"active"`
}

func (f *ChargeItemForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Code, rule.Required, rule.Max(20)),
		rule.Field(&f.ChargingUnit, rule.In("per_item", "per_night", "per_stay", "per_guest", "per_guest_night")),
	)
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[ChargeItemForm]()
	if err != nil {
		return web.Fail(err)
	}
	if models.TransactionCategory(form.Category) == models.CatFacility {
		return web.Invalid("category", "Add facilities in Settings › Facilities instead.")
	}

	item, err := access.CreateChargeItem(r, prop, models.CurrentUser(r), toChargeItemInput(form))
	if err != nil {
		return mapChargeItemError(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Charge item %s created.", item.Name))
	return web.Redirect(fmt.Sprintf("/p/%s/settings/catalogues", prop.Code))
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	itemID, err := r.PathInt("item")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ChargeItemForm]()
	if err != nil {
		return web.Fail(err)
	}
	if models.TransactionCategory(form.Category) == models.CatFacility {
		return web.Invalid("category", "Edit facilities in Settings › Facilities instead.")
	}

	item, err := access.UpdateChargeItem(r, prop, models.CurrentUser(r), itemID, toChargeItemInput(form))
	if err != nil {
		return mapChargeItemError(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Charge item %s saved.", item.Name))
	return web.Redirect(fmt.Sprintf("/p/%s/settings/catalogues", prop.Code))
}

func toChargeItemInput(form ChargeItemForm) access.ChargeItemInput {
	cat := models.TransactionCategory(form.Category)
	if cat == "" {
		cat = models.CatFee
	}
	unit := models.ChargingUnit(form.ChargingUnit)
	if unit == "" {
		unit = models.ChargingPerItem
	}
	return access.ChargeItemInput{
		Name:            form.Name,
		Code:            form.Code,
		Category:        cat,
		Description:     form.Description,
		DefaultAmount:   form.DefaultAmount,
		ChargingUnit:    unit,
		AllowOverride:   form.AllowOverride,
		AutoAdd:         form.AutoAdd,
		AutoAddChannels: form.AutoAddChannels,
		Active:          form.Active,
	}
}

func mapChargeItemError(err error) *web.Response {
	switch {
	case errors.Is(err, access.ErrDuplicateCode), errors.Is(err, access.ErrTransactionCodeFormat):
		return web.Invalid("code", err.Error())
	case errors.Is(err, access.ErrTransportFareName):
		return web.Invalid("name", err.Error())
	case errors.Is(err, access.ErrTransportFareInUse):
		return web.Invalid("active", err.Error())
	case errors.Is(err, access.ErrTransportFareAutoAdd):
		return web.Invalid("auto_add", err.Error())
	case errors.Is(err, access.ErrAutoAddNeedsPrice):
		return web.Invalid("default_amount", err.Error())
	default:
		return web.Fail(err)
	}
}
