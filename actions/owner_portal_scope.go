package actions

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var (
	ErrOwnerScopeNotFound    = errors.New("record not found for this owner")
	ErrOwnerInvalidMonth     = errors.New("invalid or out-of-range month")
	ErrOwnerDateRangeTooLong = errors.New("date range cannot exceed 366 days")
)

type OwnerPortalScope struct {
	PropertyID int64
	OwnerID    int64
	UserID     int64
	LinkID     int64
}

type OwnerPeriodSlice struct {
	PeriodID             int64
	UnitID               int64
	UnitName             string
	UnitTypeName         string
	StartsOn             date.Date
	EndsOn               *date.Date
	SharePercent         numeric.Decimal
	ManagementFeePercent numeric.Decimal
}

type OwnerPropertyCard struct {
	Code              string `json:"code"`
	Name              string `json:"name"`
	UnitCount         int    `json:"unitCount"`
	NightsBookedMonth int    `json:"nightsBookedThisMonth"`
}

type OwnerInvitationCard struct {
	LinkID        int64  `json:"linkId"`
	PropertyName  string `json:"propertyName"`
	UnitOwnerName string `json:"unitOwnerName"`
}

type OwnerPortalLanding struct {
	Properties  []OwnerPropertyCard   `json:"properties"`
	Invitations []OwnerInvitationCard `json:"invitations"`
}

type OwnerSwitcherItem struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type OwnerUnitCard struct {
	UnitID               int64   `json:"unitId"`
	UnitName             string  `json:"unitName"`
	UnitTypeName         string  `json:"unitTypeName"`
	Since                string  `json:"since"`
	Until                *string `json:"until"`
	SharePercent         string  `json:"sharePercent"`
	ManagementFeePercent string  `json:"managementFeePercent"`
	Current              bool    `json:"current"`
}

type OwnerDashboardStats struct {
	NightsBookedThisMonth     int     `json:"nightsBookedThisMonth"`
	OccupancyPercentThisMonth *int    `json:"occupancyPercentThisMonth"`
	ArrivalsNext7Days         int     `json:"arrivalsNext7Days"`
	AmountThisMonth           *string `json:"amountThisMonth"`
}

type OwnerDashboardView struct {
	PropertyName string              `json:"propertyName"`
	PropertyCode string              `json:"propertyCode"`
	OwnerName    string              `json:"ownerName"`
	Currency     string              `json:"currency"`
	ShowAmounts  bool                `json:"showAmounts"`
	Units        []OwnerUnitCard     `json:"units"`
	Stats        OwnerDashboardStats `json:"stats"`
	Upcoming     []OwnerStayRow      `json:"upcoming"`
}

type OwnerUnitDetailView struct {
	UnitID       int64           `json:"unitId"`
	UnitName     string          `json:"unitName"`
	UnitTypeName string          `json:"unitTypeName"`
	Currency     string          `json:"currency"`
	ShowAmounts  bool            `json:"showAmounts"`
	Periods      []OwnerUnitCard `json:"periods"`
	Upcoming     []OwnerStayRow  `json:"upcoming"`
}

func ListOwnerPropertySwitcher(ctx context.Context, userID int64) ([]OwnerSwitcherItem, error) {
	type row struct {
		Code string `db:"code"`
		Name string `db:"name"`
	}
	rows, err := db.Select[row](ctx, `
		select p.code, p.name
		from unit_owner_users uou
		join properties p on p.id = uou.property_id
		join unit_owners uo on uo.id = uou.unit_owner_id
		where uou.user_id = ? and uou.status = 'active'
		  and p.status = 'live' and uo.archived_at is null
		order by p.name asc
	`, userID)
	if err != nil {
		return nil, err
	}
	out := make([]OwnerSwitcherItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, OwnerSwitcherItem{Code: r.Code, Name: r.Name})
	}
	return out, nil
}

func ListOwnerPortalLanding(ctx context.Context, user *models.User) (OwnerPortalLanding, error) {
	links, err := model.Query[models.UnitOwnerUser]().
		WhereEq("user_id", user.ID).
		WhereIn("status", []any{models.OwnerLinkPending, models.OwnerLinkActive}).
		With("property", "unit_owner").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return OwnerPortalLanding{}, err
	}

	landing := OwnerPortalLanding{
		Properties:  []OwnerPropertyCard{},
		Invitations: []OwnerInvitationCard{},
	}
	for _, link := range links {
		if link.Property == nil || link.UnitOwner == nil {
			continue
		}
		if link.Property.Status != models.PropertyLive || link.UnitOwner.IsArchived() {
			continue
		}
		if link.Status == models.OwnerLinkPending {
			landing.Invitations = append(landing.Invitations, OwnerInvitationCard{
				LinkID:        link.ID,
				PropertyName:  link.Property.Name,
				UnitOwnerName: link.UnitOwner.Name,
			})
			continue
		}
		scope := OwnerPortalScope{
			PropertyID: link.PropertyID, OwnerID: link.UnitOwnerID, UserID: user.ID, LinkID: link.ID,
		}
		slices, _ := LoadOwnerPeriodSlices(ctx, scope)
		unitSet := map[int64]bool{}
		for _, s := range slices {
			if s.Covers(link.Property.BusinessDate) {
				unitSet[s.UnitID] = true
			}
		}
		stats, _ := computeOwnerDashboardStats(ctx, link.Property, scope, slices, false)
		landing.Properties = append(landing.Properties, OwnerPropertyCard{
			Code:              link.Property.Code,
			Name:              link.Property.Name,
			UnitCount:         len(unitSet),
			NightsBookedMonth: stats.NightsBookedThisMonth,
		})
	}
	return landing, nil
}

func LoadOwnerPeriodSlices(ctx context.Context, scope OwnerPortalScope) ([]OwnerPeriodSlice, error) {
	type row struct {
		PeriodID             int64           `db:"period_id"`
		UnitID               int64           `db:"unit_id"`
		UnitName             string          `db:"unit_name"`
		UnitTypeName         string          `db:"unit_type_name"`
		StartsOn             date.Date       `db:"starts_on"`
		EndsOn               *date.Date      `db:"ends_on"`
		SharePercent         numeric.Decimal `db:"share_percent"`
		ManagementFeePercent numeric.Decimal `db:"management_fee_percent"`
	}
	rows, err := db.Select[row](ctx, `
		select p.id as period_id, p.unit_id, u.name as unit_name, ut.name as unit_type_name,
		       p.starts_on, p.ends_on, s.share_percent, p.management_fee_percent
		from unit_ownership_shares s
		join unit_ownership_periods p on p.id = s.period_id
		join units u on u.id = p.unit_id
		join unit_types ut on ut.id = u.unit_type_id
		where s.property_id = ? and s.unit_owner_id = ?
		order by u.position asc, u.name asc, p.starts_on asc
	`, scope.PropertyID, scope.OwnerID)
	if err != nil {
		return nil, err
	}
	out := make([]OwnerPeriodSlice, 0, len(rows))
	for _, r := range rows {
		out = append(out, OwnerPeriodSlice{
			PeriodID: r.PeriodID, UnitID: r.UnitID, UnitName: r.UnitName, UnitTypeName: r.UnitTypeName,
			StartsOn: r.StartsOn, EndsOn: r.EndsOn, SharePercent: r.SharePercent, ManagementFeePercent: r.ManagementFeePercent,
		})
	}
	return out, nil
}

func (s OwnerPeriodSlice) Covers(d date.Date) bool {
	if d.Before(s.StartsOn) {
		return false
	}
	return s.EndsOn == nil || !d.After(*s.EndsOn)
}

func LoadOwnerDashboard(ctx context.Context, prop *models.Property, owner *models.UnitOwner, scope OwnerPortalScope) (OwnerDashboardView, error) {
	setting, err := EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return OwnerDashboardView{}, err
	}
	slices, err := LoadOwnerPeriodSlices(ctx, scope)
	if err != nil {
		return OwnerDashboardView{}, err
	}
	stats, err := computeOwnerDashboardStats(ctx, prop, scope, slices, setting.UnitOwnerShowAmounts)
	if err != nil {
		return OwnerDashboardView{}, err
	}
	upcoming, err := loadOwnerUpcomingStays(ctx, prop, scope, nil, 5, setting.UnitOwnerShowAmounts)
	if err != nil {
		return OwnerDashboardView{}, err
	}

	units := buildOwnerUnitCards(slices, prop.BusinessDate)
	return OwnerDashboardView{
		PropertyName: prop.Name,
		PropertyCode: prop.Code,
		OwnerName:    owner.Name,
		Currency:     prop.Currency,
		ShowAmounts:  setting.UnitOwnerShowAmounts,
		Units:        units,
		Stats:        stats,
		Upcoming:     upcoming,
	}, nil
}

func LoadOwnerUnitDetail(ctx context.Context, prop *models.Property, scope OwnerPortalScope, unitID int64) (OwnerUnitDetailView, error) {
	slices, err := LoadOwnerPeriodSlices(ctx, scope)
	if err != nil {
		return OwnerUnitDetailView{}, err
	}
	var matching []OwnerPeriodSlice
	for _, s := range slices {
		if s.UnitID == unitID {
			matching = append(matching, s)
		}
	}
	if len(matching) == 0 {
		return OwnerUnitDetailView{}, ErrOwnerScopeNotFound
	}
	setting, err := EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return OwnerUnitDetailView{}, err
	}
	upcoming, err := loadOwnerUpcomingStays(ctx, prop, scope, &unitID, 10, setting.UnitOwnerShowAmounts)
	if err != nil {
		return OwnerUnitDetailView{}, err
	}
	return OwnerUnitDetailView{
		UnitID:       unitID,
		UnitName:     matching[0].UnitName,
		UnitTypeName: matching[0].UnitTypeName,
		Currency:     prop.Currency,
		ShowAmounts:  setting.UnitOwnerShowAmounts,
		Periods:      buildOwnerUnitCards(matching, prop.BusinessDate),
		Upcoming:     upcoming,
	}, nil
}

func buildOwnerUnitCards(slices []OwnerPeriodSlice, today date.Date) []OwnerUnitCard {
	cards := make([]OwnerUnitCard, 0, len(slices))
	for _, s := range slices {
		var until *string
		if s.EndsOn != nil {
			v := s.EndsOn.String()
			until = &v
		}
		cards = append(cards, OwnerUnitCard{
			UnitID:               s.UnitID,
			UnitName:             s.UnitName,
			UnitTypeName:         s.UnitTypeName,
			Since:                s.StartsOn.String(),
			Until:                until,
			SharePercent:         s.SharePercent.Round(2).String(),
			ManagementFeePercent: s.ManagementFeePercent.Round(2).String(),
			Current:              s.Covers(today),
		})
	}
	sort.SliceStable(cards, func(i, j int) bool {
		if cards[i].Current != cards[j].Current {
			return cards[i].Current
		}
		return cards[i].UnitName < cards[j].UnitName
	})
	return cards
}

func computeOwnerDashboardStats(ctx context.Context, prop *models.Property, scope OwnerPortalScope, slices []OwnerPeriodSlice, showAmounts bool) (OwnerDashboardStats, error) {
	firstDay := monthStart(prop.BusinessDate)
	lastDay := monthEnd(prop.BusinessDate)
	nights, err := queryOwnerNightsInRange(ctx, scope, firstDay, lastDay, nil)
	if err != nil {
		return OwnerDashboardStats{}, err
	}
	blocks, err := queryOwnerBlocksInRange(ctx, scope, firstDay, lastDay)
	if err != nil {
		return OwnerDashboardStats{}, err
	}

	bookedSet := map[string]bool{}
	var totalCents int64
	for _, n := range nights {
		bookedSet[fmt.Sprintf("%d:%s", n.UnitID, n.Date.String())] = true
		totalCents += ownerShareOfNightCents(n)
	}

	ownedDays, blockedDays := countOwnedAndBlockedDays(slices, blocks, bookedSet, firstDay, lastDay)
	var occPct *int
	if denom := ownedDays - blockedDays; denom > 0 {
		pct := (len(nights)*100 + denom/2) / denom
		occPct = &pct
	}

	arrivals, err := countUpcomingOwnerArrivals(ctx, scope, prop.BusinessDate, prop.BusinessDate.AddDays(6))
	if err != nil {
		return OwnerDashboardStats{}, err
	}

	stats := OwnerDashboardStats{
		NightsBookedThisMonth:     len(nights),
		OccupancyPercentThisMonth: occPct,
		ArrivalsNext7Days:         arrivals,
	}
	if showAmounts {
		s := CentsToDecimal(totalCents).String()
		stats.AmountThisMonth = &s
	}
	return stats, nil
}

func countOwnedAndBlockedDays(slices []OwnerPeriodSlice, blocks []models.UnitBlock, booked map[string]bool, from, to date.Date) (int, int) {
	owned := map[string]bool{}
	for _, s := range slices {
		for d := from; !d.After(to); d = d.AddDays(1) {
			if s.Covers(d) {
				owned[fmt.Sprintf("%d:%s", s.UnitID, d.String())] = true
			}
		}
	}
	blocked := map[string]bool{}
	for _, b := range blocks {
		for d := b.StartsOn; !d.After(b.EndsOn); d = d.AddDays(1) {
			if d.Before(from) || d.After(to) {
				continue
			}
			k := fmt.Sprintf("%d:%s", b.UnitID, d.String())
			if owned[k] && !booked[k] {
				blocked[k] = true
			}
		}
	}
	return len(owned), len(blocked)
}

func monthStart(d date.Date) date.Date {
	return date.Date{Year: d.Year, Month: d.Month, Day: 1}
}

func monthEnd(d date.Date) date.Date {
	return monthStart(d).AddMonths(1).AddDays(-1)
}
