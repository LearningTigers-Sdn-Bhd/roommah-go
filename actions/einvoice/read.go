package einvoice

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/integrations/myinvois"
	"app/models"
)

func ByFolio(ctx context.Context, propertyID, folioID int64) (models.EInvoiceSubmission, error) {
	row, err := db.SelectOne[models.EInvoiceSubmission](ctx, `
        select e.* from e_invoice_submissions e
        where e.property_id = ? and e.status in ('preparing','submitted','valid') and (
            e.folio_id = ? or exists (
                select 1 from e_invoice_submission_folios m where m.property_id = e.property_id
                and m.submission_id = e.id and m.folio_id = ?
            )
        )
    `, propertyID, folioID, folioID)
	if db.IsNotFound(err) {
		return models.EInvoiceSubmission{}, nil
	}
	return row, err
}

func Find(ctx context.Context, propertyID, id int64) (models.EInvoiceSubmission, error) {
	return model.Query[models.EInvoiceSubmission]().WhereEq("property_id", propertyID).Find(ctx, id)
}

func VerificationURL(row models.EInvoiceSubmission) string {
	if row.Status != models.EInvoiceValid || row.UUID == nil || row.LongID == nil {
		return ""
	}
	return myinvois.VerificationURL(row.Sandbox, *row.UUID, *row.LongID)
}

type ConsolidatedFolio struct {
	ID         int64  `json:"id"`
	StayID     *int64 `json:"stay_id"`
	EventID    *int64 `json:"event_id"`
	Number     string `json:"number"`
	LineNumber int    `json:"line_number"`
	Amount     string `json:"amount"`
	Tax        string `json:"tax"`
	Total      string `json:"total"`
}

func ConsolidatedFolios(ctx context.Context, row models.EInvoiceSubmission) ([]ConsolidatedFolio, error) {
	if row.Kind != models.EInvoiceMonthly {
		return nil, nil
	}
	folios, err := db.Select[ConsolidatedFolio](ctx, `
        select f.id, f.stay_id, f.event_id, f.number, m.line_number
        from e_invoice_submission_folios m join folios f on f.id = m.folio_id and f.property_id = m.property_id
        where m.property_id = ? and m.submission_id = ? order by m.line_number
    `, row.PropertyID, row.ID)
	if err != nil {
		return nil, err
	}
	snapshot, err := getSnapshot(ctx, row)
	if err != nil {
		return nil, err
	}
	for i, f := range folios {
		if f.LineNumber > 0 && f.LineNumber <= len(snapshot.Lines) {
			net, tax := totals(snapshot.Lines[f.LineNumber-1 : f.LineNumber])
			folios[i].Amount, folios[i].Tax, folios[i].Total = net.String(), tax.String(), net.Add(tax).String()
		}
	}
	return folios, nil
}
