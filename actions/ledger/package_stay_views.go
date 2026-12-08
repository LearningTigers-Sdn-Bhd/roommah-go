package ledger

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

type StayPackageItem struct {
	LegOrder           int     `json:"legOrder"`
	Kind               string  `json:"kind"` // "seller", "partner", "external"
	StayID             *int64  `json:"stayId,omitempty"`
	PropertyName       string  `json:"propertyName"`
	Reference          string  `json:"reference,omitempty"`
	ConfirmationNumber *string `json:"confirmationNumber,omitempty"`
	ArrivalDate        string  `json:"arrivalDate"`
	DepartureDate      string  `json:"departureDate"`
	Status             string  `json:"status,omitempty"`
	URL                *string `json:"url,omitempty"`
	CanCancel          bool    `json:"canCancel"`
	Overlaps           bool    `json:"overlaps"`
	arrival            date.Date
	departure          date.Date
	live               bool
}

type StayPackageCard struct {
	PackageGroupID string            `json:"packageGroupId"`
	PackageName    string            `json:"packageName"`
	Stays          []StayPackageItem `json:"stays"`
	CancelURL      string            `json:"cancelUrl"`
}

type StayPackageTag struct {
	PackageName string `json:"packageName"`
	SummaryLine string `json:"summaryLine"`
}

func BuildStayPackageCard(ctx context.Context, prop *models.Property, actor *models.User, stayID int64) (*StayPackageCard, error) {
	own, err := model.Query[models.PackageStay]().WhereEq("property_id", prop.ID).WhereEq("stay_id", stayID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	viewable, err := packageViewableProperties(ctx, prop.ID, actor)
	if err != nil {
		return nil, err
	}
	links, err := model.Query[models.PackageStay]().WhereEq("package_group_id", own.PackageGroupID).
		WhereIn("property_id", viewable).OrderBy("leg_order").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	var externals []models.PackageExternalLeg
	pkgName := "Package"
	if slices.Contains(viewable, own.SellingPropertyID) {
		externals, err = packageExternalLegs(ctx, own)
		if err != nil {
			return nil, err
		}
		pkgName = packagePlanName(ctx, own)
	}
	items, err := assemblePackageCardItems(ctx, actor, links, externals)
	if err != nil {
		return nil, err
	}
	markOverlappingPackageItems(items)
	return &StayPackageCard{
		PackageGroupID: own.PackageGroupID,
		PackageName:    pkgName,
		Stays:          items,
		CancelURL:      fmt.Sprintf("/p/%s/stays/%d/package/cancel-linked", prop.Code, stayID),
	}, nil
}

func assemblePackageCardItems(ctx context.Context, actor *models.User, links []models.PackageStay, externals []models.PackageExternalLeg) ([]StayPackageItem, error) {
	items := make([]StayPackageItem, 0, len(links)+len(externals))
	for _, link := range links {
		s, err := model.Query[models.Stay]().WhereEq("property_id", link.PropertyID).WhereEq("id", link.StayID).First(ctx)
		if err != nil {
			return nil, err
		}
		if s.Status == models.StayCancelled {
			continue
		}
		p, err := model.Find[models.Property](ctx, link.PropertyID)
		if err != nil {
			return nil, err
		}
		url := fmt.Sprintf("/p/%s/stays/%d", p.Code, s.ID)
		canCancel := false
		if link.Role == models.PackageStayPartner && s.Status == models.StayConfirmed {
			if ok, err := core.UserHasPropertyPermission(ctx, p.ID, actor.ID, models.PermReservationsManage); err == nil && ok {
				canCancel = true
			}
		}
		items = append(items, StayPackageItem{
			LegOrder: link.LegOrder, Kind: string(link.Role), StayID: new(s.ID),
			PropertyName: p.Name, Reference: s.Reference,
			ArrivalDate: s.ArrivalDate.String(), DepartureDate: s.DepartureDate.String(),
			Status: string(s.Status), URL: &url, CanCancel: canCancel,
			arrival: s.ArrivalDate, departure: s.DepartureDate, live: s.Status != models.StayCancelled && s.Status != models.StayNoShow,
		})
	}
	for _, ext := range externals {
		items = append(items, StayPackageItem{
			LegOrder: ext.LegOrder, Kind: "external", PropertyName: ext.HotelName,
			ConfirmationNumber: ext.ConfirmationNumber,
			ArrivalDate:        ext.ArrivalDate.String(), DepartureDate: ext.DepartureDate.String(),
			arrival: ext.ArrivalDate, departure: ext.DepartureDate, live: true,
		})
	}
	slices.SortFunc(items, func(a, b StayPackageItem) int { return a.LegOrder - b.LegOrder })
	return items, nil
}

func markOverlappingPackageItems(items []StayPackageItem) {
	for i := range items {
		if !items[i].live {
			continue
		}
		for j := range items {
			if items[i].LegOrder == items[j].LegOrder || !items[j].live {
				continue
			}
			if items[i].arrival.Before(items[j].departure) && items[j].arrival.Before(items[i].departure) {
				items[i].Overlaps = true
				break
			}
		}
	}
}

func PackageStayTagsForStays(ctx context.Context, propertyID int64, actor *models.User, stayIDs []int64) (map[int64]StayPackageTag, error) {
	if len(stayIDs) == 0 {
		return nil, nil
	}
	links, err := db.Select[models.PackageStay](ctx, `
		select * from package_stays where property_id = ? and stay_id = any(?)
	`, propertyID, stayIDs)
	if err != nil {
		return nil, err
	}
	if len(links) == 0 {
		return nil, nil
	}
	viewable, err := packageViewableProperties(ctx, propertyID, actor)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]StayPackageTag, len(links))
	for _, link := range links {
		if !slices.Contains(viewable, link.SellingPropertyID) {
			out[link.StayID] = StayPackageTag{PackageName: "Package"}
			continue
		}
		pkgName := packagePlanName(ctx, link)
		if link.Role == models.PackageStayPartner {
			sellerStay, _ := model.Query[models.Stay]().WhereEq("property_id", link.SellingPropertyID).WhereEq("id", link.SellingStayID).First(ctx)
			sellerProp, _ := model.Find[models.Property](ctx, link.SellingPropertyID)
			out[link.StayID] = StayPackageTag{
				PackageName: pkgName,
				SummaryLine: fmt.Sprintf("Unit billed at %s · %s", sellerProp.Name, sellerStay.Reference),
			}
			continue
		}
		others := otherPackageLegNames(ctx, link, viewable)
		line := ""
		if len(others) > 0 {
			line = "Also at " + strings.Join(others, ", ")
		}
		out[link.StayID] = StayPackageTag{PackageName: pkgName, SummaryLine: line}
	}
	return out, nil
}

func otherPackageLegNames(ctx context.Context, sellerLink models.PackageStay, viewable []int64) []string {
	type namedLeg struct {
		order int
		name  string
	}
	var legs []namedLeg
	partners, _ := model.Query[models.PackageStay]().WhereEq("package_group_id", sellerLink.PackageGroupID).WhereEq("role", models.PackageStayPartner).WhereIn("property_id", viewable).Get(ctx)
	for _, p := range partners {
		st, err := model.Query[models.Stay]().WhereEq("property_id", p.PropertyID).WhereEq("id", p.StayID).First(ctx)
		if err != nil || st.Status == models.StayCancelled {
			continue
		}
		prop, err := model.Find[models.Property](ctx, p.PropertyID)
		if err == nil {
			legs = append(legs, namedLeg{order: p.LegOrder, name: prop.Name})
		}
	}
	externals, _ := packageExternalLegs(ctx, sellerLink)
	for _, e := range externals {
		legs = append(legs, namedLeg{order: e.LegOrder, name: e.HotelName})
	}
	slices.SortFunc(legs, func(a, b namedLeg) int { return a.order - b.order })
	names := make([]string, 0, len(legs))
	seen := make(map[string]bool)
	for _, l := range legs {
		if !seen[l.name] {
			seen[l.name] = true
			names = append(names, l.name)
		}
	}
	return names
}

func packagePlanName(ctx context.Context, link models.PackageStay) string {
	name, err := db.SelectOne[string](ctx, `
		select rp.name from stays s join rate_plans rp on rp.id = s.rate_plan_id and rp.property_id = s.property_id
		where s.property_id = ? and s.id = ?
	`, link.SellingPropertyID, link.SellingStayID)
	if err != nil {
		return "Package"
	}
	return name
}

func packageExternalLegs(ctx context.Context, link models.PackageStay) ([]models.PackageExternalLeg, error) {
	return model.Query[models.PackageExternalLeg]().WhereEq("property_id", link.SellingPropertyID).
		WhereEq("selling_stay_id", link.SellingStayID).OrderBy("leg_order").Get(ctx)
}

func packageViewableProperties(ctx context.Context, currentID int64, actor *models.User) ([]int64, error) {
	viewable := []int64{currentID}
	activeIDs, err := core.ActiveUserPropertyIDs(ctx, actor.ID)
	if err != nil {
		return nil, err
	}
	for _, id := range activeIDs {
		if id == currentID {
			continue
		}
		allowed, err := core.UserHasPropertyPermission(ctx, id, actor.ID, models.PermReservationsView)
		if err != nil {
			return nil, err
		}
		if allowed {
			viewable = append(viewable, id)
		}
	}
	return viewable, nil
}
