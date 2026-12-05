package einvoice

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/mail"

	"app/actions/core"
	"app/mails"
	"app/models"
)

var ErrEmail = errors.New("A validated stay e-invoice and a guest email address are required.")

func Email(ctx context.Context, p *models.Property, actor *models.User, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		row, err := lockSubmissionTx(ctx, p.ID, id)
		if err != nil {
			return err
		}
		link := VerificationURL(row)
		if link == "" || row.FolioID == nil {
			return ErrEmail
		}
		guest, err := guestForFolio(ctx, p.ID, *row.FolioID)
		if err != nil {
			return err
		}
		if guest.IsAnonymized() || deref(guest.Email) == "" {
			return ErrEmail
		}
		if err := mail.To(mail.Addr(*guest.Email, guest.Name)).Queue(ctx, mails.ValidatedEInvoice{
			GuestEmailPayload: mails.GuestEmailPayload{
				PropertyName: p.Name, Subject: "Your validated e-invoice · " + row.Number,
				Body:      "MyInvois has validated your e-invoice. Open the link below to view or verify it.",
				Reference: row.Number, Amount: p.Currency + " " + row.Total.String(),
				ActionLabel: "View e-invoice", ActionURL: link, ReplyToEmail: deref(p.ContactEmail),
			},
		}); err != nil {
			return err
		}
		return core.LogActivity(ctx, &p.ID, actor, "einvoice.emailed", "e_invoice_submission", id, nil)
	})
}
