package adminpayoutaccountreveals

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/commissions"
	"app/handlers/admin/adminpayoutvouchers"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	v, err := adminpayoutvouchers.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	number, err := commissions.RevealVoucherAccount(r, v, models.CurrentUser(r))
	if err == nil && number != "" {
		inertia.Flash(r, "payoutAccount", number)
	}
	return adminpayoutvouchers.Result(v, err)
}
