package ledger

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var ErrGuestMerge = errors.New("Choose two different, current guest profiles to merge.")

func MergeGuests(ctx context.Context, prop *models.Property, actor *models.User, survivorID, duplicateID int64) error {
	if survivorID == duplicateID || survivorID < 1 || duplicateID < 1 {
		return ErrGuestMerge
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		guests, err := db.Select[models.Guest](ctx, "select * from guests where property_id = ? and id in (?, ?) order by id for update", prop.ID, survivorID, duplicateID)
		if err != nil {
			return err
		}
		if len(guests) != 2 {
			return sql.ErrNoRows
		}
		if slices.ContainsFunc(guests, func(g models.Guest) bool { return g.IsAnonymized() || g.MergedIntoID != nil }) {
			return ErrGuestMerge
		}
		survivor, duplicate := guests[0], guests[1]
		if survivor.ID != survivorID {
			survivor, duplicate = duplicate, survivor
		}
		return mergeGuestRecords(ctx, prop, actor, survivor, duplicate)
	})
}

func mergeGuestRecords(ctx context.Context, prop *models.Property, actor *models.User, survivor, duplicate models.Guest) error {
	changes := fillGuestProfile(&survivor, duplicate)
	counts, err := moveGuestReferences(ctx, prop.ID, survivor.ID, duplicate.ID)
	if err != nil {
		return err
	}
	if err := model.Save(ctx, &survivor); err != nil {
		return err
	}
	if err := clearMergedGuest(ctx, prop.ID, duplicate.ID, survivor.ID); err != nil {
		return err
	}
	if err := core.RecordWebhook(ctx, prop.ID, models.WebhookGuestMerged, map[string]any{
		"guest": core.WebhookGuest(survivor), "removed_guest_id": duplicate.ID,
	}); err != nil {
		return err
	}
	counts["duplicate_id"], counts["fields_filled"] = duplicate.ID, changes
	return core.LogActivity(ctx, &prop.ID, actor, "guest.merged", "guest", survivor.ID, counts)
}

func fillGuestProfile(keep *models.Guest, from models.Guest) []string {
	fields := []string{}
	fillGuestField(&fields, "email", &keep.Email, from.Email)
	fillGuestField(&fields, "phone", &keep.Phone, from.Phone)
	fillGuestField(&fields, "nationality_code", &keep.NationalityCode, from.NationalityCode)
	fillGuestField(&fields, "date_of_birth", &keep.DateOfBirth, from.DateOfBirth)
	fillGuestField(&fields, "gender", &keep.Gender, from.Gender)
	fillGuestField(&fields, "address_line1", &keep.AddressLine1, from.AddressLine1)
	fillGuestField(&fields, "city", &keep.City, from.City)
	fillGuestField(&fields, "country_code", &keep.CountryCode, from.CountryCode)
	fillGuestField(&fields, "billing_state", &keep.BillingState, from.BillingState)
	fillGuestField(&fields, "billing_postcode", &keep.BillingPostcode, from.BillingPostcode)
	fillGuestField(&fields, "tax_number", &keep.TaxNumberEncrypted, from.TaxNumberEncrypted)
	if !keep.IsVIP && from.IsVIP {
		keep.IsVIP = true
		fields = append(fields, "vip")
	}
	if keep.BlacklistedAt == nil && from.BlacklistedAt != nil {
		keep.BlacklistedAt, keep.BlacklistReason = from.BlacklistedAt, from.BlacklistReason
		fields = append(fields, "blacklist")
	}
	return fields
}

func fillGuestField[T comparable](fields *[]string, name string, field **T, value *T) {
	var zero T
	if (*field == nil || **field == zero) && value != nil && *value != zero {
		*field = value
		*fields = append(*fields, name)
	}
}

func moveGuestReferences(ctx context.Context, propertyID, survivorID, duplicateID int64) (map[string]any, error) {
	counts := make(map[string]any)
	for _, table := range []struct{ name, field, label string }{
		{"guest_notes", "guest_id", "notes_moved"},
		{"guest_identity_documents", "guest_id", "documents_moved"},
		{"stays", "guest_id", "stays_moved"},
		{"stay_groups", "booker_id", "bookers_moved"},
		{"folios", "payer_guest_id", "folios_moved"},
		{"guests", "merged_into_id", "previous_merges_redirected"},
	} {
		affected, err := db.Exec(ctx, "update "+table.name+" set "+table.field+" = ? where property_id = ? and "+table.field+" = ?", survivorID, propertyID, duplicateID)
		if err != nil {
			return nil, err
		}
		counts[table.label], err = affected.RowsAffected()
		if err != nil {
			return nil, err
		}
	}
	contacts, err := RepointGuestAIContactsTx(ctx, propertyID, survivorID, duplicateID)
	if err != nil {
		return nil, err
	}
	counts["ai_contacts_moved"] = contacts
	cards, err := moveRegistrationCards(ctx, propertyID, survivorID, duplicateID)
	if err != nil {
		return nil, err
	}
	counts["registration_cards_moved"] = cards
	moved, duplicates, err := mergeStayGuests(ctx, propertyID, survivorID, duplicateID)
	counts["occupants_moved"], counts["duplicate_occupants_removed"] = moved, duplicates
	return counts, err
}

// A card stays on the merged guest when the survivor already holds an active card for that stay.
func moveRegistrationCards(ctx context.Context, propertyID, survivorID, duplicateID int64) (int64, error) {
	result, err := db.Exec(ctx, `
		update registration_cards c set guest_id = ?, updated_at = now()
		where c.property_id = ? and c.guest_id = ? and not exists (
			select 1 from registration_cards k where k.stay_id = c.stay_id and k.guest_id = ? and k.status <> 'void' and c.status <> 'void')
	`, survivorID, propertyID, duplicateID, survivorID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func mergeStayGuests(ctx context.Context, propertyID, survivorID, duplicateID int64) (int64, int64, error) {
	if _, err := db.Exec(ctx, `
		update stay_guests k set is_primary = k.is_primary or d.is_primary
		from stay_guests d join stays s on s.id = d.stay_id
		where s.property_id = ? and k.stay_id = d.stay_id and k.guest_id = ? and d.guest_id = ?
	`, propertyID, survivorID, duplicateID); err != nil {
		return 0, 0, err
	}
	removed, err := db.Exec(ctx, `
		delete from stay_guests d using stay_guests k, stays s
		where s.property_id = ? and s.id = d.stay_id and k.stay_id = d.stay_id and k.guest_id = ? and d.guest_id = ?
	`, propertyID, survivorID, duplicateID)
	if err != nil {
		return 0, 0, err
	}
	moved, err := db.Exec(ctx, `
		update stay_guests g set guest_id = ? from stays s where s.id = g.stay_id and s.property_id = ? and g.guest_id = ?
	`, survivorID, propertyID, duplicateID)
	if err != nil {
		return 0, 0, err
	}
	movedCount, err := moved.RowsAffected()
	if err != nil {
		return 0, 0, err
	}
	removedCount, err := removed.RowsAffected()
	return movedCount, removedCount, err
}

func clearMergedGuest(ctx context.Context, propertyID, duplicateID, survivorID int64) error {
	_, err := db.Exec(ctx, `
		update guests set merged_into_id = ?, name_key = null, email = null, phone = null,
			nationality_code = null, date_of_birth = null, gender = null, address_line1 = null, city = null,
			country_code = null, billing_state = null, billing_postcode = null, tax_number_encrypted = null,
			is_vip = false, blacklisted_at = null, blacklist_reason = null, updated_at = now()
		where property_id = ? and id = ?
	`, survivorID, propertyID, duplicateID)
	return err
}
