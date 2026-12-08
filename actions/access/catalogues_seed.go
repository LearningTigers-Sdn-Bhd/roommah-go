package access

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type systemCodeDef struct {
	key      string
	code     string
	name     string
	kind     models.TransactionKind
	category models.TransactionCategory
}

var malaysiaSystemCodes = []systemCodeDef{
	{models.DayUseRevenueKey, "DAY_USE", "Day use", models.TransactionCharge, models.CatUnit},
	{"unit_revenue", "UNIT", "Unit revenue", models.TransactionCharge, models.CatUnit},
	{"no_show_revenue", "NO_SHOW", "No-show revenue", models.TransactionCharge, models.CatUnit},
	{"cancellation_revenue", "CANCEL", "Cancellation revenue", models.TransactionCharge, models.CatUnit},
	{"late_checkout_revenue", "LATE_CHECKOUT", "Late checkout revenue", models.TransactionCharge, models.CatUnit},
	{"early_departure_revenue", "EARLY_DEPARTURE", "Early departure revenue", models.TransactionCharge, models.CatUnit},
	{"cleaning_revenue", "CLEANING", "Cleaning fee", models.TransactionCharge, models.CatCleaning},
	{"laundry_revenue", "LAUNDRY", "Laundry", models.TransactionCharge, models.CatLaundry},
	{"fee_revenue", "FEE", "General fee", models.TransactionCharge, models.CatFee},
	{"damage_revenue", "DAMAGE", "Damage", models.TransactionCharge, models.CatOther},
	{"sst_tax", "SST", "SST", models.TransactionTax, models.CatTax},
	{"tourism_tax", "TOURISM_TAX", "Tourism tax", models.TransactionTax, models.CatTax},
	{"cash_payment", "CASH", "Cash", models.TransactionPayment, models.CatCash},
	{"online_payment", "RM-ONLINE", "Online payments", models.TransactionPayment, models.CatCard},
	{"card_payment", "CARD", "Card", models.TransactionPayment, models.CatCard},
	{"bank_transfer_payment", "BANK_TRANSFER", "Bank transfer", models.TransactionPayment, models.CatBankTransfer},
	{"ewallet_payment", "E_WALLET", "E-wallet", models.TransactionPayment, models.CatEWallet},
	{"ota_collected_payment", "OTA_COLLECTED", "OTA collected", models.TransactionPayment, models.CatOtaCollected},
	{"direct_bill_payment", "DIRECT_BILL", "City ledger", models.TransactionPayment, models.CatDirectBill},
	{"old_system_payment", "OLD_SYSTEM", "Old system", models.TransactionPayment, models.CatOther},
	{"refund", "REFUND", "Refund", models.TransactionPayment, models.CatRefund},
	{"discount", "DISCOUNT", "Discount", models.TransactionAdjustment, models.CatDiscount},
	{"adjustment", "ADJUSTMENT", "Adjustment", models.TransactionAdjustment, models.CatAdjustment},
}

func SeedCatalogues(ctx context.Context, prop *models.Property) error {
	malaysia := strings.EqualFold(prop.CountryCode, "MY") || prop.CountryCode == ""
	codes, err := seedTransactionCodes(ctx, prop.ID, malaysia)
	if err != nil {
		return err
	}
	if err := seedStarterChargeItems(ctx, prop.ID, codes); err != nil {
		return err
	}
	if err := seedStarterPaymentMethods(ctx, prop.ID, codes); err != nil {
		return err
	}
	if err := seedStarterTaxes(ctx, prop, codes); err != nil {
		return err
	}
	if malaysia {
		if err := seedStarterDiscount(ctx, prop.ID, codes["discount"]); err != nil {
			return err
		}
	}

	return seedUnitRevenuePolicies(ctx, prop.ID)
}

func seedTransactionCodes(ctx context.Context, propertyID int64, malaysia bool) (map[string]models.TransactionCode, error) {
	byKey := map[string]models.TransactionCode{}
	for _, def := range malaysiaSystemCodes {
		if !malaysia && (def.key == "sst_tax" || def.key == "tourism_tax" || def.key == "ewallet_payment") {
			continue
		}
		existing, err := model.Query[models.TransactionCode]().
			WhereEq("property_id", propertyID).
			WhereEq("system_key", def.key).
			First(ctx)
		if err == nil {
			byKey[def.key] = existing
			continue
		}
		if !db.IsNotFound(err) {
			return nil, err
		}

		tc := models.TransactionCode{
			PropertyID: propertyID,
			SystemKey:  new(def.key),
			Code:       def.code,
			Name:       def.name,
			Kind:       def.kind,
			Category:   def.category,
			IsSystem:   true,
			Active:     true,
		}
		if err := model.Create(ctx, &tc); err != nil {
			return nil, err
		}
		byKey[def.key] = tc
	}

	return byKey, nil
}

func seedStarterChargeItems(ctx context.Context, propertyID int64, codes map[string]models.TransactionCode) error {
	keys := []string{"cleaning_revenue", "laundry_revenue", "fee_revenue", "damage_revenue"}
	for pos, key := range keys {
		tc, ok := codes[key]
		if !ok {
			continue
		}
		_, err := model.Query[models.ChargeItem]().WhereEq("transaction_code_id", tc.ID).First(ctx)
		if err == nil {
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}

		item := models.ChargeItem{
			PropertyID:        propertyID,
			TransactionCodeID: tc.ID,
			Name:              tc.Name,
			ChargingUnit:      models.ChargingPerItem,
			AllowOverride:     true,
			Position:          pos + 1,
			Active:            true,
		}
		if err := model.Create(ctx, &item); err != nil {
			return err
		}
	}

	return nil
}

func seedStarterPaymentMethods(ctx context.Context, propertyID int64, codes map[string]models.TransactionCode) error {
	defs := []struct {
		key    string
		mtype  models.PaymentMethodType
		active bool
	}{
		{"cash_payment", models.MethodCash, true},
		{"card_payment", models.MethodCard, true},
		{"bank_transfer_payment", models.MethodBankTransfer, true},
		{"ewallet_payment", models.MethodEWallet, true},
		{"ota_collected_payment", models.MethodOtaCollected, true},
		{"direct_bill_payment", models.MethodDirectBill, false},
		{"old_system_payment", models.MethodOldSystem, false},
	}

	for pos, d := range defs {
		tc, ok := codes[d.key]
		if !ok {
			continue
		}
		_, err := model.Query[models.PaymentMethodConfig]().WhereEq("transaction_code_id", tc.ID).First(ctx)
		if err == nil {
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}

		pm := models.PaymentMethodConfig{
			PropertyID:        propertyID,
			TransactionCodeID: tc.ID,
			Name:              tc.Name,
			Type:              d.mtype,
			SurchargeType:     models.SurchargeNone,
			SurchargeValue:    numeric.MustParse("0.00"),
			RequiresReference: d.mtype.RequiresReferenceByDefault(),
			Position:          pos + 1,
			Active:            d.active,
		}
		if err := model.Create(ctx, &pm); err != nil {
			return err
		}
		if !d.active {
			if _, err := db.Exec(ctx, "update payment_methods set active = false where property_id = ? and id = ?", propertyID, pm.ID); err != nil {
				return err
			}
		}
	}

	return nil
}

func seedStarterTaxes(ctx context.Context, prop *models.Property, codes map[string]models.TransactionCode) error {
	if !strings.EqualFold(prop.CountryCode, "MY") && prop.CountryCode != "" {
		return nil
	}

	unitCodes := []string{"unit_revenue", "no_show_revenue", "cancellation_revenue", "late_checkout_revenue", "early_departure_revenue"}
	presets := []models.Tax{
		{
			PropertyID:        prop.ID,
			TransactionCodeID: new(codes["sst_tax"].ID),
			Name:              "Service Tax 8%",
			Code:              "SST",
			RateType:          models.TaxRatePercent,
			Rate:              numeric.MustParse("8.00"),
			Enabled:           false,
		},
		{
			PropertyID:        prop.ID,
			TransactionCodeID: new(codes["tourism_tax"].ID),
			Name:              "Tourism Tax",
			Code:              "TTX",
			RateType:          models.TaxRateFlat,
			Rate:              numeric.MustParse("10.00"),
			ForeignGuestsOnly: true,
			CollectAtCheckIn:  true,
			CanBeWaived:       true,
			Enabled:           false,
		},
	}

	for _, preset := range presets {
		_, err := model.Query[models.Tax]().WhereEq("property_id", prop.ID).WhereEq("code", preset.Code).First(ctx)
		if err == nil {
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}
		if err := model.Create(ctx, &preset); err != nil {
			return err
		}
		// Explicitly persist disabled state because Enabled has db:",default" (true).
		if _, err := db.Exec(ctx, "update taxes set enabled = false where id = ?", preset.ID); err != nil {
			return err
		}
		keys := unitCodes
		if preset.RateType == models.TaxRatePercent {
			keys = append(keys, models.DayUseRevenueKey)
		}
		for _, uk := range keys {
			if tc, ok := codes[uk]; ok {
				_, _ = db.Exec(ctx, "insert into tax_transaction_codes (tax_id, transaction_code_id) values (?, ?) on conflict do nothing", preset.ID, tc.ID)
			}
		}
	}

	return nil
}

func seedUnitRevenuePolicies(ctx context.Context, propertyID int64) error {
	types := []models.UnitRevenuePolicyType{
		models.PolicyNoShow, models.PolicyCancellation, models.PolicyEarlyDeparture, models.PolicyLateCheckout,
	}
	for _, pt := range types {
		_, err := model.Query[models.UnitRevenuePolicy]().WhereEq("property_id", propertyID).WhereEq("policy_type", pt).First(ctx)
		if err == nil {
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}
		p := models.UnitRevenuePolicy{
			PropertyID:  propertyID,
			PolicyType:  pt,
			ChargeType:  models.PolicyFree,
			ChargeValue: numeric.MustParse("0.00"),
		}
		if err := model.Create(ctx, &p); err != nil {
			return err
		}
	}

	return nil
}
