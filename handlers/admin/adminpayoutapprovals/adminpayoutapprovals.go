package adminpayoutapprovals

import (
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
	return adminpayoutvouchers.Result(v, commissions.ApproveVoucher(r, v.PropertyID, v.ID, models.CurrentUser(r)))
}
