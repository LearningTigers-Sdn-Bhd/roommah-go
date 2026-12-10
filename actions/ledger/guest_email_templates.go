package ledger

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var placeholderPattern = regexp.MustCompile(`\{[a-zA-Z0-9_]+\}`)

type GuestEmailTemplateRow struct {
	Kind           models.GuestEmailKind `json:"kind"`
	Label          string                `json:"label"`
	SentWhen       string                `json:"sentWhen"`
	Subject        string                `json:"subject"`
	Body           string                `json:"body"`
	IsCustom       bool                  `json:"isCustom"`
	DefaultSubject string                `json:"defaultSubject"`
	DefaultBody    string                `json:"defaultBody"`
}

type MailLogRow struct {
	ID            int64        `json:"id"`
	StayID        *int64       `json:"stayId"`
	StayReference *string      `json:"stayReference"`
	RecipientKind string       `json:"recipientKind"`
	EmailType     string       `json:"emailType"`
	Status        models.Badge `json:"status"`
	QueuedAt      string       `json:"queuedAt"`
}

func ListGuestEmailTemplates(ctx context.Context, prop *models.Property) ([]GuestEmailTemplateRow, error) {
	saved, err := model.Query[models.PropertyGuestEmail]().WhereEq("property_id", prop.ID).Get(ctx)
	if err != nil {
		return nil, err
	}
	byKind := make(map[models.GuestEmailKind]models.PropertyGuestEmail, len(saved))
	for _, row := range saved {
		byKind[row.Kind] = row
	}

	out := make([]GuestEmailTemplateRow, 0, len(models.AllGuestEmailKinds()))
	for _, kind := range models.AllGuestEmailKinds() {
		item := GuestEmailTemplateRow{
			Kind:           kind,
			Label:          kind.Label(),
			SentWhen:       kind.SentWhen(),
			Subject:        kind.DefaultSubject(),
			Body:           kind.DefaultBody(),
			DefaultSubject: kind.DefaultSubject(),
			DefaultBody:    kind.DefaultBody(),
		}
		if custom, ok := byKind[kind]; ok {
			item.Subject = custom.Subject
			item.Body = custom.Body
			item.IsCustom = true
		}
		out = append(out, item)
	}
	return out, nil
}

func SaveGuestEmailTemplate(ctx context.Context, prop *models.Property, actor *models.User, kind models.GuestEmailKind, subject, body string) error {
	if !models.IsValidGuestEmailKind(kind) {
		return ErrGuestEmailInvalid
	}
	if err := validatePlaceholders(subject + "\n" + body); err != nil {
		return err
	}
	cleanSubj := strings.TrimSpace(subject)
	cleanBody := strings.TrimSpace(body)

	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Exec(ctx, `
			insert into property_guest_emails (property_id, kind, subject, body, created_at, updated_at)
			values (?, ?, ?, ?, now(), now())
			on conflict (property_id, kind) do update
			set subject = excluded.subject, body = excluded.body, updated_at = now()
		`, prop.ID, string(kind), cleanSubj, cleanBody)
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, new(prop.ID), actor, "guest_email.template_updated", "property", prop.ID, map[string]any{
			"email_type": string(kind),
		})
	})
}

func ResetGuestEmailTemplate(ctx context.Context, prop *models.Property, actor *models.User, kind models.GuestEmailKind) error {
	if !models.IsValidGuestEmailKind(kind) {
		return ErrGuestEmailInvalid
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "delete from property_guest_emails where property_id = ? and kind = ?", prop.ID, string(kind)); err != nil {
			return err
		}
		return core.LogActivity(ctx, new(prop.ID), actor, "guest_email.template_reset", "property", prop.ID, map[string]any{
			"email_type": string(kind),
		})
	})
}

func ListPropertyMailLogs(ctx context.Context, prop *models.Property) ([]MailLogRow, error) {
	type dbRow struct {
		ID            int64   `db:"id"`
		StayID        *int64  `db:"stay_id"`
		StayReference *string `db:"stay_reference"`
		RecipientKind string  `db:"recipient_kind"`
		EmailType     string  `db:"email_type"`
		Status        string  `db:"status"`
		QueuedAt      string  `db:"queued_at"`
	}
	rows, err := db.Select[dbRow](ctx, `
		select ml.id, ml.stay_id, s.reference as stay_reference,
		       ml.recipient_kind, ml.email_type, ml.status,
		       to_char(ml.queued_at at time zone 'UTC', 'YYYY-MM-DD HH24:MI:SS "UTC"') as queued_at
		from mail_logs ml
		left join stays s on s.id = ml.stay_id
		where ml.property_id = ?
		order by ml.id desc
		limit 100
	`, prop.ID)
	if err != nil {
		return nil, err
	}
	out := make([]MailLogRow, len(rows))
	for i, r := range rows {
		out[i] = MailLogRow{
			ID: r.ID, StayID: r.StayID, StayReference: r.StayReference,
			RecipientKind: r.RecipientKind, EmailType: r.EmailType, Status: models.MailLogStatus(r.Status).Badge(), QueuedAt: r.QueuedAt,
		}
	}
	return out, nil
}

func loadResolvedGuestTemplate(ctx context.Context, propertyID int64, kind models.GuestEmailKind) (string, string, error) {
	row, err := model.Query[models.PropertyGuestEmail]().
		WhereEq("property_id", propertyID).WhereEq("kind", kind).First(ctx)
	if db.IsNotFound(err) {
		return kind.DefaultSubject(), kind.DefaultBody(), nil
	}
	if err != nil {
		return "", "", err
	}
	return row.Subject, row.Body, nil
}

func validatePlaceholders(text string) error {
	allowed := map[string]bool{}
	for _, p := range models.GuestEmailPlaceholders() {
		allowed[p] = true
	}
	for _, match := range placeholderPattern.FindAllString(text, -1) {
		if !allowed[match] {
			return fmt.Errorf("%w: %s", ErrUnknownPlaceholder, match)
		}
	}
	return nil
}
