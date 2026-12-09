package aiassistant

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"

	"app/models"
)

type ContactSummary struct {
	ID             int64            `json:"id"`
	Channel        models.AIChannel `json:"channel"`
	Name           *string          `json:"name"`
	Phone          string           `json:"phone"`
	PhoneEncrypted *string          `json:"-"`
	GuestID        *int64           `json:"guestId"`
	Archived       bool             `json:"archived"`
	FirstSeenAt    time.Time        `json:"firstSeenAt"`
	LastSeenAt     time.Time        `json:"lastSeenAt"`
	Threads        int              `json:"threads"`
	Handovers      int              `json:"handovers"`
}

type ContactFilters struct {
	NameOrPhone string
	Channel     models.AIChannel
	From        *time.Time
	Until       *time.Time
	Offset      int
}

const contactSummaryColumns = `
	c.id, c.channel, coalesce(g.name, c.name) as name, c.phone_encrypted, c.guest_id,
	(g.anonymized_at is not null) as archived, c.first_seen_at, c.last_seen_at,
	(select count(*) from ai_threads t where t.property_id = c.property_id and t.ai_contact_id = c.id) as threads,
	(select count(*) from ai_threads t where t.property_id = c.property_id and t.ai_contact_id = c.id and t.escalated_at is not null) as handovers
`

func ListContacts(ctx context.Context, propertyID int64, f ContactFilters) ([]ContactSummary, error) {
	const batchSize = 100
	out := make([]ContactSummary, 0, InboxPageSize+1)
	search := strings.ToLower(strings.TrimSpace(f.NameOrPhone))
	digits := phoneDigits(search)
	skip := f.Offset
	offset := 0
	if search == "" {
		skip, offset = 0, f.Offset
	}
	for ; len(out) <= InboxPageSize; offset += batchSize {
		rows, err := db.Select[ContactSummary](ctx, "select "+contactSummaryColumns+`
			from ai_contacts c left join guests g on g.property_id = c.property_id and g.id = c.guest_id
			where c.property_id = ? and (? = '' or c.channel = ?)
				and (?::timestamptz is null or c.last_seen_at >= ?)
				and (?::timestamptz is null or c.last_seen_at < ?)
			order by c.last_seen_at desc, c.id desc limit ? offset ?
		`, propertyID, f.Channel, f.Channel, f.From, f.From, f.Until, f.Until, batchSize, offset)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if err := row.revealPhone(ctx); err != nil {
				return nil, err
			}
			if search != "" && !contactMatches(row, search, digits) {
				continue
			}
			if skip > 0 {
				skip--
				continue
			}
			out = append(out, row)
			if len(out) > InboxPageSize {
				return out, nil
			}
		}
		if len(rows) < batchSize {
			break
		}
	}
	return out, nil
}

func ContactDetails(ctx context.Context, propertyID, id int64) (ContactSummary, error) {
	row, err := db.SelectOne[ContactSummary](ctx, "select "+contactSummaryColumns+`
		from ai_contacts c left join guests g on g.property_id = c.property_id and g.id = c.guest_id
		where c.property_id = ? and c.id = ?
	`, propertyID, id)
	if err == nil {
		err = row.revealPhone(ctx)
	}
	return row, err
}

func (c *ContactSummary) revealPhone(ctx context.Context) error {
	if c.PhoneEncrypted == nil {
		return nil
	}
	var err error
	c.Phone, err = crypt.DecryptString(ctx, *c.PhoneEncrypted)
	return err
}

func phoneDigits(value string) string {
	return strings.TrimLeft(strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, value), "0")
}

func contactMatches(row ContactSummary, search, digits string) bool {
	return row.Name != nil && strings.Contains(strings.ToLower(*row.Name), search) ||
		len(digits) >= 3 && strings.Contains(phoneDigits(row.Phone), digits)
}

type ContactGuest struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	ExactMatch bool   `json:"exactMatch"`
}

func ContactGuestChoices(ctx context.Context, propertyID int64, phone, search string) ([]ContactGuest, error) {
	digits := phoneDigits(phone)
	local := digits
	if strings.HasPrefix(digits, "60") {
		local = strings.TrimPrefix(digits, "60")
	}
	return db.Select[ContactGuest](ctx, `
		with active as (
			select id, name, (? <> '' and ltrim(regexp_replace(coalesce(phone, ''), '[^0-9]', '', 'g'), '0') in (?, ?)) as exact_match
			from guests where property_id = ? and anonymized_at is null and merged_into_id is null
		)
		select id, name, exact_match from active
		where exact_match or ? = '' or strpos(lower(name), lower(?)) > 0
		order by exact_match desc, name, id limit 25
	`, digits, digits, local, propertyID, search, search)
}
