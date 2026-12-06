package platform

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func endSupportSession(ctx context.Context, session *models.SupportSession) error {
	session.EndedAt = new(date.Now(ctx))
	if err := model.Save(ctx, session); err != nil {
		return err
	}
	return core.LogActivity(core.WithSupportSession(ctx, session), &session.PropertyID, nil, "support.ended", "support_session", session.ID, nil)
}

func endExpiredSupportSessions(ctx context.Context, adminID *int64) error {
	sessions, err := db.Select[models.SupportSession](ctx, `
		select * from support_sessions where ended_at is null and expires_at<=?
			and (?::bigint is null or admin_id=?) order by id for update
	`, date.Now(ctx), adminID, adminID)
	if err != nil {
		return err
	}
	for i := range sessions {
		if err := endSupportSession(ctx, &sessions[i]); err != nil {
			return err
		}
	}
	return nil
}

func SweepSupportSessions(ctx context.Context) error {
	if err := db.Transaction(ctx, func(ctx context.Context) error { return endExpiredSupportSessions(ctx, nil) }); err != nil {
		return err
	}
	ids, err := db.Select[int64](ctx, `
		select id from support_sessions where ended_at is not null and owner_email_queued_at is null
		order by ended_at,id limit 100
	`)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := QueueSupportSessionEmail(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func QueueSupportSessionEmail(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		session, err := db.SelectOne[models.SupportSession](ctx, "select * from support_sessions where id=? for update", id)
		if err != nil || session.EndedAt == nil || session.OwnerEmailQueuedAt != nil {
			return err
		}
		prop, err := model.Find[models.Property](ctx, session.PropertyID)
		if err != nil {
			return err
		}
		body, err := supportEmailBody(ctx, &session, &prop)
		if err != nil {
			return err
		}
		owners, err := core.ActivePropertyOwners(ctx, prop.ID)
		if err != nil {
			return err
		}
		for _, owner := range owners {
			if owner.EmailVerifiedAt == nil {
				continue
			}
			if err := mail.To(owner.MailAddress()).Queue(ctx, mail.Message{Subject: "Support access used", Text: body}); err != nil {
				return err
			}
		}
		session.OwnerEmailQueuedAt = new(date.Now(ctx))
		return model.Save(ctx, &session)
	})
}

func supportEmailBody(ctx context.Context, session *models.SupportSession, prop *models.Property) (string, error) {
	type correction struct {
		models.SupportMoneyCorrection
		FolioNumber string
	}
	rows, err := db.Select[correction](ctx, `
		select c.*,f.number folio_number from support_money_corrections c
		join folios f on f.id=c.folio_id and f.property_id=c.property_id
		where c.property_id=? and c.support_session_id=? order by c.id
	`, prop.ID, session.ID)
	if err != nil {
		return "", err
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Roommah support used your property access for %s (%s).\n\nReason: %s\nStarted: %s\nEnded: %s\n",
		prop.Name, prop.Code, session.Reason, session.StartedAt.UTC().Format("2006-01-02 15:04 UTC"), session.EndedAt.UTC().Format("2006-01-02 15:04 UTC"))
	if len(rows) != 0 {
		text.WriteString("\nMoney corrections\n")
	}
	for _, row := range rows {
		fmt.Fprintf(&text, "- %s · %s %s · Folio %s\n", row.Kind.Label(), prop.Currency, row.Amount.String(), row.FolioNumber)
	}
	return text.String(), nil
}
