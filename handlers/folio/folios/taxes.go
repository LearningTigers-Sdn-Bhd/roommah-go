package folios

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/models"
)

type folioTaxOption struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Waivable  bool   `json:"waivable" db:"can_be_waived"`
	Inclusive bool   `json:"inclusive" db:"is_inclusive"`
}

type folioTaxWaiver struct {
	TaxID     int64                  `json:"taxId" db:"tax_id"`
	Name      string                 `json:"name"`
	Reason    models.TaxWaiverReason `json:"reason"`
	PaidTo    *string                `json:"paidTo" db:"paid_to"`
	Reference string                 `json:"reference"`
	RemoveURL string                 `json:"removeUrl" db:"-"`
}

// ledgerEditProps loads the discount choices, the property's taxes, the stay's tax waivers and its opening balance.
func ledgerEditProps(r *web.Request, prop *models.Property, stayID int64, perms folioPermissions, open bool) (inertia.Props, error) {
	discounts := []ledger.FolioDiscountOption{}
	var err error
	if perms.Discount && open {
		if discounts, err = ledger.FolioDiscountOptions(r, prop.ID); err != nil {
			return nil, err
		}
	}
	taxes, err := db.Select[folioTaxOption](r, "select id, name, can_be_waived, is_inclusive from taxes where property_id = ? and enabled order by id", prop.ID)
	if err != nil {
		return nil, err
	}
	waivers, err := db.Select[folioTaxWaiver](r, `select w.tax_id, t.name, w.reason, w.paid_to, w.reference from stay_tax_waivers w
		join taxes t on t.id = w.tax_id where w.property_id = ? and w.stay_id = ? order by t.id`, prop.ID, stayID)
	if err != nil {
		return nil, err
	}
	base := fmt.Sprintf("/p/%s/stays/%d/tax-waivers", prop.Code, stayID)
	for i := range waivers {
		waivers[i].RemoveURL = fmt.Sprintf("%s/%d", base, waivers[i].TaxID)
	}
	props := inertia.Props{"discounts": discounts, "taxes": taxes, "taxWaivers": waivers, "taxWaiverUrl": base, "openingBalance": nil}
	if perms.LineTaxes && open {
		opening, inWindow, err := ledger.OpeningBalanceFor(r, prop, stayID)
		if err != nil {
			return nil, err
		}
		if inWindow {
			props["openingBalance"] = map[string]any{"amount": opening.Amount, "legacyNumber": opening.LegacyNumber,
				"url": fmt.Sprintf("/p/%s/stays/%d/opening-balance", prop.Code, stayID)}
		}
	}
	return props, nil
}
