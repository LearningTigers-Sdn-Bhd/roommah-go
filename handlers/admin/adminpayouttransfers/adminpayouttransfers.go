package adminpayouttransfers

import (
	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/commissions"
	"app/handlers/admin/adminpayoutvouchers"
	"app/models"
)

type transferForm struct {
	PaidOn    string `json:"paid_on"`
	Reference string `json:"reference"`
}

func (f *transferForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.PaidOn, rule.Required), rule.Field(&f.Reference, rule.Required, rule.Max(120)))
}

func Store(r *web.Request) *web.Response {
	v, err := adminpayoutvouchers.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[transferForm]()
	if err != nil {
		return web.Fail(err)
	}
	paid, err := date.Parse(f.PaidOn)
	if err != nil {
		return web.Invalid("paid_on", "Enter a transfer date.")
	}
	return adminpayoutvouchers.Result(v, commissions.PayVoucher(r, v.PropertyID, v.ID, models.CurrentUser(r), paid, f.Reference))
}
