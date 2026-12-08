package access

import (
	"context"
	"crypto/rand"
	"errors"
	netmail "net/mail"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrCompanyPortalEmail         = errors.New("Enter a valid portal login email.")
	ErrCompanyPortalOtherKind     = errors.New("This email belongs to another kind of Roommah account.")
	ErrCompanyPortalUnavailable   = errors.New("This login is not available.")
	ErrCompanyPortalAlreadyLinked = errors.New("This email is already the portal login of another company here.")
	ErrCompanyPortalSuspended     = errors.New("This company is suspended. Reactivate it to change its portal login.")
	ErrCompanyPortalCutoff        = errors.New("Enter zero or more days before arrival.")
	ErrCompanyPortalPending       = errors.New("This invitation is no longer pending.")
	ErrCompanyPortalReset         = errors.New("Only an active login that still uses a temporary password can be reset.")
	ErrCompanyPortalShared        = errors.New("This login is active at another property. Ask the company to reset its own password.")
	ErrCompanyPortalNotLive       = errors.New("This property is not open yet.")
)

type CompanyPortalCredential struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func OpenCompanyLink(ctx context.Context, propertyID, companyID int64) (*models.CompanyUser, error) {
	link, err := model.Query[models.CompanyUser]().
		WhereEq("property_id", propertyID).WhereEq("company_id", companyID).
		WhereIn("status", []any{models.CompanyUserPending, models.CompanyUserActive}).With("user").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &link, err
}

func UpdateCompanyPortal(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, email *string, cutoff *int) (*CompanyPortalCredential, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*CompanyPortalCredential, error) {
		company, err := lockCompanyTx(ctx, prop.ID, companyID)
		if err != nil {
			return nil, err
		}
		return setCompanyPortalTx(ctx, prop, actor, &company, email, cutoff)
	})
}

func setCompanyPortalTx(ctx context.Context, prop *models.Property, actor *models.User, company *models.Company, rawEmail *string, cutoff *int) (*CompanyPortalCredential, error) {
	email, err := companyLoginEmail(rawEmail)
	if err != nil {
		return nil, err
	}
	if cutoff != nil && (*cutoff < 0 || *cutoff > 2147483647) {
		return nil, ErrCompanyPortalCutoff
	}
	link, err := OpenCompanyLink(ctx, prop.ID, company.ID)
	if err != nil {
		return nil, err
	}
	current := ""
	if link != nil {
		current = link.User.Email
	}
	diff := newCompanyDiff()
	diff.setOptInt("portal_cancel_cutoff_days", &company.PortalCancelCutoffDays, cutoff)
	if company.Status == models.CompanySuspended && (!strings.EqualFold(email, current) || !diff.empty()) {
		return nil, ErrCompanyPortalSuspended
	}
	if _, err := saveCompanyDiffTx(ctx, prop.ID, actor, company, diff); err != nil {
		return nil, err
	}
	if strings.EqualFold(email, current) {
		return nil, nil
	}
	if link != nil {
		if err := revokeCompanyLoginTx(ctx, actor, link); err != nil {
			return nil, err
		}
	}
	if email == "" {
		return nil, nil
	}
	return attachCompanyLoginTx(ctx, prop, actor, *company, email)
}

func companyLoginEmail(raw *string) (string, error) {
	email := lowerOptional(raw)
	if email == nil {
		return "", nil
	}
	address, err := netmail.ParseAddress(*email)
	if err != nil || address.Address != *email || len(*email) > 255 {
		return "", ErrCompanyPortalEmail
	}
	return *email, nil
}

func attachCompanyLoginTx(ctx context.Context, prop *models.Property, actor *models.User, company models.Company, email string) (*CompanyPortalCredential, error) {
	if err := lockStaffEmail(ctx, email); err != nil {
		return nil, err
	}
	user, err := db.SelectOne[models.User](ctx, "select * from users where lower(email) = ? for update", email)
	if db.IsNotFound(err) {
		return createCompanyLoginTx(ctx, prop, actor, company, email)
	}
	if err != nil {
		return nil, err
	}
	if !user.IsCompanyUser {
		return nil, ErrCompanyPortalOtherKind
	}
	if !user.IsActive() {
		return nil, ErrCompanyPortalUnavailable
	}
	now := date.Now(ctx)
	link := models.CompanyUser{
		PropertyID: prop.ID, CompanyID: company.ID, UserID: user.ID, InvitedBy: actor.ID,
		Status: models.CompanyUserPending, LastSentAt: &now,
	}
	if err := model.Create(ctx, &link); db.IsUniqueViolation(err) {
		return nil, ErrCompanyPortalAlreadyLinked
	} else if err != nil {
		return nil, err
	}
	if err := logCompanyPortal(ctx, actor, &link, "company.portal-link-invited"); err != nil {
		return nil, err
	}
	return nil, sendCompanyInvitation(ctx, prop, company, user)
}

func createCompanyLoginTx(ctx context.Context, prop *models.Property, actor *models.User, company models.Company, email string) (*CompanyPortalCredential, error) {
	now := date.Now(ctx)
	invited, err := db.SelectOne[bool](ctx, `select exists(select 1 from staff_invitations
		where lower(email) = ? and accepted_at is null and revoked_at is null and expires_at > ?)
		or exists(select 1 from partner_invitations where lower(email) = ? and accepted_at is null and expires_at > ?)`,
		email, now, email, now)
	if err != nil {
		return nil, err
	}
	if invited {
		return nil, ErrCompanyPortalOtherKind
	}
	user := models.User{Name: company.Name, Email: email, IsCompanyUser: true, EmailVerifiedAt: &now}
	credential, err := assignCompanyTemporaryPassword(ctx, &user)
	if err != nil {
		return nil, err
	}
	if err := model.Create(ctx, &user); db.IsUniqueViolation(err) {
		return nil, ErrCompanyPortalOtherKind
	} else if err != nil {
		return nil, err
	}
	link := models.CompanyUser{
		PropertyID: prop.ID, CompanyID: company.ID, UserID: user.ID, InvitedBy: actor.ID,
		Status: models.CompanyUserActive, AcceptedAt: &now,
	}
	if err := model.Create(ctx, &link); err != nil {
		return nil, err
	}
	return credential, logCompanyPortal(ctx, actor, &link, "company.portal-login-created")
}

func assignCompanyTemporaryPassword(ctx context.Context, user *models.User) (*CompanyPortalCredential, error) {
	password := rand.Text() + "-a9"
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}
	expires := date.Now(ctx).Add(staffPasswordLifetime)
	user.Password, user.TemporaryPasswordExpiresAt = hashed, &expires
	user.MustChangePassword, user.RememberToken = true, nil
	return &CompanyPortalCredential{Name: user.Name, Email: user.Email, Password: password}, nil
}

func revokeCompanyLoginTx(ctx context.Context, actor *models.User, link *models.CompanyUser) error {
	now := date.Now(ctx)
	link.Status, link.RevokedAt = models.CompanyUserRevoked, &now
	if err := model.Save(ctx, link); err != nil {
		return err
	}
	return logCompanyPortal(ctx, actor, link, "company.portal-login-removed")
}

func logCompanyPortal(ctx context.Context, actor *models.User, link *models.CompanyUser, event string) error {
	return core.LogActivity(ctx, &link.PropertyID, actor, event, "company", link.CompanyID, map[string]any{
		"company_user_id": link.ID, "user_id": link.UserID,
	})
}
