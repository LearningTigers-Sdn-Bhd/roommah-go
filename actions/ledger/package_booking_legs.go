package ledger

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

func bookPackageLegStaysTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	planID int64,
	leg PackageBookingLegInput,
	totals []numeric.Decimal,
	reason string,
	input CreatePackageBookingInput,
	isSeller bool,
	sourceGuest *models.Guest,
	prefixNote string,
) ([]models.Stay, models.Guest, error) {
	guestID, guestName, guestEmail, guestPhone, err := prepareLegGuestTx(ctx, prop.ID, isSeller, input, sourceGuest)
	if err != nil {
		return nil, models.Guest{}, err
	}
	sourceID, err := resolveLegBookingSourceTx(ctx, prop.ID, isSeller, input.BookingSourceID)
	if err != nil {
		return nil, models.Guest{}, err
	}
	notes := input.Notes
	if prefixNote != "" {
		joined := strings.TrimSpace(prefixNote + " " + core.DerefString(input.Notes))
		notes = &joined
	}
	stays := make([]models.Stay, 0, len(leg.Lines))
	var resolvedGuest models.Guest
	for i, line := range leg.Lines {
		var acts []StayPackageActivityInput
		if isSeller && i == 0 {
			acts = leg.Activities
		}
		stayIn := CreateStayInput{
			packageLeg: true, UnitTypeID: line.UnitTypeID, RatePlanID: planID,
			BookingSourceID: sourceID, ExternalReference: input.ExternalReference,
			ArrivalDate: leg.ArrivalDate, DepartureDate: leg.DepartureDate,
			Adults: line.Adults, Children: len(line.ChildAges), ChildAges: line.ChildAges,
			OverrideTotal: new(totals[i]), OverrideReason: &reason,
			GuestID: guestID, GuestName: guestName, GuestEmail: guestEmail, GuestPhone: guestPhone,
			CreateGuestAnyway: true, Notes: notes, Remarks: input.Remarks, PackageActivities: acts,
		}
		if isSeller {
			stayIn.CompanyID = input.CompanyID
			stayIn.CreditOverrideReason = input.CreditOverrideReason
			stayIn.SalesPersonID = input.SalesPersonID
			stayIn.MarketSegmentID = input.MarketSegmentID
		}
		stay, err := createStayTx(ctx, prop, actor, stayIn)
		if err != nil {
			return nil, models.Guest{}, err
		}
		if i == 0 {
			resolvedGuest, err = model.Query[models.Guest]().WhereEq("property_id", prop.ID).WhereEq("id", stay.GuestID).First(ctx)
			if err != nil {
				return nil, models.Guest{}, err
			}
			guestID = new(resolvedGuest.ID)
		}
		stays = append(stays, stay)
	}
	if len(stays) > 1 {
		if err := attachLegStayGroupTx(ctx, prop, resolvedGuest, stays); err != nil {
			return nil, models.Guest{}, err
		}
	}
	return stays, resolvedGuest, nil
}

func prepareLegGuestTx(ctx context.Context, propertyID int64, isSeller bool, input CreatePackageBookingInput, sourceGuest *models.Guest) (*int64, string, *string, *string, error) {
	if isSeller {
		return input.GuestID, input.GuestName, input.GuestEmail, input.GuestPhone, nil
	}
	if sourceGuest == nil {
		return nil, "", nil, nil, nil
	}
	copied := models.Guest{
		PropertyID: propertyID, Name: sourceGuest.Name, Email: sourceGuest.Email, Phone: sourceGuest.Phone,
		NationalityCode: sourceGuest.NationalityCode, DateOfBirth: sourceGuest.DateOfBirth, Gender: sourceGuest.Gender,
		AddressLine1: sourceGuest.AddressLine1, City: sourceGuest.City, CountryCode: sourceGuest.CountryCode,
	}
	if err := model.Create(ctx, &copied); err != nil {
		return nil, "", nil, nil, err
	}
	return new(copied.ID), copied.Name, copied.Email, copied.Phone, nil
}

func resolveLegBookingSourceTx(ctx context.Context, propertyID int64, isSeller bool, sellerSource *int64) (*int64, error) {
	if isSeller {
		return sellerSource, nil
	}
	src, err := model.Query[models.BookingSource]().WhereEq("property_id", propertyID).WhereEq("type", models.SourceDirect).
		WhereEq("is_active", true).WhereNull("deleted_at").OrderBy("sort_order").OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return nil, ErrPartnerSourceMissing
	}
	if err != nil {
		return nil, err
	}
	return new(src.ID), nil
}

func attachLegStayGroupTx(ctx context.Context, prop *models.Property, booker models.Guest, stays []models.Stay) error {
	ref, err := NextStayReference(ctx, prop.ID, prop.Code)
	if err != nil {
		return err
	}
	name := strings.TrimSpace(booker.Name)
	grp := models.StayGroup{
		PropertyID: prop.ID, BookerID: booker.ID, Reference: ref,
		Name: core.TrimOptional(&name), BillingMode: models.BillingEachPays,
	}
	if err := model.Create(ctx, &grp); err != nil {
		return err
	}
	for i := range stays {
		if _, err := db.Exec(ctx, "update stays set stay_group_id = ?, updated_at = now() where property_id = ? and id = ?", grp.ID, prop.ID, stays[i].ID); err != nil {
			return err
		}
		stays[i].StayGroupID = new(grp.ID)
	}
	return nil
}

func linkPackageStayTx(ctx context.Context, groupID string, sellingStayID, sellingPropID, stayID, propID int64, role models.PackageStayRole, order int) error {
	row := models.PackageStay{
		PackageGroupID: groupID, SellingStayID: sellingStayID, SellingPropertyID: sellingPropID,
		StayID: stayID, PropertyID: propID, Role: role, LegOrder: order,
	}
	return model.Create(ctx, &row)
}

func CancelLinkedPackageStay(ctx context.Context, prop *models.Property, actor *models.User, fromStayID, linkedStayID int64, reason string) error {
	own, err := model.Query[models.PackageStay]().WhereEq("property_id", prop.ID).WhereEq("stay_id", fromStayID).First(ctx)
	if db.IsNotFound(err) {
		return ErrPackageStayNotLinked
	}
	if err != nil {
		return err
	}
	activeIDs, err := core.ActiveUserPropertyIDs(ctx, actor.ID)
	if err != nil {
		return err
	}
	linked, err := model.Query[models.PackageStay]().WhereIn("property_id", activeIDs).
		WhereEq("package_group_id", own.PackageGroupID).WhereEq("stay_id", linkedStayID).WhereNe("id", own.ID).First(ctx)
	if db.IsNotFound(err) {
		return ErrPartnerAccessDenied
	}
	if err != nil {
		return err
	}
	if linked.Role != models.PackageStayPartner {
		return ErrPackageStayNotPartner
	}
	canManage, err := core.UserHasPropertyPermission(ctx, linked.PropertyID, actor.ID, models.PermReservationsManage)
	if err != nil {
		return err
	}
	if !canManage {
		return ErrPartnerAccessDenied
	}
	partnerProp, err := model.Find[models.Property](ctx, linked.PropertyID)
	if err != nil {
		return err
	}
	if partnerProp.Status != models.PropertyLive {
		return ErrPartnerAccessDenied
	}
	partnerStay, err := model.Query[models.Stay]().WhereEq("property_id", partnerProp.ID).WhereEq("id", linked.StayID).First(ctx)
	if err != nil {
		return err
	}
	if partnerStay.Status != models.StayConfirmed {
		return ErrPackageNothingToCancel
	}
	fromStay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", fromStayID).First(ctx)
	if err != nil {
		return err
	}
	cancelReason := strings.TrimSpace(reason)
	if cancelReason == "" {
		cancelReason = fmt.Sprintf("Package cancelled at %s.", fromStay.Reference)
	}
	if _, err := CancelStay(ctx, &partnerProp, actor, partnerStay.ID, StaffCancelInput{DoNotCharge: true, Reason: cancelReason}); err != nil {
		return err
	}
	return core.LogActivity(ctx, new(prop.ID), actor, "package.linked_stay_cancelled", "stay", fromStayID, map[string]any{
		"linked_stay_id": partnerStay.ID, "partner_property_id": partnerProp.ID,
	})
}

func newPackageGroupUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
