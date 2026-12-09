package ledger

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/storage"

	"app/actions/core"
	"app/models"
)

type identityScanRetentionTarget struct {
	PropertyID              int64
	IDDocumentRetentionDays int
}

// PurgeExpiredIdentityScans deletes front and back scan files older than each property's
// id_document_retention_days while keeping the document row and its encrypted number.
// Properties without a retention value keep their scans. One property failing does not stop others.
func PurgeExpiredIdentityScans(ctx context.Context) (int, error) {
	targets, err := db.Select[identityScanRetentionTarget](ctx, `
		select property_id, id_document_retention_days
		from property_settings
		where id_document_retention_days is not null and id_document_retention_days >= 1
		order by id asc
	`)
	if err != nil {
		return 0, err
	}
	total := 0
	var errs []error
	for _, s := range targets {
		deleted, err := purgePropertyIdentityScans(ctx, s.PropertyID, s.IDDocumentRetentionDays)
		if err != nil {
			errs = append(errs, fmt.Errorf("property %d: %w", s.PropertyID, err))
			continue
		}
		total += deleted
	}
	return total, errors.Join(errs...)
}

func purgePropertyIdentityScans(ctx context.Context, propertyID int64, retentionDays int) (int, error) {
	cutoff := date.Now(ctx).AddDate(0, 0, -retentionDays)
	docs, err := db.Select[models.GuestIdentityDocument](ctx, `
		select * from guest_identity_documents
		where property_id = ?
		  and (front_scan_path is not null or back_scan_path is not null)
		  and updated_at < ?
		order by guest_id asc, id asc
	`, propertyID, cutoff)
	if err != nil || len(docs) == 0 {
		return 0, err
	}

	byGuest := make(map[int64][]models.GuestIdentityDocument)
	var guestIDs []int64
	for _, doc := range docs {
		if _, ok := byGuest[doc.GuestID]; !ok {
			guestIDs = append(guestIDs, doc.GuestID)
		}
		byGuest[doc.GuestID] = append(byGuest[doc.GuestID], doc)
	}
	slices.Sort(guestIDs)

	total := 0
	for _, guestID := range guestIDs {
		deleted, err := purgeGuestIdentityScans(ctx, propertyID, guestID, retentionDays, byGuest[guestID])
		if err != nil {
			return total, err
		}
		total += deleted
	}
	return total, nil
}

func purgeGuestIdentityScans(ctx context.Context, propertyID, guestID int64, retentionDays int, docs []models.GuestIdentityDocument) (int, error) {
	var paths []string
	docIDs := make([]int64, 0, len(docs))
	for _, doc := range docs {
		docIDs = append(docIDs, doc.ID)
		if doc.HasFrontScan() {
			paths = append(paths, *doc.FrontScanPath)
		}
		if doc.HasBackScan() {
			paths = append(paths, *doc.BackScanPath)
		}
	}
	if len(paths) == 0 {
		return 0, nil
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		for _, id := range docIDs {
			if _, err := db.Exec(ctx, `
				update guest_identity_documents
				set front_scan_path = null, front_scan_mime = null,
				    back_scan_path = null, back_scan_mime = null,
				    updated_at = ?
				where id = ? and property_id = ?
			`, date.Now(ctx), id, propertyID); err != nil {
				return err
			}
		}
		// Never include document numbers or guest PII in the activity log.
		return core.LogActivity(ctx, new(propertyID), nil, "guest.document_scans_purged", "guest", guestID, map[string]any{
			"document_ids":   docIDs,
			"scans_deleted":  len(paths),
			"retention_days": retentionDays,
		})
	})
	if err != nil {
		return 0, err
	}
	for _, p := range paths {
		_ = storage.Delete(ctx, p)
	}
	return len(paths), nil
}
