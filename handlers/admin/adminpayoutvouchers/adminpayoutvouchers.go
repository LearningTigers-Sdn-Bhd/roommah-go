package adminpayoutvouchers

import (
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/commissions"
	"app/handlers/folio/propertypayoutvouchers"
	"app/models"
)

type voucherRow struct {
	models.PayoutVoucher
	PropertyCode string `json:"property_code"`
}

func Index(r *web.Request) *web.Response {
	status := r.URL.Query().Get("status")
	vouchers, err := db.Select[voucherRow](r, `
        select v.*, p.code property_code from payout_vouchers v join properties p on p.id = v.property_id
        where (? = '' or v.status = ?) order by v.period_end desc, p.code limit 250
    `, status, status)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Commissions/Vouchers", inertia.Props{"vouchers": vouchers, "status": status,
		"base": "/admin/commissions/vouchers", "admin": true})
}

func Show(r *web.Request) *web.Response {
	v, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	property, err := model.Find[models.Property](r, v.PropertyID)
	if err != nil {
		return web.Fail(err)
	}
	return propertypayoutvouchers.Render(r, property, v.ID, true)
}

func Find(r *web.Request) (models.PayoutVoucher, error) {
	id, err := r.PathInt("voucher")
	if err != nil {
		return models.PayoutVoucher{}, err
	}
	return model.Find[models.PayoutVoucher](r, int64(id))
}

func Result(v models.PayoutVoucher, err error) *web.Response {
	switch {
	case errors.Is(err, commissions.ErrVoucherState), errors.Is(err, commissions.ErrMissingPayoutAccount),
		errors.Is(err, commissions.ErrTransfer), errors.Is(err, commissions.ErrAdjustment):
		return web.Invalid("voucher", err.Error())
	case err != nil:
		return web.Fail(err)
	default:
		return web.Redirect(fmt.Sprintf("/admin/commissions/vouchers/%d", v.ID))
	}
}
