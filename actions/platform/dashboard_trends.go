package platform

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type GrowthMonth struct {
	Month   string `json:"month"`
	Signups int    `json:"signups"`
	Live    int    `json:"live"`
}

type CommissionMonth struct {
	Month    string                   `json:"month"`
	Currency string                   `json:"currency"`
	Service  models.CommissionService `json:"service"`
	Total    string                   `json:"total"`
}

type NextPayout struct {
	Currency string    `json:"currency"`
	DueOn    date.Date `json:"due_on"`
	Amount   string    `json:"amount"`
}

func DashboardTrends(ctx context.Context) ([]GrowthMonth, []CommissionMonth, []NextPayout, error) {
	loc := time.FixedZone("MYT", 8*60*60)
	start := date.FirstOfMonth(date.Now(ctx).In(loc)).AddDate(0, -5, 0)
	growth, err := db.Select[GrowthMonth](ctx, `
		with months as (select generate_series(?::timestamptz at time zone 'Asia/Kuala_Lumpur',
			(?::timestamptz at time zone 'Asia/Kuala_Lumpur') + interval '5 months', interval '1 month') m)
		select to_char(m,'YYYY-MM') as "month",
			(select count(*) from properties where created_at >= m at time zone 'Asia/Kuala_Lumpur'
				and created_at < (m + interval '1 month') at time zone 'Asia/Kuala_Lumpur') signups,
			(select count(*) from properties where went_live_at >= m at time zone 'Asia/Kuala_Lumpur'
				and went_live_at < (m + interval '1 month') at time zone 'Asia/Kuala_Lumpur') live
		from months order by m
	`, start, start)
	if err != nil {
		return nil, nil, nil, err
	}
	commissions, err := db.Select[CommissionMonth](ctx, `
		select to_char(e.created_at at time zone 'Asia/Kuala_Lumpur','YYYY-MM') as "month",
			p.currency,e.service,(-sum(e.amount))::text total
		from commission_entries e join properties p on p.id=e.property_id
		where e.kind='commission' and e.service is not null and e.created_at >= ?
		group by 1,2,3 order by 1,2,3
	`, start)
	if err != nil {
		return nil, nil, nil, err
	}
	payouts, err := db.Select[NextPayout](ctx, `
		select p.currency,v.due_on,sum(v.amount)::text amount
		from payout_vouchers v join properties p on p.id=v.property_id
		where v.status in ('draft','approved') and v.due_on=
			(select min(due_on) from payout_vouchers where status in ('draft','approved'))
		group by p.currency,v.due_on order by p.currency
	`)
	return growth, commissions, payouts, err
}
