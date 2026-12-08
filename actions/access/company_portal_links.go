package access

import (
	"context"
	"log/slog"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

func ResendCompanyInvitation(ctx context.Context, prop *models.Property, actor *models.User, companyID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		company, err := lockCompanyTx(ctx, prop.ID, companyID)
		if err != nil {
			return err
		}
		if company.Status == models.CompanySuspended {
			return ErrCompanyPortalSuspended
		}
		link, err := OpenCompanyLink(ctx, prop.ID, company.ID)
		if err != nil {
			return err
		}
		if link == nil || link.Status != models.CompanyUserPending {
			return ErrCompanyPortalPending
		}
		if !link.User.IsActive() {
			return ErrCompanyPortalUnavailable
		}
		link.LastSentAt = new(date.Now(ctx))
		if err := model.Save(ctx, link); err != nil {
			return err
		}
		if err := logCompanyPortal(ctx, actor, link, "company.portal-invitation-resent"); err != nil {
			return err
		}
		return sendCompanyInvitation(ctx, prop, company, *link.User)
	})
}

func ResetCompanyPortalPassword(ctx context.Context, prop *models.Property, actor *models.User, companyID int64) (*CompanyPortalCredential, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*CompanyPortalCredential, error) {
		company, err := lockCompanyTx(ctx, prop.ID, companyID)
		if err != nil {
			return nil, err
		}
		if company.Status == models.CompanySuspended {
			return nil, ErrCompanyPortalSuspended
		}
		link, err := OpenCompanyLink(ctx, prop.ID, company.ID)
		if err != nil {
			return nil, err
		}
		if link == nil || link.Status != models.CompanyUserActive {
			return nil, ErrCompanyPortalReset
		}
		user, err := db.SelectOne[models.User](ctx, "select * from users where id = ? for update", link.UserID)
		if err != nil {
			return nil, err
		}
		if !user.IsActive() || !user.MustChangePassword {
			return nil, ErrCompanyPortalReset
		}
		shared, err := db.SelectOne[bool](ctx, `select exists(select 1 from company_users
			where user_id = ? and property_id <> ? and status = ?)`, user.ID, prop.ID, models.CompanyUserActive)
		if err != nil {
			return nil, err
		}
		if shared {
			return nil, ErrCompanyPortalShared
		}
		credential, err := assignCompanyTemporaryPassword(ctx, &user)
		if err != nil {
			return nil, err
		}
		if err := model.Save(ctx, &user); err != nil {
			return nil, err
		}
		return credential, logCompanyPortal(ctx, actor, link, "company.portal-temp-password-reset")
	})
}

func RespondToCompanyInvitation(ctx context.Context, user *models.User, linkID int64, accept bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		link, err := model.Query[models.CompanyUser]().WhereEq("id", linkID).WhereEq("user_id", user.ID).
			WhereEq("status", models.CompanyUserPending).First(ctx)
		if err != nil {
			return err
		}
		company, err := lockCompanyTx(ctx, link.PropertyID, link.CompanyID)
		if err != nil {
			return err
		}
		if _, err := db.SelectOne[int64](ctx, "select id from users where id = ? for update", user.ID); err != nil {
			return err
		}
		link, err = model.Query[models.CompanyUser]().WhereEq("property_id", link.PropertyID).
			WhereEq("id", linkID).WhereEq("user_id", user.ID).WhereEq("status", models.CompanyUserPending).First(ctx)
		if err != nil {
			return err
		}
		return respondToCompanyLinkTx(ctx, user, company, &link, accept)
	})
}

func respondToCompanyLinkTx(ctx context.Context, user *models.User, company models.Company, link *models.CompanyUser, accept bool) error {
	now := date.Now(ctx)
	status, event := models.CompanyUserRevoked, "company-user.link-declined"
	if accept {
		propStatus, err := db.SelectOne[models.PropertyStatus](ctx, "select status from properties where id = ? for share", link.PropertyID)
		if err != nil {
			return err
		}
		if company.Status == models.CompanySuspended || propStatus != models.PropertyLive {
			return ErrCompanyPortalNotLive
		}
		status, event = models.CompanyUserActive, "company-user.link-accepted"
		link.AcceptedAt = &now
	} else {
		link.RevokedAt = &now
	}
	link.Status = status
	if err := model.Save(ctx, link); err != nil {
		return err
	}
	return logCompanyPortal(ctx, user, link, event)
}

func sendCompanyInvitation(ctx context.Context, prop *models.Property, company models.Company, user models.User) error {
	message := mails.CompanyLinkInvitation{
		PropertyName: prop.Name, CompanyName: company.Name,
		PortalURL: strings.TrimRight(config.From(ctx).App.URL, "/") + "/portal",
	}
	return db.AfterCommit(ctx, func(ctx context.Context) error {
		if err := mail.To(user.MailAddress()).Send(ctx, message); err != nil {
			slog.ErrorContext(ctx, "Send company portal invitation", "company_id", company.ID, "error", err)
		}
		return nil
	})
}
