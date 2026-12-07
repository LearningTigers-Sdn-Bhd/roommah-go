package discounts

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

type discountRow struct {
	PostingCodeID      int64                `json:"posting_code_id"`
	ID                 int64                `json:"id"`
	Name               string               `json:"name"`
	Code               string               `json:"code"`
	Type               models.DiscountType  `json:"type"`
	Value              *numeric.Decimal     `json:"value"`
	AllowOverride      bool                 `json:"allow_override"`
	Scope              models.DiscountScope `json:"scope"`
	Active             bool                 `json:"active"`
	TransactionCodeIDs []int64              `json:"transaction_code_ids" db:"-"`
}

type chargeOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	if err := access.SeedCatalogues(r, prop); err != nil {
		return web.Fail(err)
	}
	rows, err := discountRows(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	charges, err := db.Select[chargeOption](r, `select id, name from transaction_codes where property_id = ? and kind = 'charge' order by name, id`, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	history, err := access.TransactionCodeHistory(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/Discounts", inertia.Props{
		"codeHistory": history,
		"discounts":   rows, "charges": charges, "currency": prop.Currency,
		"types": models.DiscountTypeOptions(), "scopes": models.DiscountScopeOptions(),
		"url": "/p/" + prop.Code + "/settings/discounts", "orderUrl": "/p/" + prop.Code + "/settings/discount-order",
	})
}

func discountRows(r *web.Request, propertyID int64) ([]discountRow, error) {
	rows, err := db.Select[discountRow](r, `
		select d.id, c.name, c.code, d.type, d.value, d.allow_override, d.scope, d.active, c.id posting_code_id
		from discounts d join transaction_codes c on c.id = d.transaction_code_id and c.property_id = d.property_id
		where d.property_id = ? order by d.active desc, d.position, d.id`, propertyID)
	if err != nil {
		return nil, err
	}
	type targetRow struct {
		DiscountID        int64
		TransactionCodeID int64
	}
	targets, err := db.Select[targetRow](r, `
		select t.discount_id, t.transaction_code_id from discount_transaction_codes t
		join discounts d on d.id = t.discount_id
		where d.property_id = ? order by t.transaction_code_id`, propertyID)
	if err != nil {
		return nil, err
	}
	byDiscount := make(map[int64][]int64)
	for _, target := range targets {
		byDiscount[target.DiscountID] = append(byDiscount[target.DiscountID], target.TransactionCodeID)
	}
	for i := range rows {
		rows[i].TransactionCodeIDs = append([]int64{}, byDiscount[rows[i].ID]...)
	}
	return rows, nil
}
