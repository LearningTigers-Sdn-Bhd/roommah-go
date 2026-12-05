package accounting

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/integrations/bukku"
	"app/models"
)

func Reference(p *models.Property, day date.Date) string {
	return "RM-" + p.Code + "-" + day.String()
}

func BuildJournal(ctx context.Context, p *models.Property, day date.Date, guestAccount string) (bukku.Journal, error) {
	journal := bukku.Journal{Date: day, Currency: p.Currency, Reference: Reference(p, day)}
	postings, err := ledger.AccountingPostings(ctx, p.ID, day)
	if err != nil {
		return journal, err
	}
	var imbalance numeric.Decimal
	var missing []string
	for _, entry := range postings {
		if entry.AccountCode == nil || strings.TrimSpace(*entry.AccountCode) == "" {
			missing = append(missing, entry.Code)
			continue
		}
		journal.Lines = append(journal.Lines, journalLine(*entry.AccountCode, entry.Code+" · "+entry.Name, entry.Amount))
		imbalance = imbalance.Add(entry.Amount)
	}
	if len(missing) > 0 {
		return journal, fmt.Errorf("%w Missing mappings: %s.", ErrMapping, strings.Join(missing, ", "))
	}
	if !imbalance.IsZero() {
		if guestAccount == "" {
			return journal, ErrConnection
		}
		journal.Lines = append(journal.Lines, journalLine(guestAccount, "Guest ledger", imbalance.Neg()))
	}
	return journal, nil
}

func journalLine(account, description string, amount numeric.Decimal) bukku.Line {
	line := bukku.Line{AccountCode: account, Description: description}
	if amount.Sign() > 0 {
		line.Credit = amount
	} else {
		line.Debit = amount.Neg()
	}
	return line
}
