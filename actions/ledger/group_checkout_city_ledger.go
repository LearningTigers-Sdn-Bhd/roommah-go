package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type GroupMasterSettlementPreview struct {
	Payer    string `json:"payer"`
	Currency string `json:"currency"`
	Warning  string `json:"warning"`
}

func (s *groupCheckOutState) settleMasterTx(ctx context.Context) error {
	if !s.input.SettleMaster {
		return nil
	}
	if s.master == nil {
		return ErrGroupNoMasterFolio
	}
	invoice, err := settleCityLedgerTx(ctx, s.prop, s.actor, *s.master)
	if err != nil {
		return err
	}
	s.result.InvoiceNumber = invoice.Number
	return nil
}

func groupMasterSettlementPreview(ctx context.Context, prop *models.Property, master models.Folio, canSettle bool) (*GroupMasterSettlementPreview, error) {
	if !canSettle || master.PayerCompanyID == nil {
		return nil, nil
	}
	company, err := model.Query[models.Company]().WhereEq("property_id", prop.ID).WhereEq("id", *master.PayerCompanyID).
		WhereEq("status", models.CompanyActive).WhereEq("direct_bill_enabled", true).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	exposure, err := CompanyCreditExposure(ctx, prop.ID, company.ID)
	if err != nil {
		return nil, err
	}
	return &GroupMasterSettlementPreview{
		Payer: company.Name, Currency: prop.Currency,
		Warning: cityLedgerCreditWarning(company.Name, prop.Currency, exposure),
	}, nil
}
