package platform

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/actions/core"
	"app/models"
)

func NotifyContactEnquiry(ctx context.Context, enquiry *models.ContactEnquiry) error {
	admins, err := model.Query[models.User]().WhereEq("is_admin", true).WhereNull("deactivated_at").Get(ctx)
	if err != nil {
		return err
	}
	message := mail.Message{
		Subject: "New Roommah enquiry",
		Text: fmt.Sprintf("%s asked about Roommah for %s in %s.\n\nReview the enquiry at %s",
			enquiry.Name, enquiry.PropertyName, enquiry.Location, urls.To(ctx, fmt.Sprintf("/admin/enquiries/%d", enquiry.ID))),
		ReplyTo: []mail.Address{mail.Addr(enquiry.Email, enquiry.Name)},
	}
	for _, admin := range admins {
		if err := mail.To(admin.MailAddress()).Queue(ctx, message); err != nil {
			return err
		}
	}
	return nil
}

func UpdateEnquiryStatus(ctx context.Context, id int64, status models.EnquiryStatus, actor *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		enquiry, err := db.SelectOne[models.ContactEnquiry](ctx, "select * from contact_enquiries where id=? for update", id)
		if err != nil || enquiry.Status == status {
			return err
		}
		old := enquiry.Status
		enquiry.Status = status
		if err := model.Save(ctx, &enquiry); err != nil {
			return err
		}
		return core.LogActivity(ctx, nil, actor, "contact-enquiry.status-changed", "contact_enquiry", id, map[string]any{"from": old, "to": status})
	})
}
