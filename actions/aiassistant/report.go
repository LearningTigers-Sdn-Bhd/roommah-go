package aiassistant

import (
	"context"
	"time"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

type UsagePlaceRow struct {
	Label    string `json:"label"`
	Turns    int64  `json:"turns"`
	SpentUSD string `json:"spentUsd"`
}

type UsageLanguageRow struct {
	Language *string `json:"language"`
	Threads  int64   `json:"threads"`
}

type UsageOutcomeRow struct {
	Outcome models.Badge `json:"outcome"`
	Turns   int64        `json:"turns"`
}

type UsageToolRow struct {
	Label    string `json:"label"`
	Runs     int64  `json:"runs"`
	Failures int64  `json:"failures"`
}

type UsageBookingRow struct {
	ID        int64        `json:"id"`
	Reference string       `json:"reference"`
	Status    models.Badge `json:"status"`
	BookedAt  string       `json:"bookedAt"`
	UnitTotal string       `json:"unitTotal"`
	URL       string       `json:"url"`
}

type UsageReport struct {
	Month           string             `json:"month"`
	ThisMonth       string             `json:"thisMonth"`
	SpentUSD        string             `json:"spentUsd"`
	CapPercent      *int               `json:"capPercent"`
	Turns           int64              `json:"turns"`
	Threads         int64              `json:"threads"`
	Currency        string             `json:"currency"`
	Places          []UsagePlaceRow    `json:"places"`
	Languages       []UsageLanguageRow `json:"languages"`
	Outcomes        []UsageOutcomeRow  `json:"outcomes"`
	Tools           []UsageToolRow     `json:"tools"`
	Bookings        []UsageBookingRow  `json:"bookings"`
	BookedUnitTotal string             `json:"bookedUnitTotal"`
}

type usageTotalsRow struct {
	Turns   int64 `db:"turns"`
	Spent   int64 `db:"spent"`
	Threads int64 `db:"threads"`
}

func BuildUsageReport(ctx context.Context, prop *models.Property, month string) (UsageReport, error) {
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return UsageReport{}, err
	}
	startUTC, endUTC, resolvedMonth, err := MonthBounds(ctx, &setting, month)
	if err != nil {
		return UsageReport{}, err
	}
	_, _, thisMonth, err := MonthBounds(ctx, &setting, "")
	if err != nil {
		return UsageReport{}, err
	}

	totals, err := usageTotals(ctx, prop.ID, startUTC, endUTC)
	if err != nil {
		return UsageReport{}, err
	}
	report := UsageReport{
		Month:      resolvedMonth,
		ThisMonth:  thisMonth,
		SpentUSD:   MicrosToUSD(totals.Spent),
		CapPercent: capPercent(totals.Spent, setting.AIMonthlyCapMicros),
		Turns:      totals.Turns,
		Threads:    totals.Threads,
		Currency:   prop.Currency,
	}
	if err := fillUsageBreakdowns(ctx, prop, startUTC, endUTC, &report); err != nil {
		return UsageReport{}, err
	}
	return report, nil
}

func usageTotals(ctx context.Context, propertyID int64, startUTC, endUTC time.Time) (usageTotalsRow, error) {
	return db.SelectOne[usageTotalsRow](ctx, `
		select count(*) as turns, coalesce(sum(cost_micros), 0) as spent, count(distinct ai_thread_id) as threads
		from ai_turns where property_id = ? and created_at >= ? and created_at < ?
	`, propertyID, startUTC, endUTC)
}

func fillUsageBreakdowns(ctx context.Context, prop *models.Property, startUTC, endUTC time.Time, report *UsageReport) error {
	var err error
	if report.Places, err = usagePlaces(ctx, prop.ID, startUTC, endUTC); err != nil {
		return err
	}
	if report.Languages, err = usageLanguages(ctx, prop.ID, startUTC, endUTC); err != nil {
		return err
	}
	if report.Outcomes, err = usageOutcomes(ctx, prop.ID, startUTC, endUTC); err != nil {
		return err
	}
	if report.Tools, err = usageTools(ctx, prop.ID, startUTC, endUTC); err != nil {
		return err
	}
	bookings, bookedTotal, err := usageBookings(ctx, prop, startUTC, endUTC)
	if err != nil {
		return err
	}
	report.Bookings = bookings
	report.BookedUnitTotal = bookedTotal.Round(2).String()
	return nil
}

func usagePlaces(ctx context.Context, propertyID int64, startUTC, endUTC time.Time) ([]UsagePlaceRow, error) {
	type row struct {
		Place models.AIPlace `db:"place"`
		Turns int64          `db:"turns"`
		Spent int64          `db:"spent"`
	}
	rows, err := db.Select[row](ctx, `
		select thread.place, count(*) as turns, coalesce(sum(turn.cost_micros), 0) as spent
		from ai_turns turn
		join ai_threads thread on thread.property_id = turn.property_id and thread.id = turn.ai_thread_id
		where turn.property_id = ? and turn.created_at >= ? and turn.created_at < ?
		group by thread.place order by turns desc, thread.place asc
	`, propertyID, startUTC, endUTC)
	if err != nil {
		return nil, err
	}
	out := make([]UsagePlaceRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, UsagePlaceRow{Label: r.Place.Label(), Turns: r.Turns, SpentUSD: MicrosToUSD(r.Spent)})
	}
	return out, nil
}

func usageLanguages(ctx context.Context, propertyID int64, startUTC, endUTC time.Time) ([]UsageLanguageRow, error) {
	type row struct {
		Language *string `db:"language"`
		Threads  int64   `db:"threads"`
	}
	rows, err := db.Select[row](ctx, `
		select t.language, count(*) as threads
		from ai_threads t
		where t.property_id = ? and exists (
			select 1 from ai_turns
			where property_id = t.property_id and ai_thread_id = t.id and created_at >= ? and created_at < ?
		)
		group by t.language order by threads desc, t.language asc nulls first
	`, propertyID, startUTC, endUTC)
	if err != nil {
		return nil, err
	}
	out := make([]UsageLanguageRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, UsageLanguageRow{Language: r.Language, Threads: r.Threads})
	}
	return out, nil
}

func usageOutcomes(ctx context.Context, propertyID int64, startUTC, endUTC time.Time) ([]UsageOutcomeRow, error) {
	type row struct {
		Outcome models.AIOutcome `db:"outcome"`
		Turns   int64            `db:"turns"`
	}
	rows, err := db.Select[row](ctx, `
		select outcome, count(*) as turns
		from ai_turns where property_id = ? and created_at >= ? and created_at < ?
		group by outcome
	`, propertyID, startUTC, endUTC)
	if err != nil {
		return nil, err
	}
	counts := make(map[models.AIOutcome]int64, len(rows))
	for _, r := range rows {
		counts[r.Outcome] = r.Turns
	}
	all := models.AllAIOutcomes()
	out := make([]UsageOutcomeRow, 0, len(all))
	for _, outcome := range all {
		out = append(out, UsageOutcomeRow{Outcome: outcome.Badge(), Turns: counts[outcome]})
	}
	return out, nil
}

func usageTools(ctx context.Context, propertyID int64, startUTC, endUTC time.Time) ([]UsageToolRow, error) {
	type row struct {
		Tool     models.AITool `db:"tool"`
		Runs     int64         `db:"runs"`
		Failures int64         `db:"failures"`
	}
	rows, err := db.Select[row](ctx, `
		select tt.tool, count(*) as runs, count(*) filter (where not tt.succeeded) as failures
		from ai_turn_tools tt
		join ai_turns t on t.id = tt.ai_turn_id
		where t.property_id = ? and t.created_at >= ? and t.created_at < ?
		group by tt.tool order by runs desc, tt.tool asc
	`, propertyID, startUTC, endUTC)
	if err != nil {
		return nil, err
	}
	out := make([]UsageToolRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, UsageToolRow{Label: r.Tool.Label(), Runs: r.Runs, Failures: r.Failures})
	}
	return out, nil
}
