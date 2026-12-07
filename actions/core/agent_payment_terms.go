package core

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrAgentPaymentTerms = errors.New("Enter a deposit from 1–100%, 1–8760 hours, and 1–365 days before arrival.")

type AgentPaymentTerms struct {
	Percent int `json:"percent"`
	Hours   int `json:"hours"`
	Days    int `json:"days"`
}

func (t AgentPaymentTerms) Valid() bool {
	return t.Percent >= 1 && t.Percent <= 100 && t.Hours >= 1 && t.Hours <= 8760 && t.Days >= 1 && t.Days <= 365
}

func DefaultAgentPaymentTerms(settings models.PropertySetting) AgentPaymentTerms {
	return AgentPaymentTerms{
		Percent: settings.AgentDepositPercent, Hours: settings.AgentDepositHours, Days: settings.AgentFullPaymentDays,
	}
}

func EffectiveAgentPaymentTerms(settings models.PropertySetting, company models.Company) AgentPaymentTerms {
	terms := DefaultAgentPaymentTerms(settings)
	if company.AgentDepositPercent != nil {
		terms.Percent = *company.AgentDepositPercent
	}
	if company.AgentDepositHours != nil {
		terms.Hours = *company.AgentDepositHours
	}
	if company.AgentFullPaymentDays != nil {
		terms.Days = *company.AgentFullPaymentDays
	}
	return terms
}

func AgentPropertySettings(ctx context.Context, propertyID int64) (models.PropertySetting, error) {
	settings, err := model.Query[models.PropertySetting]().WhereEq("property_id", propertyID).First(ctx)
	if db.IsNotFound(err) {
		return models.PropertySetting{
			PropertyID: propertyID, TimeZone: "Asia/Kuala_Lumpur", CheckInTime: "15:00",
			AgentDepositPercent: 50, AgentDepositHours: 72, AgentFullPaymentDays: 30,
		}, nil
	}
	return settings, err
}

func SaveAgentPaymentTerms(ctx context.Context, prop *models.Property, actor *models.User, terms AgentPaymentTerms) error {
	if !terms.Valid() {
		return ErrAgentPaymentTerms
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `
			insert into property_settings(property_id, agent_deposit_percent, agent_deposit_hours, agent_full_payment_days)
			values (?, ?, ?, ?) on conflict(property_id) do update set agent_deposit_percent = excluded.agent_deposit_percent,
				agent_deposit_hours = excluded.agent_deposit_hours, agent_full_payment_days = excluded.agent_full_payment_days, updated_at = now()
		`, prop.ID, terms.Percent, terms.Hours, terms.Days); err != nil {
			return err
		}
		return LogActivity(ctx, &prop.ID, actor, "agent_payment_terms.updated", "property", prop.ID, map[string]any{
			"percent": terms.Percent, "hours": terms.Hours, "days": terms.Days,
		})
	})
}
