package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type PortalPropertyCard struct {
	LinkID         int64                    `json:"link_id"`
	Code           string                   `json:"code"`
	Name           string                   `json:"name"`
	Company        string                   `json:"company"`
	Currency       string                   `json:"currency"`
	LinkStatus     models.CompanyUserStatus `json:"-"`
	PropertyStatus models.PropertyStatus    `json:"-"`
	Live           bool                     `json:"live"`
	Unavailable    string                   `json:"unavailable"`
	Arrivals       int                      `json:"arrivals"`
	Balance        numeric.Decimal          `json:"balance"`
}

func PortalPropertyCards(ctx context.Context, userID int64) ([]PortalPropertyCard, error) {
	cards, err := db.Select[PortalPropertyCard](ctx, `
		select l.id as link_id, l.status as link_status, p.code, p.name, p.status as property_status,
			c.name as company, p.currency, p.status = 'live' as live,
			coalesce(balance.total, 0.00) as balance,
			(select count(*) from stays s join stay_groups g on g.property_id = s.property_id and g.id = s.stay_group_id
			 where l.status = 'active' and p.status = 'live' and s.property_id = p.id
			 and g.company_id = c.id and s.status = 'confirmed'
			 and s.arrival_date between p.business_date and p.business_date + 6) as arrivals
		from company_users l join properties p on p.id = l.property_id
		join companies c on c.property_id = l.property_id and c.id = l.company_id
		left join lateral (select sum(greatest(`+arInvoiceBalanceExpression+`, 0.00)) as total
			from ar_invoices a `+arInvoiceBalanceJoins+`
			where a.property_id = p.id and a.company_id = c.id and a.type = 'invoice' and a.status = 'open'
				and l.status = 'active' and p.status = 'live') balance on true
		where l.user_id = ? and l.status in ('pending', 'active') order by p.name, p.id`, userID)
	for i := range cards {
		switch cards[i].PropertyStatus {
		case models.PropertyLive:
		case models.PropertySuspended:
			cards[i].Unavailable = "Suspended"
		default:
			cards[i].Unavailable = "Not open yet"
		}
	}
	return cards, err
}
