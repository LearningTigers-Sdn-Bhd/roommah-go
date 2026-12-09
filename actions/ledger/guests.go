package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions/core"
	"app/models"
)

var (
	ErrGuestAnonymized         = errors.New("an archived guest cannot be edited")
	ErrGuestAlreadyBlacklisted = errors.New("guest is already blacklisted")
	ErrGuestNotBlacklisted     = errors.New("guest is not blacklisted")
	ErrBlacklistReasonRequired = errors.New("a reason is required to blacklist a guest")
	ErrGuestInHouse            = errors.New("cannot archive a guest who is currently checked in")
	ErrGuestGenderInvalid      = errors.New("invalid gender value")
)

type GuestInput struct {
	Name            string
	Email           *string
	Phone           *string
	NationalityCode *string
	DateOfBirth     *date.Date
	Gender          *models.Gender
	AddressLine1    *string
	City            *string
	CountryCode     *string
}

func CreateGuest(ctx context.Context, prop *models.Property, actor *models.User, input GuestInput) (models.Guest, error) {
	if err := validateGuestGender(input.Gender); err != nil {
		return models.Guest{}, err
	}

	name := strings.TrimSpace(input.Name)
	key := NormalizeNameKey(name)
	guest := models.Guest{
		PropertyID:      prop.ID,
		Name:            name,
		NameKey:         &key,
		Email:           normalizeEmailOpt(input.Email),
		Phone:           core.TrimOptional(input.Phone),
		NationalityCode: NormalizeCountryOpt(input.NationalityCode),
		DateOfBirth:     input.DateOfBirth,
		Gender:          input.Gender,
		AddressLine1:    core.TrimOptional(input.AddressLine1),
		City:            core.TrimOptional(input.City),
		CountryCode:     NormalizeCountryOpt(input.CountryCode),
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Guest, error) {
		if err := model.Create(ctx, &guest); err != nil {
			return models.Guest{}, err
		}
		if err := core.RecordWebhook(ctx, prop.ID, models.WebhookGuestCreated, map[string]any{"guest": core.WebhookGuest(guest)}); err != nil {
			return guest, err
		}
		err := core.LogActivity(ctx, new(prop.ID), actor, "guest.created", "guest", guest.ID, nil)
		return guest, err
	})
}

func UpdateGuest(ctx context.Context, prop *models.Property, actor *models.User, guestID int64, input GuestInput) (models.Guest, error) {
	if err := validateGuestGender(input.Gender); err != nil {
		return models.Guest{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Guest, error) {
		guest, err := model.Query[models.Guest]().WhereEq("id", guestID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.Guest{}, err
		}
		if guest.IsAnonymized() {
			return models.Guest{}, ErrGuestAnonymized
		}

		name := strings.TrimSpace(input.Name)
		key := NormalizeNameKey(name)
		guest.Name = name
		guest.NameKey = &key
		guest.Email = normalizeEmailOpt(input.Email)
		guest.Phone = core.TrimOptional(input.Phone)
		guest.NationalityCode = NormalizeCountryOpt(input.NationalityCode)
		guest.DateOfBirth = input.DateOfBirth
		guest.Gender = input.Gender
		guest.AddressLine1 = core.TrimOptional(input.AddressLine1)
		guest.City = core.TrimOptional(input.City)
		guest.CountryCode = NormalizeCountryOpt(input.CountryCode)

		if err := model.Save(ctx, &guest); err != nil {
			return models.Guest{}, err
		}
		if err := core.RecordWebhook(ctx, prop.ID, models.WebhookGuestUpdated, map[string]any{"guest": core.WebhookGuest(guest)}); err != nil {
			return guest, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "guest.updated", "guest", guest.ID, nil)
		return guest, err
	})
}

func SetGuestVIP(ctx context.Context, prop *models.Property, actor *models.User, guestID int64, vip bool) (models.Guest, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Guest, error) {
		guest, err := model.Query[models.Guest]().WhereEq("id", guestID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.Guest{}, err
		}
		if guest.IsAnonymized() {
			return models.Guest{}, ErrGuestAnonymized
		}

		_, err = db.Exec(ctx, "update guests set is_vip = ?, updated_at = ? where id = ?", vip, date.Now(ctx), guest.ID)
		if err != nil {
			return models.Guest{}, err
		}
		guest.IsVIP = vip
		err = core.LogActivity(ctx, new(prop.ID), actor, "guest.vip_updated", "guest", guest.ID, map[string]any{"is_vip": vip})
		return guest, err
	})
}

func BlacklistGuest(ctx context.Context, prop *models.Property, actor *models.User, guestID int64, reason string) (models.Guest, error) {
	clean := strings.TrimSpace(reason)
	if clean == "" {
		return models.Guest{}, ErrBlacklistReasonRequired
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Guest, error) {
		guest, err := model.Query[models.Guest]().WhereEq("id", guestID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.Guest{}, err
		}
		if guest.IsAnonymized() {
			return models.Guest{}, ErrGuestAnonymized
		}
		if guest.IsBlacklisted() {
			return models.Guest{}, ErrGuestAlreadyBlacklisted
		}

		now := date.Now(ctx)
		guest.BlacklistedAt = &now
		guest.BlacklistReason = &clean
		if err := model.Save(ctx, &guest); err != nil {
			return models.Guest{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "guest.blacklisted", "guest", guest.ID, map[string]any{"reason": clean})
		return guest, err
	})
}

func UnblacklistGuest(ctx context.Context, prop *models.Property, actor *models.User, guestID int64) (models.Guest, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Guest, error) {
		guest, err := model.Query[models.Guest]().WhereEq("id", guestID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.Guest{}, err
		}
		if guest.IsAnonymized() {
			return models.Guest{}, ErrGuestAnonymized
		}
		if !guest.IsBlacklisted() {
			return models.Guest{}, ErrGuestNotBlacklisted
		}

		guest.BlacklistedAt = nil
		guest.BlacklistReason = nil
		if err := model.Save(ctx, &guest); err != nil {
			return models.Guest{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "guest.unblacklisted", "guest", guest.ID, nil)
		return guest, err
	})
}

func AddGuestNote(ctx context.Context, prop *models.Property, actor *models.User, guestID int64, body string) (models.GuestNote, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.GuestNote, error) {
		guest, err := model.Query[models.Guest]().WhereEq("id", guestID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.GuestNote{}, err
		}
		if guest.IsAnonymized() {
			return models.GuestNote{}, ErrGuestAnonymized
		}

		var authorID *int64
		if actor != nil {
			authorID = new(actor.ID)
		}
		note := models.GuestNote{
			PropertyID: prop.ID,
			GuestID:    guest.ID,
			AuthorID:   authorID,
			Body:       strings.TrimSpace(body),
		}
		if err := model.Create(ctx, &note); err != nil {
			return models.GuestNote{}, err
		}
		return note, nil
	})
}

func SearchGuests(ctx context.Context, propertyID int64, query string, canViewDocuments bool) ([]models.Guest, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return model.Query[models.Guest]().WhereEq("property_id", propertyID).WhereNull("anonymized_at").WhereNull("merged_into_id").OrderBy("name").Get(ctx)
	}

	like := "%" + strings.ToLower(q) + "%"
	if canViewDocuments {
		norm := NormalizeIdentityNumber(q)
		if len(norm) >= 4 {
			idx := ComputeIdentityBlindIndex(ctx, norm)
			return db.Select[models.Guest](ctx, `
				select distinct g.* from guests g
				left join guest_identity_documents d on d.guest_id = g.id and d.property_id = g.property_id
				where g.property_id = ? and g.anonymized_at is null and g.merged_into_id is null
				  and (lower(g.name) like ? or lower(coalesce(g.email, '')) like ? or lower(coalesce(g.phone, '')) like ? or d.number_blind_index = ?)
				order by g.name asc
			`, propertyID, like, like, like, idx)
		}
	}

	return db.Select[models.Guest](ctx, `
		select * from guests
		where property_id = ? and anonymized_at is null and merged_into_id is null
		  and (lower(name) like ? or lower(coalesce(email, '')) like ? or lower(coalesce(phone, '')) like ?)
		order by name asc
	`, propertyID, like, like, like)
}

func AnonymizeGuest(ctx context.Context, prop *models.Property, actor *models.User, guestID int64) (models.Guest, error) {
	var scanPaths []string
	guest, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Guest, error) {
		g, err := model.Query[models.Guest]().WhereEq("id", guestID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.Guest{}, err
		}
		if g.IsAnonymized() {
			return models.Guest{}, ErrGuestAnonymized
		}

		inHouse, err := isGuestInHouse(ctx, prop.ID, g.ID)
		if err != nil {
			return models.Guest{}, err
		}
		if inHouse {
			return models.Guest{}, ErrGuestInHouse
		}

		paths, docCount, noteCount, err := purgeGuestRecords(ctx, prop.ID, g.ID)
		if err != nil {
			return models.Guest{}, err
		}
		scanPaths = paths

		if err := scrubGuestProfileAndLogs(ctx, prop.ID, g.ID); err != nil {
			return models.Guest{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "guest.anonymized", "guest", g.ID, map[string]any{
			"notes_removed": noteCount, "documents_removed": docCount,
		})
		if err != nil {
			return models.Guest{}, err
		}

		if err := core.RecordWebhook(ctx, prop.ID, models.WebhookGuestAnonymized, map[string]any{"guest": map[string]any{"id": g.ID}}); err != nil {
			return g, err
		}
		return model.Find[models.Guest](ctx, g.ID)
	})
	if err != nil {
		return models.Guest{}, err
	}

	for _, p := range scanPaths {
		_ = storage.Delete(ctx, p)
	}
	return guest, nil
}

func isGuestInHouse(ctx context.Context, propertyID, guestID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(select 1 from stays where property_id = ? and guest_id = ? and status = 'checked_in')
	`, propertyID, guestID)
}

func purgeGuestRecords(ctx context.Context, propertyID, guestID int64) ([]string, int, int64, error) {
	docs, err := model.Query[models.GuestIdentityDocument]().WhereEq("property_id", propertyID).WhereEq("guest_id", guestID).Get(ctx)
	if err != nil {
		return nil, 0, 0, err
	}
	var scanPaths []string
	for _, d := range docs {
		if d.HasFrontScan() {
			scanPaths = append(scanPaths, *d.FrontScanPath)
		}
		if d.HasBackScan() {
			scanPaths = append(scanPaths, *d.BackScanPath)
		}
	}
	noteCount, err := db.SelectOne[int64](ctx, "select count(*) from guest_notes where property_id = ? and guest_id = ?", propertyID, guestID)
	if err != nil {
		return nil, 0, 0, err
	}
	if _, err := db.Exec(ctx, "delete from guest_notes where property_id = ? and guest_id = ?", propertyID, guestID); err != nil {
		return nil, 0, 0, err
	}
	if _, err := db.Exec(ctx, "delete from guest_identity_documents where property_id = ? and guest_id = ?", propertyID, guestID); err != nil {
		return nil, 0, 0, err
	}
	return scanPaths, len(docs), noteCount, nil
}

func scrubGuestProfileAndLogs(ctx context.Context, propertyID, guestID int64) error {
	placeholder := fmt.Sprintf("Archived User #%d", guestID)
	key := NormalizeNameKey(placeholder)
	now := date.Now(ctx)
	_, err := db.Exec(ctx, `
		update guests
		set name = ?, name_key = ?, email = null, phone = null, nationality_code = null,
			date_of_birth = null, gender = null, address_line1 = null, city = null, country_code = null,
            tax_number_encrypted = null, billing_state = null, billing_postcode = null,
			is_vip = false, blacklisted_at = null, blacklist_reason = null, anonymized_at = ?, updated_at = ?
		where id = ? and property_id = ?
	`, placeholder, key, now, now, guestID, propertyID)
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `
		update activity_logs set properties = properties - 'reason'
		where property_id = ? and subject_type = 'guest' and subject_id = ? and event = 'guest.blacklisted'
	`, propertyID, guestID)
	return err
}

func validateGuestGender(g *models.Gender) error {
	if g != nil && *g != "" && !models.IsValidGender(*g) {
		return ErrGuestGenderInvalid
	}
	return nil
}

func NormalizeNameKey(name string) string {
	return models.NormalizeGuestName(name)
}

func normalizeEmailOpt(raw *string) *string {
	t := core.TrimOptional(raw)
	if t == nil {
		return nil
	}
	lower := strings.ToLower(*t)
	return &lower
}

func NormalizeCountryOpt(raw *string) *string {
	t := core.TrimOptional(raw)
	if t == nil {
		return nil
	}
	upper := strings.ToUpper(*t)
	if len(upper) != 2 {
		return nil
	}
	return &upper
}
