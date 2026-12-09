package ledger_test

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions/core"
	"app/actions/ledger"
	"app/commands"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func retentionTinyPNG() []byte {
	raw, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==")
	return raw
}

func seedScanDoc(t *testing.T, ctx context.Context, prop *models.Property, owner *models.User, guestID int64, docType models.IdentityDocumentType, number string, bothSides bool) models.GuestIdentityDocument {
	t.Helper()
	in := ledger.IdentityDocumentInput{DocType: docType, Number: number, FrontScan: retentionTinyPNG(), FrontScanMime: "image/png"}
	if bothSides {
		in.BackScan, in.BackScanMime = retentionTinyPNG(), "image/png"
	}
	doc, err := ledger.AddIdentityDocument(ctx, prop, owner, guestID, in)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestPurgeExpiredIdentityScansRespectsRetentionPreservesNumberAndIsIdempotent(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, 12, 9, 3, 30, 0, 0, time.UTC)
	client.TravelTo(now)
	ctx := client.Context()

	propWithRetention := client.Create(factories.Property)
	ownerA := client.Create(factories.OwnerOf(propWithRetention))
	if _, err := db.Exec(ctx, `
		insert into property_settings (property_id, id_document_retention_days, created_at, updated_at) values (?, 30, ?, ?)
		on conflict (property_id) do update set id_document_retention_days = 30
	`, propWithRetention.ID, now, now); err != nil {
		t.Fatal(err)
	}

	propKeep := client.Create(factories.Property)
	ownerB := client.Create(factories.OwnerOf(propKeep))

	guestA, _ := ledger.CreateGuest(ctx, &propWithRetention, &ownerA, ledger.GuestInput{Name: "Siti Aminah"})
	oldDoc := seedScanDoc(t, ctx, &propWithRetention, &ownerA, guestA.ID, models.DocPassport, "A99887766", true)
	recentDoc := seedScanDoc(t, ctx, &propWithRetention, &ownerA, guestA.ID, models.DocOther, "ID112233", false)
	guestB, _ := ledger.CreateGuest(ctx, &propKeep, &ownerB, ledger.GuestInput{Name: "Keep Scans"})
	keepDoc := seedScanDoc(t, ctx, &propKeep, &ownerB, guestB.ID, models.DocPassport, "B55443322", false)

	_, _ = db.Exec(ctx, "update guest_identity_documents set created_at = ?, updated_at = ? where id in (?, ?)",
		now.AddDate(0, 0, -45), now.AddDate(0, 0, -45), oldDoc.ID, keepDoc.ID)

	deleted, err := ledger.PurgeExpiredIdentityScans(ctx)
	if err != nil || deleted != 2 {
		t.Fatalf("expected 2 scans purged, got %d err=%v", deleted, err)
	}
	reloadedOld, _ := model.Find[models.GuestIdentityDocument](ctx, oldDoc.ID)
	if reloadedOld.HasFrontScan() || reloadedOld.HasBackScan() || reloadedOld.NumberEncrypted == "" || reloadedOld.NumberLast4 != "7766" {
		t.Fatalf("expected scans cleared and encrypted number kept: %+v", reloadedOld)
	}
	if exists, _ := storage.Exists(ctx, *oldDoc.FrontScanPath); exists {
		t.Fatalf("expected front scan deleted from storage")
	}
	reloadedRecent, _ := model.Find[models.GuestIdentityDocument](ctx, recentDoc.ID)
	reloadedKeep, _ := model.Find[models.GuestIdentityDocument](ctx, keepDoc.ID)
	if !reloadedRecent.HasFrontScan() || !reloadedKeep.HasFrontScan() {
		t.Fatalf("expected recent scan and no-retention property scan to stay")
	}
	actProps, _ := db.SelectOne[string](ctx, "select properties::text from activity_logs where property_id = ? and event = 'guest.document_scans_purged'", propWithRetention.ID)
	if strings.Contains(actProps, "A99887766") || strings.Contains(actProps, "Siti") {
		t.Fatalf("PII leaked into activity log: %s", actProps)
	}
	if again, err := ledger.PurgeExpiredIdentityScans(ctx); err != nil || again != 0 {
		t.Fatalf("expected idempotent 0 on second run, got %d err=%v", again, err)
	}
	if err := (&commands.PurgeExpiredIdentityScans{}).Run(ctx, nil); err != nil {
		t.Fatalf("command run failed: %v", err)
	}
}

func TestPruneMailLogsAndStaffNotificationsFollowRetentionWindows(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, 12, 9, 4, 0, 0, 0, time.UTC)
	client.TravelTo(now)
	ctx := client.Context()

	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))

	_, err := db.Exec(ctx, `
		insert into mail_logs (property_id, recipient_kind, recipient_user_id, email_type, status, queued_at, created_at)
		values (?, 'staff', ?, 'booking_created', 'sent', ?, ?),
		       (?, 'staff', ?, 'booking_created', 'sent', ?, ?)
	`, prop.ID, owner.ID, now.AddDate(0, 0, -91), now.AddDate(0, 0, -91),
		prop.ID, owner.ID, now.AddDate(0, 0, -10), now.AddDate(0, 0, -10))
	if err != nil {
		t.Fatal(err)
	}
	prunedMail, err := core.PruneMailLogs(ctx)
	if err != nil || prunedMail != 1 {
		t.Fatalf("expected 1 old mail log pruned, got %d err=%v", prunedMail, err)
	}
	client.AssertDatabaseCount("mail_logs", 1)

	_, err = db.Exec(ctx, `
		insert into staff_notifications (property_id, user_id, notification_type, title, body, action_url, read_at, created_at)
		values (?, ?, 'booking_created', 'Old Read', 'b', '/u', ?, ?),
		       (?, ?, 'booking_created', 'Recent Read', 'b', '/u', ?, ?),
		       (?, ?, 'booking_created', 'Old Unread', 'b', '/u', null, ?),
		       (?, ?, 'booking_created', 'Mid Unread', 'b', '/u', null, ?)
	`, prop.ID, owner.ID, now.AddDate(0, 0, -91), now.AddDate(0, 0, -100),
		prop.ID, owner.ID, now.AddDate(0, 0, -10), now.AddDate(0, 0, -120),
		prop.ID, owner.ID, now.AddDate(0, 0, -366),
		prop.ID, owner.ID, now.AddDate(0, 0, -200))
	if err != nil {
		t.Fatal(err)
	}
	prunedNotifs, err := core.PruneStaffNotifications(ctx)
	if err != nil || prunedNotifs != 2 {
		t.Fatalf("expected 2 staff notifications pruned, got %d err=%v", prunedNotifs, err)
	}
	client.AssertDatabaseCount("staff_notifications", 2)
	client.AssertDatabaseHas("staff_notifications", db.Values{"title": "Recent Read"})
	client.AssertDatabaseHas("staff_notifications", db.Values{"title": "Mid Unread"})

	if err := (&commands.PruneMailLogs{}).Run(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if err := (&commands.PruneNotifications{}).Run(ctx, nil); err != nil {
		t.Fatal(err)
	}
}
