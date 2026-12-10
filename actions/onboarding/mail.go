package onboarding

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/actions/core"
	"app/mails"
	"app/models"
)

func queueGoLiveRequestMail(ctx context.Context, prop *models.Property) error {
	admins, err := model.Query[models.User]().WhereEq("is_admin", true).WhereNull("deactivated_at").Get(ctx)
	if err != nil {
		return err
	}
	recipients := admins
	if prop.PartnerID != nil {
		partnerUsers, err := model.Query[models.User]().WhereEq("partner_id", *prop.PartnerID).WhereNull("deactivated_at").Get(ctx)
		if err != nil {
			return err
		}
		recipients = mergeUniqueUsers(recipients, partnerUsers)
	}
	return queueOnboardingMail(ctx, recipients, mails.OnboardingMail{
		PropertyName: prop.Name,
		Title:        prop.Name + " requested go-live",
		Body:         "Review this property's setup and approve it or send it back for changes.",
		ActionLabel:  "Review property",
		ActionURL:    urls.To(ctx, "/admin/properties/"+prop.Code+"/go-live"),
	})
}

func queueGoLiveDecisionMail(ctx context.Context, prop *models.Property, review *models.GoLiveReview) error {
	owners, err := activeVerifiedPropertyOwners(ctx, prop.ID)
	if err != nil {
		return err
	}
	notifType := models.NotifGoLiveApproved
	actionPath := "/p/" + prop.Code + "/onboarding/review"
	message := mails.OnboardingMail{
		PropertyName: prop.Name,
		ActionLabel:  "Open property",
		ActionURL:    urls.To(ctx, actionPath),
		Title:        prop.Name + " is live",
		Body:         "Your property can now take bookings. Sign in to get started.",
	}
	if review.Decision != nil && *review.Decision == models.GoLiveRejected {
		notifType = models.NotifGoLiveRejected
		message.Title = prop.Name + " needs changes before go-live"
		message.Body = *review.Reason + " Update your setup and submit it again when you're ready."
		message.ActionLabel = "Review feedback"
	}
	if err := core.DispatchInAppNotification(ctx, prop.ID, notifType, owners, message.Title, message.Body, actionPath); err != nil {
		return err
	}
	for _, user := range owners {
		ref, err := core.RecordMailLog(ctx, prop.ID, nil, models.RecipientStaff, new(user.ID), string(notifType), nil, nil)
		if err != nil {
			return err
		}
		message.DeliveryRef = ref
		if err := mail.To(user.MailAddress()).Queue(ctx, message); err != nil {
			return err
		}
	}
	return nil
}

func mergeUniqueUsers(primary, extra []models.User) []models.User {
	seen := make(map[int64]bool, len(primary))
	out := make([]models.User, 0, len(primary)+len(extra))
	for _, u := range primary {
		seen[u.ID] = true
		out = append(out, u)
	}
	for _, u := range extra {
		if !seen[u.ID] {
			seen[u.ID] = true
			out = append(out, u)
		}
	}
	return out
}

func activeVerifiedPropertyOwners(ctx context.Context, propertyID int64) ([]models.User, error) {
	return db.Select[models.User](ctx, `
		select u.* from property_memberships m
		join users u on u.id = m.user_id
		join roles r on r.id = m.role_id and r.property_id = m.property_id
		where m.property_id = ? and m.deactivated_at is null and u.deactivated_at is null
			and u.email_verified_at is not null and r.default_role = 'owner'
		order by u.id
	`, propertyID)
}

func queueOnboardingMail(ctx context.Context, users []models.User, message mails.OnboardingMail) error {
	for _, user := range users {
		if err := mail.To(user.MailAddress()).Queue(ctx, message); err != nil {
			return err
		}
	}
	return nil
}
