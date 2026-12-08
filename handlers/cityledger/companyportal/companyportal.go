package companyportal

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/handlers/cityledger/citycompanies"
	"app/models"
)

type updateForm struct {
	Email  *string `json:"portal_email"`
	Cutoff *int    `json:"portal_cancel_cutoff_days"`
}

func (f *updateForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Email, rule.Max(255)))
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("company")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	prop := guards.CurrentProperty(r)
	company, err := access.FindCompany(r, prop.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	link, err := access.OpenCompanyLink(r, prop.ID, company.ID)
	if err != nil {
		return web.Fail(err)
	}
	detail := citycompanies.BuildDetail(prop.Code, company)
	if err := detail.LoadCredit(r, prop.ID); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Finance/CityLedger/Companies/Portal", inertia.Props{
		"company": detail, "urls": citycompanies.CompanyURLs(prop.Code, id), "currency": prop.Currency,
		"canManage": guards.HasPermission(r, models.PermCompanyManage) && company.Status == models.CompanyActive,
		"cutoff":    company.PortalCancelCutoffDays, "login": loginView(link),
	})
}

func loginView(link *models.CompanyUser) map[string]any {
	if link == nil {
		return nil
	}
	return map[string]any{"email": link.User.Email, "status": link.Status.Label(),
		"pending": link.Status == models.CompanyUserPending, "lastSentAt": link.LastSentAt,
		"canReset": link.Status == models.CompanyUserActive && link.User.MustChangePassword && link.User.IsActive()}
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("company")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[updateForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	credential, err := access.UpdateCompanyPortal(r, prop, models.CurrentUser(r), id, form.Email, form.Cutoff)
	if err != nil {
		return RespondError(err)
	}
	return Updated(r, id, credential)
}

func Updated(r *web.Request, id int64, credential *access.CompanyPortalCredential) *web.Response {
	path := fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d/portal", guards.CurrentProperty(r).Code, id)
	if credential != nil {
		return web.JSON(map[string]any{"credential": credential, "url": path}).WithHeader("Cache-Control", "private, no-store")
	}
	if r.Header.Get("Accept") == "application/json" && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]string{"url": path})
	}
	inertia.Flash(r, "toast", "Company portal updated.")
	return web.Redirect(path)
}

func RespondError(err error) *web.Response {
	switch {
	case errors.Is(err, access.ErrCompanyPortalCutoff):
		return web.Invalid("portal_cancel_cutoff_days", err.Error())
	case errors.Is(err, access.ErrCompanyPortalEmail), errors.Is(err, access.ErrCompanyPortalOtherKind),
		errors.Is(err, access.ErrCompanyPortalUnavailable), errors.Is(err, access.ErrCompanyPortalAlreadyLinked),
		errors.Is(err, access.ErrCompanyPortalSuspended), errors.Is(err, access.ErrCompanyPortalPending),
		errors.Is(err, access.ErrCompanyPortalShared), errors.Is(err, access.ErrCompanyPortalReset):
		return web.Invalid("portal_email", err.Error())
	default:
		return web.Fail(err)
	}
}
