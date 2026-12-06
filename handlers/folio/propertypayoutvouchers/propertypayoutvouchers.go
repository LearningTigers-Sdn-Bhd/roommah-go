package propertypayoutvouchers

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/commissions"
	"app/guards"
	"app/handlers/documents"
	"app/handlers/folio/propertypayouts"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	if denied := propertypayouts.Visible(r, p.ID); denied != nil {
		return denied
	}
	vouchers, err := model.Query[models.PayoutVoucher]().WhereEq("property_id", p.ID).
		WhereIn("status", []models.PayoutVoucherStatus{models.VoucherApproved, models.VoucherPaid, models.VoucherCarriedForward}).
		OrderByDesc("period_end").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Commissions/Vouchers", inertia.Props{"vouchers": vouchers,
		"base": "/p/" + p.Code + "/finance/payouts/vouchers", "admin": false, "currency": p.Currency})
}

func Show(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	if denied := propertypayouts.Visible(r, p.ID); denied != nil {
		return denied
	}
	id, err := r.PathInt("voucher")
	if err != nil {
		return web.Fail(err)
	}
	return Render(r, *p, int64(id), false)
}

func Render(r *web.Request, p models.Property, id int64, admin bool) *web.Response {
	v, err := commissions.Voucher(r, p.ID, id, admin)
	if err != nil {
		return web.Fail(err)
	}
	entries, err := model.Query[models.CommissionEntry]().WhereEq("property_id", p.ID).
		WhereEq("payout_voucher_id", v.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	bank, err := commissions.VoucherBankDetails(r, v)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if r.URL.Query().Get("format") == "pdf" {
		return documents.PayoutVoucher(&p, v, bank, entries)
	}
	base := fmt.Sprintf("/p/%s/finance/payouts/vouchers/%d", p.Code, v.ID)
	if admin {
		base = fmt.Sprintf("/admin/commissions/vouchers/%d", v.ID)
	}
	return inertia.Render("Commissions/Voucher", inertia.Props{"voucher": v, "entries": entries, "admin": admin,
		"property": p.Name, "currency": p.Currency, "base": base, "print": r.URL.Query().Get("print") == "1",
		"bank": map[string]string{"bank_name": bank.BankName, "beneficiary": bank.Beneficiary, "last_four": bank.LastFour}})
}
