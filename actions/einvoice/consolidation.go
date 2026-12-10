package einvoice

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

type MonthlyResult struct {
	Documents  []models.EInvoiceSubmission
	AboveLimit int
}

func Monthly(ctx context.Context, p *models.Property, actor *models.User, month date.Date) (MonthlyResult, error) {
	local := core.PropertyLocation(ctx, p.ID)
	start := month.In(local)
	if month.IsZero() || start.Day() != 1 || start.AddDate(0, 1, 0).After(date.Now(ctx)) {
		return MonthlyResult{}, ErrMonth
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (MonthlyResult, error) {
		if err := lockPropertyTx(ctx, p.ID); err != nil {
			return MonthlyResult{}, err
		}
		settings, err := submissionSettings(ctx, p)
		if err != nil {
			return MonthlyResult{}, err
		}
		folios, err := monthlyFoliosTx(ctx, p.ID, start, settings.EnabledAt)
		if err != nil {
			return MonthlyResult{}, err
		}
		return prepareMonthlyTx(ctx, p, settings, actor, month, folios)
	})
}

func PreviousMonth(ctx context.Context, propertyID int64) date.Date {
	today := date.Now(ctx).In(core.PropertyLocation(ctx, propertyID))
	return date.Of(time.Date(today.Year(), today.Month()-1, 1, 0, 0, 0, 0, today.Location()))
}

func monthlyFoliosTx(ctx context.Context, propertyID int64, start time.Time, enabledAt *time.Time) ([]models.Folio, error) {
	return db.Select[models.Folio](ctx, `
        select f.* from folios f left join stays s on s.id = f.stay_id and s.property_id = f.property_id
        where f.property_id = ? and f.status = 'closed'
        and (f.event_id is not null or (s.id is not null and not s.test_booking))
        and f.closed_at >= ? and f.closed_at < ? and f.closed_at >= coalesce(?::timestamptz, f.closed_at)
        and not exists (
            select 1 from e_invoice_submissions e
            where e.property_id = f.property_id and e.status in ('preparing','submitted','valid') and (
                e.folio_id = f.id or exists (
                    select 1 from e_invoice_submission_folios m where m.property_id = e.property_id
                    and m.submission_id = e.id and m.folio_id = f.id
                )
            )
        )
        order by f.closed_at, f.id for update of f
    `, propertyID, start, start.AddDate(0, 1, 0), enabledAt)
}

type monthlySale struct {
	ID   int64
	Line saleLine
}

func prepareMonthlyTx(ctx context.Context, p *models.Property, settings models.EInvoiceSetting, actor *models.User,
	month date.Date, folios []models.Folio) (MonthlyResult, error) {
	var result MonthlyResult
	var eligible []monthlySale
	for _, folio := range folios {
		lines, err := saleLines(ctx, p, folio)
		if err != nil {
			return result, err
		}
		net, tax := totals(lines)
		switch total := net.Add(tax); {
		case total.Cmp(numeric.FromInt(10000)) > 0:
			result.AboveLimit++
		case total.Sign() > 0:
			name := "Accommodation "
			if folio.EventID != nil {
				name = "Event "
			}
			eligible = append(eligible, monthlySale{folio.ID, consolidateLine(name+folio.Number, lines)})
		}
	}
	for batch := range slices.Chunk(eligible, 100) {
		document, err := prepareMonthlyBatchTx(ctx, p, settings, actor, month, batch)
		if err != nil {
			return result, err
		}
		result.Documents = append(result.Documents, document)
	}
	return result, nil
}

func prepareMonthlyBatchTx(ctx context.Context, p *models.Property, settings models.EInvoiceSetting, actor *models.User,
	month date.Date, batch []monthlySale) (models.EInvoiceSubmission, error) {
	snap := invoiceSnapshot{Buyer: publicBuyer(), Supplier: supplier(p, settings), Class: "004"}
	for _, sale := range batch {
		snap.Lines = append(snap.Lines, sale.Line)
	}
	v := models.EInvoiceSubmission{Kind: models.EInvoiceMonthly, Month: &month,
		IdempotencyKey: fmt.Sprintf("month:%s:%s", month, core.RandomHexToken(16))}
	row, err := createSubmissionTx(ctx, p, settings, actor, v, invoiceSpec{Kind: v.Kind, Month: &month, Currency: p.Currency}, snap)
	if err != nil {
		return row, err
	}
	for i, sale := range batch {
		if _, err := db.Exec(ctx, `
            insert into e_invoice_submission_folios (property_id, submission_id, folio_id, line_number) values (?, ?, ?, ?)
        `, p.ID, row.ID, sale.ID, i+1); err != nil {
			return row, err
		}
	}
	return row, nil
}
