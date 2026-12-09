package kiosk

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

type EligibilityView struct {
	Eligible bool   `json:"eligible"`
	Reason   string `json:"reason,omitempty"`
}

type CheckInRoom struct {
	Number *string `json:"number"`
}

type CheckInResult struct {
	Room    CheckInRoom `json:"room"`
	KeyMode string      `json:"key_mode"`
}

type RefusalError struct {
	Status  int
	Code    string
	Message string
}

func (e *RefusalError) Error() string { return e.Message }

func CheckInShortfall(ctx context.Context, prop *models.Property, stay models.Stay) (numeric.Decimal, error) {
	return checkInShortfall(ctx, prop, stay, numeric.Decimal{})
}

func checkInShortfall(ctx context.Context, prop *models.Property, stay models.Stay, deposit numeric.Decimal) (numeric.Decimal, error) {
	required, err := collectedTaxDue(ctx, prop, stay)
	if err != nil {
		return numeric.Decimal{}, err
	}
	if stay.IsFree() {
		return numeric.FromInt(0).Round(2), nil
	}
	required = required.Add(deposit)
	if required.Sign() <= 0 {
		return numeric.FromInt(0).Round(2), nil
	}
	paid, err := unitFolioNetPaid(ctx, prop.ID, stay.ID)
	if err != nil {
		return numeric.Decimal{}, err
	}
	if paid.Cmp(required) >= 0 {
		return numeric.FromInt(0).Round(2), nil
	}
	return required.Sub(paid).Round(2), nil
}

func collectedTaxDue(ctx context.Context, prop *models.Property, stay models.Stay) (numeric.Decimal, error) {
	zero := numeric.FromInt(0).Round(2)
	if stay.IsFree() {
		return zero, nil
	}
	if companyPays, err := stayCompanyPaysCollectedTaxes(ctx, prop.ID, stay); err != nil || companyPays {
		return zero, err
	}
	taxes, err := ledger.TaxesForStay(ctx, prop, stay)
	if err != nil {
		return zero, err
	}
	collectedIDs := map[int64]bool{}
	for _, t := range taxes {
		if t.CollectAtCheckIn {
			collectedIDs[t.ID] = true
		}
	}
	if len(collectedIDs) == 0 {
		return zero, nil
	}
	if stay.IsDayUse() {
		return ledger.CollectedDayUseTaxes(ctx, prop, stay)
	}

	nights, err := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).OrderBy("date").Get(ctx)
	if err != nil {
		return zero, err
	}
	required := zero
	for _, night := range nights {
		posted, err := db.SelectOne[bool](ctx, "select exists(select 1 from folio_lines where idempotency_key = ?)", "night:"+formatInt64(night.ID))
		if err != nil {
			return zero, err
		}
		if posted {
			continue
		}
		calc, err := access.CalculateTaxes(night.Amount, 1, taxes)
		if err != nil {
			return zero, err
		}
		for _, comp := range calc.Taxes {
			if collectedIDs[comp.TaxID] {
				required = required.Add(comp.Amount)
			}
		}
	}
	return required, nil
}

func CheckEligibility(ctx context.Context, prop *models.Property, stay models.Stay) (EligibilityView, error) {
	if expired, err := IsWalkInHoldExpired(ctx, prop.ID, stay); err != nil {
		return EligibilityView{}, err
	} else if expired {
		return EligibilityView{Eligible: false, Reason: "hold_expired"}, nil
	}
	if !CheckInTimeReached(ctx, prop, stay) {
		return EligibilityView{Eligible: false, Reason: "check_in_time_not_reached"}, nil
	}
	shortfall, err := CheckInShortfall(ctx, prop, stay)
	if err != nil {
		return EligibilityView{}, err
	}
	if shortfall.Sign() > 0 {
		return EligibilityView{Eligible: false, Reason: "deposit_not_paid"}, nil
	}
	return EligibilityView{Eligible: true}, nil
}

func CheckInStay(ctx context.Context, prop *models.Property, kiosk *models.Kiosk, stay models.Stay) (CheckInResult, error) {
	if stay.Status == models.StayCheckedIn {
		room, err := StayRoomNumber(ctx, prop.ID, stay)
		if err != nil {
			return CheckInResult{}, err
		}
		return CheckInResult{Room: CheckInRoom{Number: room}, KeyMode: "pin"}, nil
	}

	if err := validateKioskCheckInGates(ctx, prop, stay); err != nil {
		return CheckInResult{}, err
	}

	checkedIn, err := ledger.TransitionStayStatus(ctx, prop, nil, stay.ID, models.StayCheckedIn)
	if err != nil {
		return CheckInResult{}, mapCheckInError(err)
	}

	now := date.Now(ctx)
	if _, err := db.Exec(ctx, "update stays set kiosk_checked_in_by_id = ?, kiosk_checked_in_at = ?, updated_at = ? where property_id = ? and id = ?",
		kiosk.ID, now, now, prop.ID, checkedIn.ID); err != nil {
		return CheckInResult{}, err
	}
	if err := core.LogActivity(ctx, new(prop.ID), nil, "kiosk.checked_in", "stay", checkedIn.ID, map[string]any{
		"kiosk_id": kiosk.ID,
	}); err != nil {
		return CheckInResult{}, err
	}

	room, err := StayRoomNumber(ctx, prop.ID, checkedIn)
	if err != nil {
		return CheckInResult{}, err
	}
	roomNum := ""
	if room != nil {
		roomNum = *room
	}
	_ = core.NotifySelfCheckedIn(ctx, prop, checkedIn, kiosk.Name, roomNum)
	return CheckInResult{Room: CheckInRoom{Number: room}, KeyMode: "pin"}, nil
}

func validateKioskCheckInGates(ctx context.Context, prop *models.Property, stay models.Stay) error {
	elig, err := CheckEligibility(ctx, prop, stay)
	if err != nil {
		return err
	}
	if elig.Reason == "check_in_time_not_reached" {
		opens := CheckInOpensAt(ctx, prop, stay).Format("15:04 on 2 Jan 2006")
		return &RefusalError{Status: 409, Code: elig.Reason, Message: "Check-in opens at " + opens + ". You can add your ID and sign your registration card now."}
	}
	if !elig.Eligible {
		return refusalForEligibility(elig.Reason)
	}
	return validateSelfCheckInCard(ctx, prop, stay)
}

func validateSelfCheckInCard(ctx context.Context, prop *models.Property, stay models.Stay) error {
	hasTerms, err := hasActiveRegistrationTermsForStay(ctx, prop, stay)
	if err != nil {
		return err
	}
	if hasTerms {
		signed, err := hasSignedRegistrationCard(ctx, prop.ID, stay.ID)
		if err != nil {
			return err
		}
		if !signed {
			return &RefusalError{Status: 409, Code: "card_required_for_check_in", Message: "Sign your registration card before checking in."}
		}
	}
	return nil
}

func refusalForEligibility(reason string) *RefusalError {
	switch reason {
	case "hold_expired":
		return &RefusalError{Status: 409, Code: "hold_expired", Message: ErrHoldExpired.Error()}
	case "deposit_not_paid":
		return &RefusalError{Status: 409, Code: "deposit_not_paid", Message: "Your required check-in payment is not complete. Pay with our team before checking in."}
	default:
		return &RefusalError{Status: 409, Code: "server_error", Message: "Check-in cannot be completed at the kiosk. Ask our team for help."}
	}
}

func mapCheckInError(err error) error {
	switch {
	case errors.Is(err, ledger.ErrNationalityRequired):
		return &RefusalError{Status: 409, Code: "nationality_required", Message: "We need your nationality to work out tourism tax. Add it on the guest details screen, then check in again."}
	case errors.Is(err, ledger.ErrArrivalNotReached):
		return &RefusalError{Status: 409, Code: "arrival_not_reached", Message: "Check-in is not open for this booking yet."}
	default:
		return &RefusalError{Status: 409, Code: "server_error", Message: "This stay could not be checked in at the kiosk. Ask our team to assign your unit and finish check-in."}
	}
}

func stayCompanyPaysCollectedTaxes(ctx context.Context, propertyID int64, stay models.Stay) (bool, error) {
	if stay.StayGroupID == nil {
		return false, nil
	}
	type row struct {
		BillingMode          models.BillingMode `db:"billing_mode"`
		CollectedTaxesPayer  *string            `db:"collected_taxes_payer"`
		CompanyPaysCollected *bool              `db:"company_pays"`
	}
	r, err := db.SelectOne[row](ctx, `
		select g.billing_mode, g.collected_taxes_payer, c.pays_collected_taxes as company_pays
		from stay_groups g left join companies c on c.id = g.company_id and c.property_id = g.property_id
		where g.property_id = ? and g.id = ?
	`, propertyID, *stay.StayGroupID)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if r.BillingMode != models.BillingMasterPays {
		return false, nil
	}
	if r.CollectedTaxesPayer != nil {
		return *r.CollectedTaxesPayer == "company", nil
	}
	return r.CompanyPaysCollected != nil && *r.CompanyPaysCollected, nil
}

func unitFolioNetPaid(ctx context.Context, propertyID, stayID int64) (numeric.Decimal, error) {
	return db.SelectOne[numeric.Decimal](ctx, `
		select coalesce(sum(case when p.refund_of_id is null then p.amount else -p.amount end), 0)
		from payments p join folios f on f.id = p.folio_id and f.property_id = p.property_id
		where p.property_id = ? and f.stay_id = ? and f.status <> 'voided' and p.status = 'completed'
	`, propertyID, stayID)
}

func formatInt64(v int64) string {
	return numeric.FromInt(v).String()
}
