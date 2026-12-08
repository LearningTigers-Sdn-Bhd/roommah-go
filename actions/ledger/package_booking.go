package ledger

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

var (
	ErrPackageOverrideDenied  = errors.New("You do not have permission to override the package price.")
	ErrPackageNotFound        = errors.New("package_not_found")
	ErrSellerLegRequired      = errors.New("seller_leg_required")
	ErrPackageLegsOverlap     = errors.New("legs_overlap")
	ErrHotelNameRequired      = errors.New("hotel_name_required")
	ErrPackageLinesRequired   = errors.New("lines_required")
	ErrPartnerNotInPackage    = errors.New("partner_not_in_package")
	ErrPartnerAccessDenied    = errors.New("partner_access_denied")
	ErrPartnerSourceMissing   = errors.New("partner_source_missing")
	ErrPackageStayNotLinked   = errors.New("package_stay_not_linked")
	ErrPackageStayNotPartner  = errors.New("package_stay_not_partner")
	ErrPackageNothingToCancel = errors.New("nothing_to_cancel")
)

type PackageBookingLegInput struct {
	PropertyID         *int64                       `json:"property_id"`
	ArrivalDate        date.Date                    `json:"arrival_date"`
	DepartureDate      date.Date                    `json:"departure_date"`
	Lines              []inventory.PackageLineInput `json:"lines"`
	Activities         []StayPackageActivityInput   `json:"activities"`
	HotelName          *string                      `json:"hotel_name"`
	ConfirmationNumber *string                      `json:"confirmation_number"`
	Notes              *string                      `json:"notes"`
}

type CreatePackageBookingInput struct {
	RatePlanID           int64                        `json:"rate_plan_id"`
	Legs                 []PackageBookingLegInput     `json:"legs"`
	BookingSourceID      *int64                       `json:"booking_source_id"`
	ExternalReference    *string                      `json:"external_reference"`
	CompanyID            *int64                       `json:"company_id"`
	CreditOverrideReason *string                      `json:"credit_override_reason"`
	SalesPersonID        *int64                       `json:"sales_person_id"`
	MarketSegmentID      *int64                       `json:"market_segment_id"`
	GuestID              *int64                       `json:"guest_id"`
	GuestName            string                       `json:"guest_name"`
	GuestEmail           *string                      `json:"guest_email"`
	GuestPhone           *string                      `json:"guest_phone"`
	Notes                *string                      `json:"notes"`
	Remarks              map[models.RemarkKind]string `json:"remarks"`
	OverrideTotal        *numeric.Decimal             `json:"override_total"`
	OverrideReason       *string                      `json:"override_reason"`
	AllowOverride        bool                         `json:"-"`
}

type PackageBookingResult struct {
	PackageGroupID string
	Seller         models.Stay
	SellerStays    []models.Stay
	Partners       []models.Stay
}

func CreatePackageBooking(ctx context.Context, prop *models.Property, actor *models.User, input CreatePackageBookingInput) (PackageBookingResult, error) {
	plan, sellerIdx, partnerPlans, err := validatePackageBookingRequest(ctx, prop, actor, input)
	if err != nil {
		return PackageBookingResult{}, err
	}
	expandedLegs, err := expandPackageBookingLegs(ctx, plan, input.Legs)
	if err != nil {
		return PackageBookingResult{}, err
	}
	input.Legs = expandedLegs
	sellerLeg := input.Legs[sellerIdx]
	packageStart := input.Legs[0].ArrivalDate
	quoted, err := inventory.QuotePackageLines(ctx, plan, packageStart, sellerLeg.Lines)
	if err != nil {
		return PackageBookingResult{}, err
	}
	lineTotals := quoted.Totals
	finalTotal := quoted.Total
	if input.OverrideTotal != nil {
		lineTotals = core.AllocateDecimalByWeights(input.OverrideTotal.Round(2), quoted.Totals)
		finalTotal = input.OverrideTotal.Round(2)
	}
	result, err := db.TransactionValue(ctx, func(ctx context.Context) (PackageBookingResult, error) {
		return createPackageBookingTx(ctx, prop, actor, plan, sellerIdx, partnerPlans, lineTotals, quoted.Total, finalTotal, input)
	})
	if err != nil {
		return PackageBookingResult{}, err
	}
	for _, s := range result.SellerStays {
		publishStaffBooking(ctx, prop, actor, s)
	}
	return result, nil
}

func expandPackageBookingLegs(ctx context.Context, plan models.RatePlan, legs []PackageBookingLegInput) ([]PackageBookingLegInput, error) {
	expanded := slices.Clone(legs)
	for i, leg := range legs {
		if leg.PropertyID == nil {
			continue
		}
		lines, err := inventory.ExpandPackageBedLines(ctx, *leg.PropertyID, plan, leg.Lines)
		if err != nil {
			return nil, err
		}
		expanded[i].Lines = lines
	}
	return expanded, nil
}

func validatePackageBookingRequest(ctx context.Context, prop *models.Property, actor *models.User, input CreatePackageBookingInput) (models.RatePlan, int, map[int64]int64, error) {
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("id", input.RatePlanID).
		WhereEq("active", true).WhereNull("archived_at").First(ctx)
	if db.IsNotFound(err) || (err == nil && (!plan.IsPackage() || plan.IsDayPackage())) {
		return models.RatePlan{}, 0, nil, ErrPackageNotFound
	}
	if err != nil {
		return models.RatePlan{}, 0, nil, err
	}
	if input.OverrideTotal != nil && strings.TrimSpace(core.DerefString(input.OverrideReason)) == "" {
		return models.RatePlan{}, 0, nil, ErrReasonRequired
	}
	sellerIdx := -1
	for i, leg := range input.Legs {
		if leg.PropertyID != nil && *leg.PropertyID == prop.ID {
			if sellerIdx >= 0 {
				return models.RatePlan{}, 0, nil, ErrSellerLegRequired
			}
			sellerIdx = i
		}
	}
	if sellerIdx < 0 {
		return models.RatePlan{}, 0, nil, ErrSellerLegRequired
	}
	if input.OverrideTotal != nil {
		if !input.AllowOverride {
			return models.RatePlan{}, 0, nil, ErrPackageOverrideDenied
		}
		if !inventory.ValidDayUseAmount(*input.OverrideTotal) {
			return models.RatePlan{}, 0, nil, inventory.ErrDayUseAmount
		}
	}
	if len(input.Legs) > 30 {
		return models.RatePlan{}, 0, nil, ErrPackageLegsOverlap
	}
	partnerPlans, err := checkBookingLegs(ctx, prop, actor, plan, input.Legs)
	return plan, sellerIdx, partnerPlans, err
}

func checkBookingLegs(ctx context.Context, prop *models.Property, actor *models.User, plan models.RatePlan, legs []PackageBookingLegInput) (map[int64]int64, error) {
	activeIDs, err := core.ActiveUserPropertyIDs(ctx, actor.ID)
	if err != nil {
		return nil, err
	}
	partnerPlans, err := activePartnerPackagePlans(ctx, prop.ID, plan.ID, activeIDs)
	if err != nil {
		return nil, err
	}
	seenPartners := make(map[int64]bool)
	var prevDep *date.Date
	for _, leg := range legs {
		if !leg.DepartureDate.After(leg.ArrivalDate) || leg.ArrivalDate.DaysUntil(leg.DepartureDate) > 30 || (prevDep != nil && leg.ArrivalDate.Before(*prevDep)) {
			return nil, ErrPackageLegsOverlap
		}
		dep := leg.DepartureDate
		prevDep = &dep
		if leg.PropertyID == nil {
			if strings.TrimSpace(core.DerefString(leg.HotelName)) == "" {
				return nil, ErrHotelNameRequired
			}
			continue
		}
		if len(leg.Lines) == 0 || len(leg.Lines) > 50 {
			return nil, ErrPackageLinesRequired
		}
		if *leg.PropertyID == prop.ID {
			continue
		}
		if !slices.Contains(activeIDs, *leg.PropertyID) {
			return nil, ErrPartnerAccessDenied
		}
		if seenPartners[*leg.PropertyID] {
			return nil, ErrPartnerNotInPackage
		}
		seenPartners[*leg.PropertyID] = true
		partner, err := model.Find[models.Property](ctx, *leg.PropertyID)
		if db.IsNotFound(err) {
			return nil, ErrPartnerNotInPackage
		}
		if err != nil {
			return nil, err
		}
		if prop.PropertyGroupID == nil || partner.PropertyGroupID == nil || *partner.PropertyGroupID != *prop.PropertyGroupID {
			return nil, ErrPartnerNotInPackage
		}
		// Same gate as the partner's own booking routes (guards.EnsurePropertyIsLive).
		if partner.Status != models.PropertyLive {
			return nil, ErrPartnerNotInPackage
		}
		if _, ok := partnerPlans[partner.ID]; !ok {
			return nil, ErrPartnerNotInPackage
		}
		canManage, err := core.UserHasPropertyPermission(ctx, partner.ID, actor.ID, models.PermReservationsManage)
		if err != nil {
			return nil, err
		}
		if !canManage {
			return nil, ErrPartnerAccessDenied
		}
	}
	return partnerPlans, nil
}

func activePartnerPackagePlans(ctx context.Context, propertyID, planID int64, activeIDs []int64) (map[int64]int64, error) {
	configLegs, err := inventory.RatePlanPackageLegs(ctx, propertyID, planID)
	if err != nil {
		return nil, err
	}
	partnerPlans := make(map[int64]int64)
	for _, cl := range configLegs {
		if cl.LegPropertyID != nil && cl.PartnerRatePlanID != nil && slices.Contains(activeIDs, *cl.LegPropertyID) {
			active, err := db.SelectOne[bool](ctx, `
				select exists(select 1 from rate_plans where id = ? and property_id = ? and active = true and archived_at is null and is_complimentary)
			`, *cl.PartnerRatePlanID, *cl.LegPropertyID)
			if err != nil {
				return nil, err
			}
			if active {
				partnerPlans[*cl.LegPropertyID] = *cl.PartnerRatePlanID
			}
		}
	}
	return partnerPlans, nil
}

func createPackageBookingTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	plan models.RatePlan,
	sellerIdx int,
	partnerPlans map[int64]int64,
	lineTotals []numeric.Decimal,
	quotedTotal, finalTotal numeric.Decimal,
	input CreatePackageBookingInput,
) (PackageBookingResult, error) {
	groupUUID := newPackageGroupUUID()
	reason := "Package price"
	if input.OverrideTotal != nil {
		reason = strings.TrimSpace(core.DerefString(input.OverrideReason))
	}
	sellerStays, sellerGuest, err := bookPackageLegStaysTx(ctx, prop, actor, plan.ID, input.Legs[sellerIdx], lineTotals, reason, input, true, nil, "")
	if err != nil {
		return PackageBookingResult{}, err
	}
	primarySeller := sellerStays[0]
	for _, s := range sellerStays {
		if err := linkPackageStayTx(ctx, groupUUID, primarySeller.ID, prop.ID, s.ID, prop.ID, models.PackageStaySeller, sellerIdx+1); err != nil {
			return PackageBookingResult{}, err
		}
	}
	partners, partnerIDs, err := bookOtherPackageLegsTx(ctx, prop, actor, groupUUID, primarySeller, sellerGuest, sellerIdx, partnerPlans, input)
	if err != nil {
		return PackageBookingResult{}, err
	}
	if err := core.LogActivity(ctx, new(prop.ID), actor, "package.booked", "stay", primarySeller.ID, map[string]any{
		"rate_plan_id": plan.ID, "package_group_id": groupUUID,
		"quoted_total": quotedTotal.Round(2).String(), "total": finalTotal.Round(2).String(),
		"override_reason": core.TrimOptional(input.OverrideReason), "partner_stay_ids": partnerIDs,
	}); err != nil {
		return PackageBookingResult{}, err
	}
	return PackageBookingResult{PackageGroupID: groupUUID, Seller: primarySeller, SellerStays: sellerStays, Partners: partners}, nil
}

func bookOtherPackageLegsTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	groupUUID string,
	primarySeller models.Stay,
	sellerGuest models.Guest,
	sellerIdx int,
	partnerPlans map[int64]int64,
	input CreatePackageBookingInput,
) ([]models.Stay, []int64, error) {
	var partners []models.Stay
	var partnerIDs []int64
	for i, leg := range input.Legs {
		if i == sellerIdx {
			continue
		}
		if leg.PropertyID == nil {
			ext := models.PackageExternalLeg{
				PropertyID: prop.ID, SellingStayID: primarySeller.ID, LegOrder: i + 1,
				HotelName:   strings.TrimSpace(core.DerefString(leg.HotelName)),
				ArrivalDate: leg.ArrivalDate, DepartureDate: leg.DepartureDate,
				ConfirmationNumber: core.TrimOptional(leg.ConfirmationNumber), Notes: core.TrimOptional(leg.Notes),
			}
			if err := model.Create(ctx, &ext); err != nil {
				return nil, nil, err
			}
			continue
		}
		partnerProp, err := model.Find[models.Property](ctx, *leg.PropertyID)
		if err != nil {
			return nil, nil, err
		}
		note := fmt.Sprintf("Part of package %s (%s).", primarySeller.Reference, prop.Name)
		zeros := make([]numeric.Decimal, len(leg.Lines))
		for j := range zeros {
			zeros[j] = numeric.MustParse("0.00")
		}
		pStays, _, err := bookPackageLegStaysTx(ctx, &partnerProp, actor, partnerPlans[partnerProp.ID], leg, zeros, note, input, false, &sellerGuest, note)
		if err != nil {
			return nil, nil, err
		}
		for _, ps := range pStays {
			if err := linkPackageStayTx(ctx, groupUUID, primarySeller.ID, prop.ID, ps.ID, partnerProp.ID, models.PackageStayPartner, i+1); err != nil {
				return nil, nil, err
			}
			partners = append(partners, ps)
			partnerIDs = append(partnerIDs, ps.ID)
		}
	}
	return partners, partnerIDs, nil
}
