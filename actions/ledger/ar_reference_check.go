package ledger

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
)

type arReferenceMatch struct {
	Folio   *string
	Receipt string
	OnDate  string
	Matches int
}

func ArPaymentReferenceWarning(ctx context.Context, propertyID, companyID int64, reference string) (string, error) {
	reference = strings.TrimSpace(reference)
	if reference == "" {
		return "", nil
	}
	match, err := db.SelectOne[arReferenceMatch](ctx, `with matches as (
		select f.number as folio, coalesce(p.receipt_number, '—') as receipt, l.posting_date as on_date, p.id, 0 as source
		from payments p join folios f on f.property_id = p.property_id and f.id = p.folio_id
		join folio_lines l on l.folio_id = f.id and l.id = p.folio_line_id
		left join stays s on s.property_id = f.property_id and s.id = f.stay_id
		left join stay_groups g on g.property_id = f.property_id
			and g.id = coalesce(f.master_stay_group_id, f.third_party_stay_group_id, s.stay_group_id)
		where p.property_id = ? and (f.payer_company_id = ? or g.company_id = ?)
			and p.status = 'completed' and p.refund_of_id is null and not p.voided
			and lower(btrim(p.reference)) = lower(?)
		union all
		select null, coalesce(receipt_number, reference), received_on, id, 1
		from ar_payments where property_id = ? and company_id = ? and voided_at is null
			and lower(btrim(reference)) = lower(?)
	)
	select folio, receipt, to_char(on_date, 'DD Mon') as on_date, count(*) over () as matches from matches
	order by matches.on_date, source, id limit 1`, propertyID, companyID, companyID, reference, propertyID, companyID, reference)
	if db.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	where := "as AR payment " + match.Receipt
	if match.Folio != nil {
		where = fmt.Sprintf("on folio %s (receipt %s)", *match.Folio, match.Receipt)
	}
	warning := fmt.Sprintf("Reference %s was already recorded %s on %s", reference, where, match.OnDate)
	if match.Matches > 1 {
		warning += fmt.Sprintf(", and %d more", match.Matches-1)
	}
	return warning + ". Check it is not the same money before you record it.", nil
}
