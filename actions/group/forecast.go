package group

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/actions/reports"
)

func MonthForecast(ctx context.Context, p PropertyAccess, first date.Date, months int) ([]reports.RoomDay, error) {
	if months < 1 || months > 24 {
		return nil, reports.ErrReportRangeTooBig
	}
	version, err := forecastVersion(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	first = core.MonthStart(first)
	keys := make([]string, months)
	for i := range months {
		keys[i] = fmt.Sprintf("forecast-month:%d:%s:%s:%s", p.ID, p.BusinessDate, version, first.AddMonths(i))
	}
	cached, err := cache.Many[[]reports.RoomDay](ctx, keys...)
	if err != nil {
		cached = map[string][]reports.RoomDay{}
	}
	var results []reports.RoomDay
	for i := 0; i < months; {
		if days, ok := cached[keys[i]]; ok {
			results = append(results, days...)
			i++
			continue
		}
		last := i + 1
		for last < months {
			if _, ok := cached[keys[last]]; ok {
				break
			}
			last++
		}
		days, err := cacheForecastMonths(ctx, p, first, i, last, keys)
		if err != nil {
			return nil, err
		}
		results = append(results, days...)
		i = last
	}
	return results, nil
}

func cacheForecastMonths(ctx context.Context, p PropertyAccess, first date.Date, i, last int, keys []string) ([]reports.RoomDay, error) {
	property := p.Property()
	rows, err := reports.RoomDays(ctx, &property, reports.Filters{From: first.AddMonths(i), To: first.AddMonths(last).AddDays(-1)}, true)
	if err != nil {
		return nil, err
	}
	byMonth := make(map[date.Date][]reports.RoomDay)
	for _, day := range rows {
		month := core.MonthStart(day.Day)
		byMonth[month] = append(byMonth[month], day)
	}
	for j := i; j < last; j++ {
		_ = cache.Put(ctx, keys[j], byMonth[first.AddMonths(j)], 30*time.Minute)
	}
	return rows, nil
}

func forecastVersion(ctx context.Context, id int64) (string, error) {
	return db.SelectOne[string](ctx, `
		with scope as(select ?::bigint id)
		select md5(concat_ws('|',
			(select concat(count(*),':',max(updated_at)) from stays s where property_id=p.id),
			(select concat(count(*),':',max(updated_at)) from units where property_id=p.id),
			(select concat(count(*),':',max(updated_at)) from unit_blocks where property_id=p.id),
			(select concat(count(*),':',max(updated_at)) from taxes where property_id=p.id),
			(select concat(count(*),':',max(updated_at)) from rate_plans where property_id=p.id),
			(select concat(count(*),':',max(updated_at)) from daily_statistics where property_id=p.id),
			(select concat(count(*),':',coalesce(max(l.id),0)) from folio_lines l join folios f on f.id=l.folio_id where f.property_id=p.id),
			(select concat(count(*),':',max(updated_at)) from folios where property_id=p.id),
			(select concat(count(*),':',coalesce(sum(n.amount),0),coalesce(max(n.id),0))
				from stay_nights n join stays s on s.id=n.stay_id where s.property_id=p.id),
			(select concat(count(*),':',max(updated_at)) from booking_holds where property_id=p.id)
		)) from scope p
	`, id)
}
