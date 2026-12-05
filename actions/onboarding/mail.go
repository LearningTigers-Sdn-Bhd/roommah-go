package onboarding

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/mails"
	"app/models"
)

func queueGoLiveRequestMail(ctx context.Context, prop *models.Property) error {
	admins, err := model.Query[models.User]().WhereEq("is_admin", true).WhereNull("deactivated_at").Get(ctx)
	if err != nil {
		return err
	}
	return queueOnboardingMail(ctx, admins, mails.OnboardingMail{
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
	message := mails.OnboardingMail{
		PropertyName: prop.Name,
		ActionLabel:  "Open property",
		ActionURL:    urls.To(ctx, "/p/"+prop.Code+"/onboarding/review"),
		Title:        prop.Name + " is live",
		Body:         "Your property can now take bookings. Sign in to get started.",
	}
	if review.Decision != nil && *review.Decision == models.GoLiveRejected {
		message.Title = prop.Name + " needs changes before go-live"
		message.Body = *review.Reason + " Update your setup and submit it again when you're ready."
		message.ActionLabel = "Review feedback"
	}
	return queueOnboardingMail(ctx, owners, message)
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
