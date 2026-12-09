package reports

import (
	"cmp"
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type PerformanceMixRow struct {
	Key       string               `json:"key"`
	Name      string               `json:"name"`
	Nights    int                  `json:"nights"`
	Share     int                  `json:"share"`
	Amount    numeric.Decimal      `json:"amount"`
	Companies []PerformanceCompany `json:"companies"`
}

type PerformanceCompany struct {
	ID     int64  `json:"id" db:"company_id"`
	Name   string `json:"name" db:"company_name"`
	Nights int    `json:"nights" db:"nights"`
}

type PerformanceChannels struct {
	Nights   int                 `json:"nights"`
	Amount   numeric.Decimal     `json:"amount"`
	BySource []PerformanceMixRow `json:"bySource"`
	ByType   []PerformanceMixRow `json:"byType"`
}

type performanceChannelRow struct {
	SourceKey  string                   `db:"source_key"`
	SourceName string                   `db:"source_name"`
	SourceType models.BookingSourceType `db:"source_type"`
	CompanyID  int64                    `db:"company_id"`
	Company    string                   `db:"company_name"`
	Nights     int                      `db:"nights"`
	Amount     numeric.Decimal          `db:"amount"`
}

type performanceMixGroup struct {
	PerformanceMixRow
	companies map[int64]PerformanceCompany
}

func performanceChannels(ctx context.Context, prop *models.Property, period PerformancePeriod) (PerformanceChannels, error) {
	rows, err := db.Select[performanceChannelRow](ctx, performanceChannelsQuery, period.From, period.To, prop.ID)
	if err != nil {
		return PerformanceChannels{}, err
	}
	sources := map[string]*performanceMixGroup{}
	types := map[string]*performanceMixGroup{}
	var out PerformanceChannels
	for _, row := range rows {
		out.Nights += row.Nights
		out.Amount = out.Amount.Add(row.Amount)
		addPerformanceMix(sources, row.SourceKey, row.SourceName, row)
		addPerformanceMix(types, string(row.SourceType), row.SourceType.Label(), row)
	}
	out.BySource = sortPerformanceMix(sources, out.Nights)
	out.ByType = sortPerformanceMix(types, out.Nights)
	return out, nil
}

const performanceChannelsQuery = `
	select coalesce(b.id::text, 'direct') as source_key, coalesce(b.name, 'Direct') as source_name,
		coalesce(b.type, 'direct') as source_type, coalesce(c.id, 0) as company_id,
		coalesce(c.name, '') as company_name, count(*) as nights, sum(n.amount) as amount
	from stays s join stay_nights n on n.stay_id = s.id and n.date between ? and ?
	left join stay_groups g on g.id = s.stay_group_id and g.property_id = s.property_id
	left join booking_sources b on b.id = coalesce(s.booking_source_id, g.booking_source_id) and b.property_id = s.property_id
	left join companies c on b.type = 'company' and c.property_id = s.property_id and c.id = coalesce(g.company_id,
		(select f.payer_company_id from folios f where f.stay_id = s.id and f.property_id = s.property_id
			and f.payer_company_id is not null and f.status <> 'voided' order by f.id limit 1))
	where s.property_id = ? and not s.test_booking and s.stay_type = 'overnight'
		and s.status in ('confirmed', 'checked_in', 'checked_out')
	group by 1, 2, 3, 4, 5
`

func addPerformanceMix(target map[string]*performanceMixGroup, key, label string, row performanceChannelRow) {
	total := target[key]
	if total == nil {
		total = &performanceMixGroup{
			PerformanceMixRow: PerformanceMixRow{Key: key, Name: label},
			companies:         map[int64]PerformanceCompany{},
		}
		target[key] = total
	}
	total.Nights += row.Nights
	total.Amount = total.Amount.Add(row.Amount)
	if row.CompanyID > 0 {
		company := total.companies[row.CompanyID]
		company.ID, company.Name = row.CompanyID, row.Company
		company.Nights += row.Nights
		total.companies[row.CompanyID] = company
	}
}

func sortPerformanceMix(groups map[string]*performanceMixGroup, nights int) []PerformanceMixRow {
	rows := make([]PerformanceMixRow, 0, len(groups))
	for _, group := range groups {
		for _, company := range group.companies {
			group.Companies = append(group.Companies, company)
		}
		slices.SortFunc(group.Companies, func(a, b PerformanceCompany) int {
			return cmp.Or(cmp.Compare(b.Nights, a.Nights), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
		})
		rows = append(rows, group.PerformanceMixRow)
	}
	slices.SortFunc(rows, func(a, b PerformanceMixRow) int {
		return cmp.Or(cmp.Compare(b.Nights, a.Nights), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Key, b.Key))
	})
	counts := make([]int, len(rows))
	for i := range rows {
		counts[i] = rows[i].Nights
	}
	for i, share := range performanceShares(counts, nights) {
		rows[i].Share = share
	}
	return rows
}

func performanceShares(counts []int, total int) []int {
	shares := make([]int, len(counts))
	if total == 0 {
		return shares
	}
	remainders := make([]int, len(counts))
	left := 100
	for i, n := range counts {
		shares[i] = n * 100 / total
		remainders[i] = i
		left -= shares[i]
	}
	slices.SortStableFunc(remainders, func(a, b int) int {
		return cmp.Compare(counts[b]*100%total, counts[a]*100%total)
	})
	for _, i := range remainders[:left] {
		shares[i]++
	}
	return shares
}
