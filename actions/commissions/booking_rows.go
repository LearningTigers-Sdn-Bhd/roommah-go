package commissions

import (
	"context"
	"encoding/csv"
	"io"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

type BookingFilter struct {
	Property string `json:"property"`
	From     string `json:"from"`
	To       string `json:"to"`
	Service  string `json:"service"`
}

type BookingRow struct {
	PropertyCode  string          `json:"property_code"`
	Reference     string          `json:"reference"`
	BookingHoldID *int64          `json:"booking_hold_id"`
	StayID        *int64          `json:"stay_id"`
	Collected     numeric.Decimal `json:"collected"`
	Refunded      numeric.Decimal `json:"refunded"`
	Fees          numeric.Decimal `json:"fees"`
	BookingFee    numeric.Decimal `json:"booking_fee"`
	ChannelFee    numeric.Decimal `json:"channel_fee"`
	Total         numeric.Decimal `json:"total"`
	Outstanding   numeric.Decimal `json:"outstanding"`
}

func BookingRows(ctx context.Context, filter BookingFilter, limit, offset int) ([]BookingRow, error) {
	return db.Select[BookingRow](ctx, `
        select p.code property_code, coalesce(s.reference, bs.reference, '') reference,
        e.booking_hold_id, e.stay_id,
        coalesce(sum(e.amount) filter (where e.kind = 'collected'), 0) collected,
        coalesce(sum(e.amount) filter (where e.kind = 'refunded'), 0) refunded,
        coalesce(sum(e.amount) filter (where e.kind = 'refund_fee'), 0) fees,
        coalesce(sum(e.amount) filter (where e.service = 'booking_engine'), 0) booking_fee,
        coalesce(sum(e.amount) filter (where e.service = 'channel_manager'), 0) channel_fee,
        sum(e.amount) total,
        coalesce(sum(e.amount) filter (where v.status is distinct from 'paid'), 0) outstanding
        from commission_entries e join properties p on p.id = e.property_id
        left join booking_holds h on h.id = e.booking_hold_id and h.property_id = e.property_id
        left join stays bs on bs.id = h.stay_id and bs.property_id = e.property_id
        left join stays s on s.id = e.stay_id and s.property_id = e.property_id
        left join payout_vouchers v on v.id = e.payout_voucher_id and v.property_id = e.property_id
        where (e.booking_hold_id is not null or e.stay_id is not null)
        and (? = '' or p.code = ?) and (nullif(?, '')::date is null or e.due_date >= ?::date)
        and (nullif(?, '')::date is null or e.due_date <= ?::date)
        and (? = '' or (e.booking_hold_id is not null and ? = 'booking_engine') or e.service = ?)
        group by p.code, s.reference, bs.reference, e.booking_hold_id, e.stay_id
        order by max(e.due_date) desc, p.code, e.booking_hold_id, e.stay_id
        limit ? offset ?
    `, filter.Property, filter.Property, filter.From, optionalDate(filter.From),
		filter.To, optionalDate(filter.To), filter.Service, filter.Service, filter.Service, limit, offset)
}

func optionalDate(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func (f BookingFilter) Valid() bool {
	for _, value := range []string{f.From, f.To} {
		if value != "" {
			if _, err := date.Parse(value); err != nil {
				return false
			}
		}
	}
	return f.From == "" || f.To == "" || f.From <= f.To
}

func ExportBookingRows(ctx context.Context, filter BookingFilter, admin bool, w io.Writer) error {
	columns := []string{"Booking", "Collected", "Refunds", "Refund fees", "Booking engine commission", "Channel commission", "Net", "Outstanding"}
	if admin {
		columns = append([]string{"Property"}, columns...)
	}
	writer := csv.NewWriter(w)
	if err := writer.Write(columns); err != nil {
		return err
	}
	const chunk = 500
	for offset := 0; ; offset += chunk {
		rows, err := BookingRows(ctx, filter, chunk, offset)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if err := writer.Write(row.csv(admin)); err != nil {
				return err
			}
		}
		if len(rows) < chunk {
			writer.Flush()
			return writer.Error()
		}
	}
}

func (row BookingRow) csv(admin bool) []string {
	ref := row.Reference
	if ref == "" && row.BookingHoldID != nil {
		ref = strconv.FormatInt(*row.BookingHoldID, 10)
	}
	if ref != "" && strings.ContainsRune("=+-@\t\r\n", rune(ref[0])) {
		ref = "'" + ref
	}
	out := []string{ref, row.Collected.String(), row.Refunded.String(), row.Fees.String(), row.BookingFee.String(),
		row.ChannelFee.String(), row.Total.String(), row.Outstanding.String()}
	if admin {
		out = append([]string{row.PropertyCode}, out...)
	}
	return out
}
