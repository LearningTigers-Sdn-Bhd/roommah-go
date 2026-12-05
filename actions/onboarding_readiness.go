package actions

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

type onboardingReadiness struct {
	Basics     bool
	UnitTypes  bool
	Units      bool
	Rates      bool
	Payments   bool
	CheckIn    bool
	HouseRules bool
	DoorLocks  bool
	Channels   bool
}

func loadOnboardingReadiness(ctx context.Context, propertyID int64) (onboardingReadiness, error) {
	return db.SelectOne[onboardingReadiness](ctx, `
		with active_types as (
			select id from unit_types where property_id = ? and archived_at is null
		)
		select
			p.property_type is not null and trim(p.name) <> ''
				and trim(coalesce(p.address_line1, '')) <> '' and trim(coalesce(p.city, '')) <> ''
				and s.id is not null as basics,
			exists(select 1 from active_types) as unit_types,
			not exists(select 1 from active_types t where not exists(
				select 1 from units u where u.property_id = p.id and u.unit_type_id = t.id
					and u.archived_at is null and u.status = 'available'
			)) as units,
			not exists(select 1 from active_types t where not exists(
				select 1 from rate_plans r where r.property_id = p.id and r.unit_type_id = t.id
					and r.archived_at is null and r.active and r.nightly_rate > 0 and not r.is_complimentary
			)) as rates,
			exists(select 1 from payment_methods m where m.property_id = p.id and m.active
				and m.type in ('cash', 'card', 'bank_transfer', 'e_wallet')) as payments,
			coalesce(s.check_in_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'
				and s.check_out_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$', false) as check_in,
			exists(select 1 from registration_card_terms t where t.property_id = p.id and t.is_active
				and exists(select 1 from registration_card_term_items i where i.terms_id = t.id)) as house_rules,
			exists(select 1 from door_lock_connections d where d.property_id = p.id and d.enabled
				and exists(select 1 from door_locks l where l.property_id = p.id and l.unit_id is not null)) as door_locks,
			exists(select 1 from channel_connections c where c.property_id = p.id and c.status = 'active') as channels
		from properties p left join property_settings s on s.property_id = p.id where p.id = ?
	`, propertyID, propertyID)
}

func onboardingSteps(c onboardingReadiness) []OnboardingStepView {
	return []OnboardingStepView{
		{Key: models.OnboardingBasics, Title: "Property details", Description: "Confirm your property type, name and address.", SettingsPath: "/settings/property", Required: true, Ready: c.Basics},
		{Key: models.OnboardingUnitTypes, Title: "Unit types", Description: "Add the types of accommodation you offer, with their guest capacities.", SettingsPath: "/unit-types", Required: true, Ready: c.UnitTypes},
		{Key: models.OnboardingUnits, Title: "Units", Description: "Add at least one available unit for each unit type.", SettingsPath: "/units", Required: true, Ready: c.Units},
		{Key: models.OnboardingRates, Title: "Nightly rates", Description: "Create an active paid rate plan for each unit type. Use the rate calendar for date-specific changes.", SettingsPath: "/rates/plans", Required: true, Ready: c.Rates},
		{Key: models.OnboardingTaxes, Title: "Taxes", Description: "Review the taxes in Catalogues. Enable only the taxes that apply to your property.", SettingsPath: "/settings/catalogues#taxes", Required: true, Ready: true},
		{Key: models.OnboardingPayments, Title: "Payment methods", Description: "Keep at least one way to accept a guest payment and confirm your enabled methods.", SettingsPath: "/settings/catalogues#payment-methods", Required: true, Ready: c.Payments},
		{Key: models.OnboardingCheckIn, Title: "Check-in and check-out", Description: "Confirm the local times guests can arrive and must leave.", SettingsPath: "/settings/property#check-in", Required: true, Ready: c.CheckIn},
		{Key: models.OnboardingHouseRules, Title: "House rules", Description: "Review the terms and checklist your guests will see before arrival.", SettingsPath: "/settings/registration-card", Required: true, Ready: c.HouseRules},
		{Key: models.OnboardingDoorLocks, Title: "Door locks", Description: "If door locks are enabled for your property, connect a lock and assign it to a unit. Passcodes become available after approval.", SettingsPath: "/settings/door-locks", Ready: c.DoorLocks},
		{Key: models.OnboardingChannels, Title: "Booking channels", Description: "Plan which booking channels to connect after approval. You can skip this step and finish setup.", Ready: c.Channels},
	}
}

func onboardingStepLocked(key models.OnboardingStep, complete map[models.OnboardingStep]bool) bool {
	switch key {
	case models.OnboardingBasics:
		return false
	case models.OnboardingUnits, models.OnboardingRates, models.OnboardingDoorLocks:
		return !complete[models.OnboardingUnitTypes]
	default:
		return !complete[models.OnboardingBasics]
	}
}
