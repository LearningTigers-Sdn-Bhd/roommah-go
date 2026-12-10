package adminproperties

import (
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/actions/platform"
	"app/features"
	"app/models"
)

// Shell is what every per-property admin page needs for its header and tab bar.
type Shell struct {
	Code           string                  `json:"code"`
	Name           string                  `json:"name"`
	Status         models.Badge            `json:"status"`
	Type           string                  `json:"type"`
	City           *string                 `json:"city"`
	Partner        *string                 `json:"partner"`
	StaffCount     int64                   `json:"staff_count"`
	ChannelsOn     bool                    `json:"channels_on"`
	ChatAPIOn      bool                    `json:"chat_api_on"`
	CanReview      bool                    `json:"can_review"`
	Suspended      bool                    `json:"suspended"`
	CanInviteOwner bool                    `json:"can_invite_owner"`
	SupportStaff   []platform.SupportStaff `json:"support_staff"`
	SupportMoney   bool                    `json:"support_money"`
}

// BuildShell reads the small amount of data the header and tabs show.
func BuildShell(r *web.Request, p *models.Property) (Shell, error) {
	shell := Shell{
		Code: p.Code, Name: p.Name, Status: p.Status.Badge(), Type: typeLabel(p), City: p.City,
		CanReview: p.Status == models.PropertyPendingApproval, Suspended: p.Status == models.PropertySuspended,
	}
	shell.SupportStaff = []platform.SupportStaff{}
	if !shell.Suspended {
		staff, err := platform.SupportTargets(r, p.ID)
		if err != nil {
			return shell, err
		}
		shell.SupportStaff = staff
		money, err := db.Select[bool](r, `select allow_support_money_corrections from property_settings where property_id = ?`, p.ID)
		if err != nil {
			return shell, err
		}
		shell.SupportMoney = len(money) > 0 && money[0]
	}
	if p.PartnerID != nil {
		partner, err := model.Find[models.Partner](r, *p.PartnerID)
		if err != nil {
			return shell, err
		}
		shell.Partner = &partner.Name
	}
	counts, err := db.Select[struct {
		Staff       int64 `db:"staff"`
		ActiveOwner bool  `db:"active_owner"`
	}](r, `select
		(select count(distinct user_id) from property_memberships where property_id = ? and deactivated_at is null) as staff,
		exists (select 1 from property_memberships m join roles ro on ro.id = m.role_id and ro.property_id = m.property_id
			where m.property_id = ? and m.deactivated_at is null and ro.default_role = ?) as active_owner`,
		p.ID, p.ID, models.RoleOwner)
	if err != nil || len(counts) == 0 {
		return shell, err
	}
	shell.StaffCount = counts[0].Staff
	shell.CanInviteOwner = !counts[0].ActiveOwner && !shell.Suspended
	if shell.ChannelsOn, err = feature.For(p).Active(r, features.ChannelManager); err != nil {
		return shell, err
	}
	shell.ChatAPIOn, err = aiassistant.IsAllowed(r, p, models.AIScopeAPI)
	return shell, err
}
