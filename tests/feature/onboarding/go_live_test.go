package onboarding_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions/onboarding"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestReadyOwnerRequestsGoLiveAndAdminApproves(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 5, 20, 0, 0, 0, time.UTC))
	emails := mailtest.New(client)
	prop, owner := readyOnboarding(t, client, models.PropertyOnboarding)
	admin := client.Create(factories.User.State(factories.Admin))
	review := submitGoLive(t, client, prop, owner)
	client.AssertDatabaseMissing("business_dates", db.Values{"property_id": prop.ID})
	emails.AssertQueued(func(m mails.OnboardingMail, queued mail.QueuedEmail) bool {
		return queued.HasTo(admin.Email) && strings.Contains(m.Title, "requested go-live")
	})

	adminPath := "/admin/properties/" + prop.Code + "/go-live"
	adminDecision := adminPath + "-decisions"
	approval := goLiveDecisionForm(review.ID, models.GoLiveApproved, "")
	client.ActingAs(&owner).Get(adminPath).AssertForbidden()
	client.ActingAs(&owner).Post(adminDecision, approval).AssertForbidden()
	staff := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)
	ownerReview := "/p/" + prop.Code + "/onboarding/go-live"
	client.ActingAs(&staff).Post(ownerReview, nil).AssertForbidden()
	client.ActingAs(&staff).DeleteJSON(ownerReview, map[string]any{"review_id": review.ID}).AssertForbidden()
	client.ActingAs(&admin).Get(adminPath).AssertInertia("Admin/GoLiveReview").AssertProp("openingDate", "2026-12-06")
	client.ActingAs(&admin).Post(adminDecision, approval).AssertRedirect("/admin/properties")

	result, err := model.Find[models.Property](client.Context(), prop.ID)
	if err != nil || result.Status != models.PropertyLive || result.WentLiveAt == nil ||
		result.BusinessDate != (date.Date{Year: 2026, Month: 12, Day: 6}) {
		t.Fatalf("expected live property with local opening date, got %+v, %v", result, err)
	}
	client.AssertDatabaseHas("business_dates", db.Values{"property_id": prop.ID, "status": models.BusinessDateOpen})
	client.AssertDatabaseHas("activity_logs", db.Values{"property_id": prop.ID, "causer_id": owner.ID, "event": "go_live.requested"})
	client.AssertDatabaseHas("activity_logs", db.Values{"property_id": prop.ID, "causer_id": admin.ID, "event": "go_live.approved"})
	client.ActingAs(&owner).Get("/p/" + prop.Code + "/onboarding/review").AssertInertia("Onboarding/Live")
	client.ActingAs(&owner).Get("/p/" + prop.Code + "/stays/create").AssertOK()
	emails.AssertQueued(func(m mails.OnboardingMail, queued mail.QueuedEmail) bool {
		return queued.HasTo(owner.Email) && strings.Contains(m.Title, "is live")
	})
}

func TestGoLiveRejectionRequiresReasonAndResubmissionKeepsHistory(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	prop, owner := readyOnboarding(t, client, models.PropertyOnboarding)
	admin := client.Create(factories.User.State(factories.Admin))
	review := submitGoLive(t, client, prop, owner)
	adminPath := "/admin/properties/" + prop.Code + "/go-live"
	adminDecision := adminPath + "-decisions"
	client.ActingAs(&admin).From(adminPath).Post(adminDecision, goLiveDecisionForm(review.ID, models.GoLiveRejected, " ")).
		AssertInvalid("reason")
	reason := "Update check-in instructions."
	client.ActingAs(&admin).Post(adminDecision, goLiveDecisionForm(review.ID, models.GoLiveRejected, reason)).
		AssertRedirect("/admin/properties")
	client.ActingAs(&owner).Get("/p/"+prop.Code+"/onboarding/review").
		AssertInertia("Onboarding/Step").AssertProp("review.reason", reason)
	client.AssertDatabaseHas("activity_logs", db.Values{"property_id": prop.ID, "event": "go_live.rejected"})
	emails.AssertQueued(func(m mails.OnboardingMail, queued mail.QueuedEmail) bool {
		return queued.HasTo(owner.Email) && strings.Contains(m.Body, reason)
	})

	second := submitGoLive(t, client, prop, owner)
	client.ActingAs(&admin).From(adminPath).Post(adminDecision, goLiveDecisionForm(review.ID, models.GoLiveApproved, "")).
		AssertInvalid("review_id")
	client.ActingAs(&owner).DeleteJSON("/p/"+prop.Code+"/onboarding/go-live", map[string]any{"review_id": second.ID}).
		AssertRedirect("/p/" + prop.Code + "/onboarding/review")
	client.AssertDatabaseCount("go_live_reviews", 2)
	client.AssertDatabaseHas("go_live_reviews", db.Values{"id": second.ID, "decision": models.GoLiveWithdrawn})
	client.AssertDatabaseHas("activity_logs", db.Values{"property_id": prop.ID, "event": "go_live.withdrawn"})
	client.AssertDatabaseMissing("business_dates", db.Values{"property_id": prop.ID})
}

func TestGoLiveRechecksReadinessAndScopesReviewIDs(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	prop, owner := readyOnboarding(t, client, models.PropertyOnboarding)
	other, otherOwner := readyOnboarding(t, client, models.PropertyOnboarding)
	admin := client.Create(factories.User.State(factories.Admin))
	review := submitGoLive(t, client, prop, owner)
	otherReview := submitGoLive(t, client, other, otherOwner)
	adminPath := "/admin/properties/" + prop.Code + "/go-live"
	client.ActingAs(&admin).Get("/admin/properties/RM0000/go-live").AssertNotFound()
	client.ActingAs(&admin).Post(adminPath+"-decisions", goLiveDecisionForm(otherReview.ID, models.GoLiveApproved, "")).AssertNotFound()
	client.ActingAs(&owner).DeleteJSON("/p/"+prop.Code+"/onboarding/go-live", map[string]any{"review_id": otherReview.ID}).AssertNotFound()
	client.ActingAs(&owner).Post("/p/"+other.Code+"/onboarding/go-live", nil).AssertNotFound()
	client.ActingAs(&owner).DeleteJSON("/p/"+other.Code+"/onboarding/go-live", map[string]any{"review_id": review.ID}).AssertNotFound()
	ownerRole, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleOwner).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	adminOwner := client.Create(factories.User.State(factories.Admin))
	if err := model.Create(client.Context(), &models.PropertyMembership{PropertyID: prop.ID, UserID: adminOwner.ID, RoleID: ownerRole.ID}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&adminOwner).Post(adminPath+"-decisions", goLiveDecisionForm(review.ID, models.GoLiveApproved, "")).AssertForbidden()

	if _, err := db.Exec(client.Context(), "update rate_plans set active = false where property_id = ?", prop.ID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).From(adminPath).Post(adminPath+"-decisions", goLiveDecisionForm(review.ID, models.GoLiveApproved, "")).
		AssertInvalid("review_id")
	client.AssertDatabaseHas("properties", db.Values{"id": prop.ID, "status": models.PropertyPendingApproval})
}

func submitGoLive(t *testing.T, client *laraveltest.Client, prop models.Property, owner models.User) models.GoLiveReview {
	t.Helper()
	base := "/p/" + prop.Code + "/onboarding"
	client.ActingAs(&owner).Post(base+"/go-live", nil).AssertRedirect(base + "/review")
	review, err := onboarding.LatestGoLiveReview(client.Context(), prop.ID)
	if err != nil || review == nil || review.Decision != nil {
		t.Fatalf("expected a pending review, got %+v and %v", review, err)
	}
	return *review
}

func goLiveDecisionForm(reviewID int64, decision models.GoLiveDecision, reason string) url.Values {
	return url.Values{
		"review_id": {strconv.FormatInt(reviewID, 10)}, "decision": {string(decision)}, "reason": {reason},
	}
}

func TestGoLiveNotificationsNotifyPartnerAndRecordOwnerInbox(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ctx := client.Context()

	partner := models.Partner{Name: "Borneo Partner", CodePrefix: "BP", SignupCode: "BP2345", Status: models.PartnerActive}
	if err := model.Create(ctx, &partner); err != nil {
		t.Fatal(err)
	}
	partnerUser := client.Create(factories.User)
	_, _ = db.Exec(ctx, "update users set partner_id = ? where id = ?", partner.ID, partnerUser.ID)

	prop, owner := readyOnboarding(t, client, models.PropertyOnboarding)
	_, _ = db.Exec(ctx, "update properties set partner_id = ? where id = ?", partner.ID, prop.ID)
	admin := client.Create(factories.User.State(factories.Admin))

	review := submitGoLive(t, client, prop, owner)
	emails.AssertQueued(func(m mails.OnboardingMail, q mail.QueuedEmail) bool {
		return q.HasTo(partnerUser.Email) && strings.Contains(m.Title, "requested go-live")
	})

	adminDecision := "/admin/properties/" + prop.Code + "/go-live-decisions"
	client.ActingAs(&admin).Post(adminDecision, goLiveDecisionForm(review.ID, models.GoLiveRejected, "Add check-in photo.")).AssertRedirect("/admin/properties")
	client.AssertDatabaseHas("staff_notifications", db.Values{"property_id": prop.ID, "user_id": owner.ID, "notification_type": models.NotifGoLiveRejected})
	client.AssertDatabaseHas("mail_logs", db.Values{"property_id": prop.ID, "email_type": string(models.NotifGoLiveRejected)})
}
