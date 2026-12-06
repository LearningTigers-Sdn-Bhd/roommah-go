package group

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type ReservationFilters struct {
	From   *date.Date
	To     *date.Date
	Status string
	Search string
}

type Reservation struct {
	ID           int64             `json:"id"`
	PropertyCode string            `json:"propertyCode"`
	PropertyName string            `json:"propertyName"`
	Currency     string            `json:"currency"`
	Reference    string            `json:"reference"`
	Guest        string            `json:"guest"`
	Arrival      date.Date         `json:"arrival"`
	Departure    date.Date         `json:"departure"`
	Unit         string            `json:"unit"`
	Guests       int               `json:"guests"`
	Status       models.StayStatus `json:"status"`
	Source       string            `json:"source"`
	RoomTotal    numeric.Decimal   `json:"roomTotal"`
	Balance      numeric.Decimal   `json:"balance"`
}

type ReservationDetail struct {
	Reservation
	Email    string          `json:"email,omitempty"`
	Phone    string          `json:"phone,omitempty"`
	Notes    string          `json:"notes,omitempty"`
	BookedAt string          `json:"bookedAt"`
	Paid     numeric.Decimal `json:"paid"`
}

func Reservations(ctx context.Context, properties []PropertyAccess, f ReservationFilters, limit, offset int) ([]Reservation, error) {
	if len(properties) == 0 {
		return []Reservation{}, nil
	}
	ids, guests := reservationProperties(properties)
	return db.Select[Reservation](ctx, `
		with picked as (
			select s.*,p.name as property_name,p.code as property_code,p.currency,
				case when p.id=any(?::bigint[]) then g.name else '' end as guest
			from stays s join properties p on p.id=s.property_id
			join guests g on g.id=s.guest_id and g.property_id=s.property_id
			where p.id=any(?::bigint[]) and not s.test_booking
				and (?::date is null or s.departure_date>?::date)
				and (?::date is null or s.arrival_date<=?::date)
				and (?='' or s.status=?)
				and (?='' or strpos(lower(concat_ws(' ',s.reference,s.short_code,s.external_reference,
					case when p.id=any(?::bigint[]) then concat_ws(' ',g.name,g.email,g.phone) else '' end)), lower(?))>0)
			order by p.name,s.arrival_date,s.id limit ? offset ?
		), totals as (
			select s.id,sum(n.amount) as room_total from picked s join stay_nights n on n.stay_id=s.id group by s.id
		), balances as (
			select s.id,sum(l.amount) as balance
			from picked s join folios f on f.stay_id=s.id and f.property_id=s.property_id and f.status<>'voided'
			join folio_lines l on l.folio_id=f.id group by s.id
		)
		select s.id,s.property_code,s.property_name,s.currency,s.reference,s.guest,s.arrival_date as arrival,s.departure_date as departure,
			coalesce(u.name,'Unassigned') as unit, s.adults+s.children as guests,s.status,coalesce(b.name,'') as source,
			coalesce(t.room_total,0) as room_total,coalesce(x.balance,0) as balance
		from picked s left join units u on u.id=s.unit_id and u.property_id=s.property_id
		left join booking_sources b on b.id=s.booking_source_id and b.property_id=s.property_id
		left join totals t on t.id=s.id left join balances x on x.id=s.id order by s.property_name,s.arrival_date,s.id
	`, guests, ids, f.From, f.From, f.To, f.To, f.Status, f.Status, f.Search, guests, strings.TrimSpace(f.Search), limit, offset)
}

func reservationProperties(properties []PropertyAccess) ([]int64, []int64) {
	ids, guests := make([]int64, 0, len(properties)), make([]int64, 0, len(properties))
	for _, p := range properties {
		ids = append(ids, p.ID)
		if p.Guests {
			guests = append(guests, p.ID)
		}
	}
	return ids, guests
}

func Peek(ctx context.Context, p PropertyAccess, id int64) (ReservationDetail, error) {
	if !p.Reservations {
		return ReservationDetail{}, ErrNotFound
	}
	return db.SelectOne[ReservationDetail](ctx, `
		select s.id,p.code as property_code,p.name as property_name,p.currency,s.reference,
			case when scopes.guests then g.name else '' end as guest,
			case when scopes.guests then coalesce(g.email,'') else '' end as email,
			case when scopes.guests then coalesce(g.phone,'') else '' end as phone,
			case when scopes.guests then coalesce(s.notes,'') else '' end as notes,
			s.created_at::date::text as booked_at,s.arrival_date as arrival,s.departure_date as departure,
			coalesce(u.name,'Unassigned') as unit,s.adults+s.children as guests,s.status,coalesce(b.name,'') as source,
			coalesce(t.room_total,0) as room_total,coalesce(x.balance,0) as balance,coalesce(x.paid,0) as paid
		from stays s join properties p on p.id=s.property_id
		cross join (select ?::boolean as guests) scopes
		join guests g on g.id=s.guest_id and g.property_id=s.property_id
		left join units u on u.id=s.unit_id and u.property_id=s.property_id
		left join booking_sources b on b.id=s.booking_source_id and b.property_id=s.property_id
		left join lateral (select sum(amount) as room_total from stay_nights where stay_id=s.id) t on true
		left join lateral (select sum(l.amount) as balance,-sum(l.amount) filter(where l.kind in ('payment','refund')) as paid
			from folios f join folio_lines l on l.folio_id=f.id
			where f.property_id=s.property_id and f.stay_id=s.id and f.status<>'voided') x on true
		where s.property_id=? and s.id=? and not s.test_booking
	`, p.Guests, p.ID, id)
}
