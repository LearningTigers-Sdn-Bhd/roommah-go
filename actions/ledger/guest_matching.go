package ledger

import (
	"context"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

type GuestMatchInput struct {
	Name           string     `json:"name"`
	Email          *string    `json:"email"`
	Phone          *string    `json:"phone"`
	DateOfBirth    *date.Date `json:"date_of_birth"`
	IdentityNumber string     `json:"identity_number"`
	ExcludeGuestID int64      `json:"exclude_guest_id"`
}

type GuestMatch struct {
	Guest   models.Guest `json:"guest"`
	Reasons []string     `json:"reasons"`
	Strong  bool         `json:"strong"`
}

type guestMatchRow struct {
	models.Guest
	MatchesName  bool
	MatchesEmail bool
	MatchesPhone bool
	MatchesBirth bool
	MatchesID    bool
}

var ErrStayGuestUnavailable = errors.New("Select a current guest profile from this property.")

func bookingGuest(ctx context.Context, prop *models.Property, actor *models.User, input CreateStayInput) (models.Guest, error) {
	if input.GuestID != nil {
		guest, err := model.Query[models.Guest]().WhereEq("property_id", prop.ID).WhereEq("id", *input.GuestID).
			WhereNull("anonymized_at").WhereNull("merged_into_id").First(ctx)
		if db.IsNotFound(err) {
			return guest, ErrStayGuestUnavailable
		}
		return guest, err
	}
	if input.CreateGuestAnyway {
		return CreateGuest(ctx, prop, actor, GuestInput{Name: input.GuestName, Email: input.GuestEmail, Phone: input.GuestPhone})
	}
	return FindOrCreateGuest(ctx, prop.ID, input.GuestName, input.GuestEmail, input.GuestPhone, nil)
}

func MatchGuests(ctx context.Context, prop *models.Property, input GuestMatchInput, canViewID bool) ([]GuestMatch, error) {
	hashes := []string{}
	if canViewID {
		if normalized := NormalizeIdentityNumber(input.IdentityNumber); len(normalized) >= 4 {
			hashes = append(hashes, ComputeIdentityBlindIndex(ctx, normalized))
		}
		if input.ExcludeGuestID > 0 && len(hashes) == 0 {
			stored, err := db.Select[string](ctx, "select number_blind_index from guest_identity_documents where property_id = ? and guest_id = ?", prop.ID, input.ExcludeGuestID)
			if err != nil {
				return nil, err
			}
			hashes = stored
		}
	}
	rows, err := findGuestMatchRows(ctx, prop.ID, prop.CountryCode, input, hashes)
	if err != nil {
		return nil, err
	}
	results := make([]GuestMatch, 0, len(rows))
	for _, row := range rows {
		results = append(results, guestMatchReasons(row))
	}
	slices.SortStableFunc(results, func(a, b GuestMatch) int {
		if a.Strong != b.Strong {
			if a.Strong {
				return -1
			}
			return 1
		}
		if len(a.Reasons) != len(b.Reasons) {
			return len(b.Reasons) - len(a.Reasons)
		}
		return strings.Compare(strings.ToLower(a.Guest.Name), strings.ToLower(b.Guest.Name))
	})
	return results[:min(10, len(results))], nil
}

func findGuestMatchRows(ctx context.Context, propertyID int64, country string, input GuestMatchInput, hashes []string) ([]guestMatchRow, error) {
	return db.Select[guestMatchRow](ctx, `
		select * from (
			select g.*, coalesce(g.name_key = nullif(?, ''), false) as matches_name,
				coalesce(lower(btrim(g.email)) = nullif(?, ''), false) as matches_email,
				coalesce(regexp_replace(g.phone, '[^0-9]', '', 'g') = any(?), false) as matches_phone,
				coalesce(g.date_of_birth = ?::date, false) as matches_birth,
				exists(select 1 from guest_identity_documents d
					where d.property_id = g.property_id and d.guest_id = g.id and d.number_blind_index = any(?)) as matches_id
			from guests g where g.property_id = ? and g.id <> ? and g.anonymized_at is null and g.merged_into_id is null
		) data where matches_name or matches_email or matches_phone or matches_id order by id
	`, NormalizeNameKey(input.Name), core.DerefString(normalizeEmailOpt(input.Email)), guestPhoneKeys(country, input.Phone), input.DateOfBirth, hashes,
		propertyID, input.ExcludeGuestID)
}

func guestMatchReasons(row guestMatchRow) GuestMatch {
	result := GuestMatch{Guest: row.Guest, Strong: row.MatchesEmail || row.MatchesPhone || row.MatchesID || (row.MatchesName && row.MatchesBirth)}
	if row.MatchesPhone {
		result.Reasons = append(result.Reasons, "phone")
	}
	if row.MatchesEmail {
		result.Reasons = append(result.Reasons, "email")
	}
	if row.MatchesID {
		result.Reasons = append(result.Reasons, "identity_document")
	}
	if row.MatchesName && row.MatchesBirth {
		result.Reasons = append(result.Reasons, "name_and_date_of_birth")
	} else if row.MatchesName {
		result.Reasons = append(result.Reasons, "name")
	}
	return result
}

func FindOrCreateGuest(ctx context.Context, propertyID int64, name string, email, phone, nationality *string) (models.Guest, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Guest, error) {
		email = normalizeEmailOpt(email)
		name = strings.TrimSpace(name)
		key := NormalizeNameKey(name)
		country, err := db.SelectOne[string](ctx, "select country_code from properties where id = ?", propertyID)
		if err != nil {
			return models.Guest{}, err
		}
		if key != "" && (email != nil || core.TrimOptional(phone) != nil) {
			lock := strings.Join([]string{key, core.DerefString(email)}, ":")
			if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?, ?))", "booking-guest:"+lock, propertyID); err != nil {
				return models.Guest{}, err
			}
			existing, err := findUnambiguousBookingGuest(ctx, propertyID, country, name, email, phone)
			if err != nil || existing.ID != 0 {
				return existing, err
			}
		}
		guest := models.Guest{PropertyID: propertyID, Name: name, NameKey: &key, Email: email,
			Phone: core.TrimOptional(phone), NationalityCode: NormalizeCountryOpt(nationality)}
		if err := model.Create(ctx, &guest); err != nil {
			return guest, err
		}
		return guest, core.RecordWebhook(ctx, propertyID, models.WebhookGuestCreated, map[string]any{"guest": core.WebhookGuest(guest)})
	})
}

func findUnambiguousBookingGuest(ctx context.Context, propertyID int64, country, name string, email, phone *string) (models.Guest, error) {
	rows, err := findGuestMatchRows(ctx, propertyID, country, GuestMatchInput{Name: name, Email: email, Phone: phone}, []string{})
	if err != nil {
		return models.Guest{}, err
	}
	var matched models.Guest
	for _, row := range rows {
		if !row.MatchesName || !(row.MatchesEmail || row.MatchesPhone) {
			continue
		}
		if email != nil && row.Email != nil && !row.MatchesEmail {
			continue
		}
		if len(guestPhoneKeys(country, phone)) != 0 && len(guestPhoneKeys(country, row.Phone)) != 0 && !row.MatchesPhone {
			continue
		}
		if matched.ID != 0 {
			return models.Guest{}, nil
		}
		matched = row.Guest
	}
	return matched, nil
}
