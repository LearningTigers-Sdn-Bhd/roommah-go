package ledger

import (
	"context"
	"database/sql"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type CreditExposure struct {
	CompanyID  int64            `json:"-"`
	OpenAR     numeric.Decimal  `json:"openAr"`
	OpenFolios numeric.Decimal  `json:"openFolios"`
	Exposure   numeric.Decimal  `json:"exposure"`
	Limit      *numeric.Decimal `json:"limit"`
	Headroom   *numeric.Decimal `json:"headroom"`
	OverLimit  bool             `json:"overLimit"`
}

func CompanyCreditExposures(ctx context.Context, propertyID int64, companyIDs []int64) (map[int64]CreditExposure, error) {
	exposures := make(map[int64]CreditExposure, len(companyIDs))
	if len(companyIDs) == 0 {
		return exposures, nil
	}
	// Read both ledgers in one snapshot while settlements move debt between them.
	rows, err := db.Select[CreditExposure](ctx, `
		with folio_balances as (
			select f.payer_company_id, greatest(sum(l.amount), 0.00) as balance
			from folios f join folio_lines l on l.folio_id = f.id
			where f.property_id = ? and f.payer_company_id = any(?) and f.status = ?
			group by f.id
		), open_folios as (
			select payer_company_id, sum(balance) as balance from folio_balances group by payer_company_id
		)
		select c.id as company_id, c.credit_limit as limit,
			greatest(ar.balance, 0.00) as open_ar, coalesce(f.balance, 0.00) as open_folios
		from companies c left join open_folios f on f.payer_company_id = c.id
		`+companyArBalanceJoin+` where c.property_id = ? and c.id = any(?)`,
		propertyID, companyIDs, models.FolioOpen, propertyID, companyIDs)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		row.Exposure = row.OpenAR.Add(row.OpenFolios).Round(2)
		if row.Limit != nil {
			row.Headroom = new(row.Limit.Sub(row.Exposure).Round(2))
			row.OverLimit = row.Headroom.Sign() < 0
		}
		exposures[row.CompanyID] = row
	}
	return exposures, nil
}

func CompanyCreditExposure(ctx context.Context, propertyID, companyID int64) (CreditExposure, error) {
	rows, err := CompanyCreditExposures(ctx, propertyID, []int64{companyID})
	if err != nil {
		return CreditExposure{}, err
	}
	row, ok := rows[companyID]
	if !ok {
		return row, sql.ErrNoRows
	}
	return row, nil
}
