package reports

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type PerformancePreset string

const (
	PerformanceWeek       PerformancePreset = "7d"
	PerformanceThirtyDays PerformancePreset = "30d"
	PerformanceMonth      PerformancePreset = "month"
	PerformanceLastMonth  PerformancePreset = "last-month"
	PerformanceYear       PerformancePreset = "12m"
)

type PerformancePeriod struct {
	Presets      []models.EnumOption `json:"presets"`
	Preset       PerformancePreset   `json:"preset"`
	Month        string              `json:"month"`
	FirstMonth   string              `json:"firstMonth"`
	LastMonth    string              `json:"lastMonth"`
	From         date.Date           `json:"from"`
	To           date.Date           `json:"to"`
	PreviousFrom date.Date           `json:"previousFrom"`
	PreviousTo   date.Date           `json:"previousTo"`
}

func performancePeriod(ctx context.Context, prop *models.Property, preset PerformancePreset, month string) (PerformancePeriod, error) {
	earliest, err := db.SelectOne[*date.Date](ctx, `
		select least(
			(select min(business_date) from daily_statistics where property_id = ? and business_date < ?),
			(select min(n.date) from stay_nights n join stays s on s.id = n.stay_id
				where s.property_id = ? and not s.test_booking and s.status in ('confirmed', 'checked_in', 'checked_out'))
		)
	`, prop.ID, prop.BusinessDate, prop.ID)
	if err != nil {
		return PerformancePeriod{}, err
	}
	return resolvePerformancePeriod(prop.BusinessDate, earliest, preset, month), nil
}

func resolvePerformancePeriod(today date.Date, earliest *date.Date, preset PerformancePreset, month string) PerformancePeriod {
	currentMonth := startOfPerformanceMonth(today)
	period := PerformancePeriod{To: today, Preset: preset, Presets: performancePresets()}
	if earliest != nil && earliest.Before(currentMonth) {
		period.FirstMonth = earliest.Format("2006-01")
		period.LastMonth = currentMonth.AddMonths(-1).Format("2006-01")
	}
	picked, pickErr := date.Parse(month + "-01")
	if pickErr == nil && period.FirstMonth != "" && month >= period.FirstMonth && month <= period.LastMonth {
		period.Preset, period.Month = "", month
		period.setWholeMonth(picked)
		return period
	}
	period.setPreset(today, currentMonth)
	return period
}

func performancePresets() []models.EnumOption {
	return []models.EnumOption{
		{Value: string(PerformanceWeek), Label: "Last 7 days"},
		{Value: string(PerformanceThirtyDays), Label: "Last 30 days"},
		{Value: string(PerformanceMonth), Label: "This month"},
		{Value: string(PerformanceLastMonth), Label: "Last month"},
		{Value: string(PerformanceYear), Label: "12 months"},
	}
}

func (period *PerformancePeriod) setPreset(today, currentMonth date.Date) {
	switch period.Preset {
	case PerformanceWeek, PerformanceThirtyDays:
		days := 7
		if period.Preset == PerformanceThirtyDays {
			days = 30
		}
		period.From = today.AddDays(1 - days)
		period.PreviousFrom = period.From.AddDays(-days)
		period.PreviousTo = period.From.AddDays(-1)
	case PerformanceLastMonth:
		period.setWholeMonth(currentMonth.AddMonths(-1))
	case PerformanceYear:
		period.From = currentMonth.AddMonths(-11)
		period.PreviousFrom = period.From.AddYears(-1)
		period.PreviousTo = today.AddYears(-1)
	default:
		period.Preset = PerformanceMonth
		period.From = currentMonth
		period.PreviousFrom = currentMonth.AddMonths(-1)
		period.PreviousTo = today.AddMonths(-1)
	}
}

func (p *PerformancePeriod) setWholeMonth(month date.Date) {
	p.From, p.To = month, month.AddMonths(1).AddDays(-1)
	p.PreviousFrom, p.PreviousTo = month.AddMonths(-1), month.AddDays(-1)
}

func startOfPerformanceMonth(d date.Date) date.Date {
	d.Day = 1
	return d
}
