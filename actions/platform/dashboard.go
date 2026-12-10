package platform

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type DashboardTodo struct {
	Label string `json:"label"`
	Href  string `json:"href"`
	Count int    `json:"count"`
}

type DashboardProperty struct {
	Code      string                `json:"code"`
	Name      string                `json:"name"`
	Status    models.PropertyStatus `json:"status"`
	ChangedAt time.Time             `json:"changed_at"`
}

type DashboardStatus struct {
	Status models.PropertyStatus `json:"status"`
	Count  int                   `json:"count"`
}

func DashboardProperties(ctx context.Context) ([]DashboardStatus, []DashboardProperty, error) {
	statuses, err := db.Select[DashboardStatus](ctx, "select status,count(*) from properties group by status order by status")
	if err != nil {
		return nil, nil, err
	}
	recent, err := db.Select[DashboardProperty](ctx, `
		select code,name,status,greatest(created_at,went_live_at) changed_at from properties
		order by changed_at desc,id desc limit 5
	`)
	return statuses, recent, err
}

func DashboardTasks(ctx context.Context) ([]DashboardTodo, error) {
	now := date.Now(ctx)
	cutoff := now.AddDate(0, 0, -14)
	loc := time.FixedZone("MYT", 8*60*60)
	return db.Select[DashboardTodo](ctx, `
		select * from (
			select 'Waiting for approval' label,'/admin/properties?status=pending_approval' href,count(*) from properties where status='pending_approval'
			union all select 'New enquiries','/admin/enquiries?status=new',count(*) from contact_enquiries where status='new'
			union all select 'Night audit behind','/admin/properties?status=live',count(distinct p.id)
				from properties p join property_settings ps on ps.property_id=p.id
				join business_dates b on b.property_id=p.id and b.status='open'
				where p.status='live' and b.date < ((?::timestamptz at time zone ps.time_zone)::date - 1)
			union all select 'Channel errors','/admin/properties?status=live',count(distinct p.id)
				from properties p join channel_properties cp on cp.property_id=p.id
				left join channel_connections cc on cc.property_id=p.id
				where p.status='live' and (cp.status='error' or cc.status='error')
			union all select 'No new bookings','/admin/properties?status=live',count(*) from properties p
				where p.status='live' and p.went_live_at <= ? and not exists
				(select 1 from stays s where s.property_id=p.id and s.created_at >= ?)
			union all select 'Stuck in onboarding','/admin/onboarding',count(*) from properties
				where status='onboarding' and coalesce(onboarding_last_activity_at,created_at) <= ?
			union all select 'Failed emails','/admin/properties',count(*) from mail_logs
				where status in ('failed','bounced','complained','suppressed') and created_at >= ?
			union all select 'Sign-in lockouts','/admin/sign-in-log?result=locked_out',count(*) from sign_in_events
				where result='locked_out' and occurred_at >= ?
		) tasks where count > 0
	`, now, cutoff, cutoff, cutoff, now.AddDate(0, 0, -7), date.StartOfDay(now.In(loc)).AddDate(0, 0, -1))
}
