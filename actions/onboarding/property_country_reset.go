package onboarding

import (
	"context"

	"go.laravel.com/db"
)

func countryTimeZone(country string) string {
	switch country {
	case "MY":
		return "Asia/Kuala_Lumpur"
	case "SG":
		return "Asia/Singapore"
	case "TH", "KH", "LA":
		return "Asia/Bangkok"
	case "ID":
		return "Asia/Jakarta"
	case "BN":
		return "Asia/Brunei"
	case "VN":
		return "Asia/Ho_Chi_Minh"
	case "PH":
		return "Asia/Manila"
	case "MM":
		return "Asia/Yangon"
	case "TL":
		return "Asia/Dili"
	default:
		return "UTC"
	}
}

func resetCountryBoundSetup(ctx context.Context, propertyID int64) error {
	for _, stmt := range []string{
		"delete from taxes where property_id=?",
		"delete from payment_methods where property_id=?",
		"delete from charge_items where property_id=?",
		"delete from transaction_codes where property_id=? and (not is_system or system_key in ('sst_tax','tourism_tax','ewallet_payment'))",
		"delete from rate_occupancy_prices where daily_rate_id in (select id from daily_rates where property_id=?)",
		"update daily_rates set amount=null,updated_at=now() where property_id=? and amount is not null",
		"update rate_plans set nightly_rate=0,extra_adult_amount=0,extra_child_amount=0,single_supplement=0 where property_id=?",
		"delete from rate_plan_stay_discounts where discount_type='amount' and rate_plan_id in (select id from rate_plans where property_id=?)",
		"update unit_revenue_policies set charge_type='free',charge_value=0 where property_id=? and charge_type='fixed'",
		"update unit_types set terms_document_id=null where property_id=?",
		"delete from registration_card_terms where property_id=?",
		"delete from terms_documents where property_id=?",
		"delete from property_onboarding_steps where property_id=? and step in ('rates','taxes','payment-methods','check-in','house-rules')",
	} {
		if _, err := db.Exec(ctx, stmt, propertyID); err != nil {
			return err
		}
	}
	return nil
}
