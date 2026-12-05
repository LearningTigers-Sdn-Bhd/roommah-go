package adminpayoutadjustments

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/commissions"
	"app/handlers/admin/adminpayoutvouchers"
	"app/models"
)

type adjustmentForm struct {
	Amount string `json:"amount"`
	Reason string `json:"reason"`
	Key    string `json:"idempotency_key"`
}

func (f *adjustmentForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Amount, rule.Required), rule.Field(&f.Reason, rule.Required, rule.Max(500)),
		rule.Field(&f.Key, rule.Required, rule.Max(120)))
}

func Store(r *web.Request) *web.Response {
	v, err := adminpayoutvouchers.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[adjustmentForm]()
	if err != nil {
		return web.Fail(err)
	}
	amount, err := numeric.Parse(f.Amount)
	if err != nil {
		return web.Invalid("amount", "Enter a decimal amount.")
	}
	return adminpayoutvouchers.Result(v, commissions.AdjustVoucher(r, v.PropertyID, v.ID, models.CurrentUser(r), amount, f.Reason, f.Key))
}
