package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

type OwnerShareView struct {
	UnitOwnerID  int64  `json:"unitOwnerId"`
	OwnerName    string `json:"ownerName"`
	SharePercent string `json:"sharePercent"`
}

type OwnershipPeriodView struct {
	ID                   int64            `json:"id"`
	UnitID               int64            `json:"unitId"`
	UnitName             string           `json:"unitName"`
	UnitTypeName         string           `json:"unitTypeName"`
	StartsOn             string           `json:"startsOn"`
	EndsOn               *string          `json:"endsOn"`
	ManagementFeePercent string           `json:"managementFeePercent"`
	IsCurrent            bool             `json:"isCurrent"`
	Shares               []OwnerShareView `json:"shares"`
}

type UnitOwnerDirectoryRow struct {
	ID                 int64                  `json:"id"`
	Kind               models.UnitOwnerKind   `json:"kind"`
	KindLabel          string                 `json:"kindLabel"`
	Name               string                 `json:"name"`
	IdentityNumber     *string                `json:"identityNumber"`
	Gender             *models.Gender         `json:"gender"`
	Phone              *string                `json:"phone"`
	Email              *string                `json:"email"`
	Address            *string                `json:"address"`
	RegistrationNumber *string                `json:"registrationNumber"`
	PICName            *string                `json:"picName"`
	PICIdentityNumber  *string                `json:"picIdentityNumber"`
	PICGender          *models.Gender         `json:"picGender"`
	PICPhone           *string                `json:"picPhone"`
	PICEmail           *string                `json:"picEmail"`
	Notes              *string                `json:"notes"`
	LoginEmail         *string                `json:"loginEmail"`
	LoginStatus        *models.Badge          `json:"loginStatus"`
	CanResend          bool                   `json:"canResend"`
	Bank               *MaskedBankAccountView `json:"bank"`
	BankHistory        []BankHistoryEntry     `json:"bankHistory"`
	UnitCount          int                    `json:"unitCount"`
}

type UnitOptionView struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	UnitTypeName string `json:"unitTypeName"`
}

type UnitOwnersDirectory struct {
	Owners     []UnitOwnerDirectoryRow `json:"owners"`
	Periods    []OwnershipPeriodView   `json:"periods"`
	Units      []UnitOptionView        `json:"units"`
	DefaultFee string                  `json:"defaultManagementFeePercent"`
	Today      string                  `json:"today"`
}

func LoadUnitOwnersDirectory(ctx context.Context, prop *models.Property) (UnitOwnersDirectory, error) {
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return UnitOwnersDirectory{}, err
	}
	owners, err := model.Query[models.UnitOwner]().
		WhereEq("property_id", prop.ID).WhereNull("archived_at").OrderBy("name").Get(ctx)
	if err != nil {
		return UnitOwnersDirectory{}, err
	}
	links, err := model.Query[models.UnitOwnerUser]().
		WhereEq("property_id", prop.ID).
		WhereIn("status", []any{models.OwnerLinkPending, models.OwnerLinkActive}).
		With("user").Get(ctx)
	if err != nil {
		return UnitOwnersDirectory{}, err
	}
	banks, err := model.Query[models.UnitOwnerBankAccount]().WhereEq("property_id", prop.ID).Get(ctx)
	if err != nil {
		return UnitOwnersDirectory{}, err
	}
	periods, unitOpts, shareCounts, err := loadOwnershipPeriodsAndUnits(ctx, prop, owners)
	if err != nil {
		return UnitOwnersDirectory{}, err
	}

	linkByOwner := make(map[int64]models.UnitOwnerUser, len(links))
	for _, l := range links {
		linkByOwner[l.UnitOwnerID] = l
	}
	bankByOwner := make(map[int64]models.UnitOwnerBankAccount, len(banks))
	for _, b := range banks {
		bankByOwner[b.UnitOwnerID] = b
	}

	rows := make([]UnitOwnerDirectoryRow, 0, len(owners))
	for _, o := range owners {
		rows = append(rows, buildOwnerDirectoryRow(ctx, prop.ID, o, linkByOwner, bankByOwner, shareCounts))
	}

	return UnitOwnersDirectory{
		Owners: rows, Periods: periods, Units: unitOpts,
		DefaultFee: setting.OwnerDefaultManagementFeePercent.Round(2).String(),
		Today:      prop.BusinessDate.String(),
	}, nil
}

func buildOwnerDirectoryRow(
	ctx context.Context,
	propertyID int64,
	o models.UnitOwner,
	linkByOwner map[int64]models.UnitOwnerUser,
	bankByOwner map[int64]models.UnitOwnerBankAccount,
	shareCounts map[int64]int,
) UnitOwnerDirectoryRow {
	row := UnitOwnerDirectoryRow{
		ID: o.ID, Kind: o.Kind, KindLabel: o.Kind.Label(), Name: o.Name,
		IdentityNumber: o.IdentityNumber, Gender: o.Gender, Phone: o.Phone, Email: o.Email, Address: o.Address,
		RegistrationNumber: o.RegistrationNumber, PICName: o.PICName, PICIdentityNumber: o.PICIdentityNumber,
		PICGender: o.PICGender, PICPhone: o.PICPhone, PICEmail: o.PICEmail, Notes: o.Notes,
		UnitCount: shareCounts[o.ID],
	}
	if l, ok := linkByOwner[o.ID]; ok && l.User != nil {
		row.LoginEmail = new(l.User.Email)
		badge := l.Status.Badge()
		row.LoginStatus = &badge
		row.CanResend = l.Status == models.OwnerLinkPending
	}
	if b, ok := bankByOwner[o.ID]; ok {
		// Always mask in page props; full number requires the audited reveal endpoint.
		row.Bank = &MaskedBankAccountView{
			BankName: b.BankName, AccountName: b.AccountName,
			AccountNumber: b.MaskedAccountNumber(), SwiftCode: b.SwiftCode,
		}
	}
	if hist, err := GetOwnerBankHistory(ctx, propertyID, o.ID); err == nil {
		row.BankHistory = hist
	}
	return row
}

func loadOwnershipPeriodsAndUnits(
	ctx context.Context,
	prop *models.Property,
	owners []models.UnitOwner,
) ([]OwnershipPeriodView, []UnitOptionView, map[int64]int, error) {
	unitByID, unitOpts, err := loadActiveUnitOptions(ctx, prop.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	ownerNames, err := loadPropertyOwnerNames(ctx, prop.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	periods, err := model.Query[models.UnitOwnershipPeriod]().
		WhereEq("property_id", prop.ID).OrderByDesc("starts_on").OrderByDesc("id").Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	shares, err := model.Query[models.UnitOwnershipShare]().
		WhereEq("property_id", prop.ID).OrderBy("unit_owner_id").Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}

	sharesByPeriod := map[int64][]OwnerShareView{}
	for _, s := range shares {
		sharesByPeriod[s.PeriodID] = append(sharesByPeriod[s.PeriodID], OwnerShareView{
			UnitOwnerID: s.UnitOwnerID, OwnerName: ownerNames[s.UnitOwnerID], SharePercent: s.SharePercent.Round(2).String(),
		})
	}
	periodViews, counts := assemblePeriodViews(prop.BusinessDate, periods, unitByID, sharesByPeriod, len(owners))
	return periodViews, unitOpts, counts, nil
}

func loadActiveUnitOptions(ctx context.Context, propertyID int64) (map[int64]models.Unit, []UnitOptionView, error) {
	units, err := model.Query[models.Unit]().
		WhereEq("property_id", propertyID).WhereNull("archived_at").With("unit_type").OrderBy("position").OrderBy("name").Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	unitByID := make(map[int64]models.Unit, len(units))
	opts := make([]UnitOptionView, 0, len(units))
	for _, u := range units {
		unitByID[u.ID] = u
		utName := ""
		if u.UnitType != nil {
			utName = u.UnitType.Name
		}
		opts = append(opts, UnitOptionView{ID: u.ID, Name: u.Name, UnitTypeName: utName})
	}
	return unitByID, opts, nil
}

func loadPropertyOwnerNames(ctx context.Context, propertyID int64) (map[int64]string, error) {
	allOwners, err := model.Query[models.UnitOwner]().WhereEq("property_id", propertyID).Get(ctx)
	if err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(allOwners))
	for _, o := range allOwners {
		names[o.ID] = o.Name
	}
	return names, nil
}

func assemblePeriodViews(
	bizDate date.Date,
	periods []models.UnitOwnershipPeriod,
	unitByID map[int64]models.Unit,
	sharesByPeriod map[int64][]OwnerShareView,
	ownerCount int,
) ([]OwnershipPeriodView, map[int64]int) {
	activeUnitsByOwner := map[int64]map[int64]bool{}
	views := make([]OwnershipPeriodView, 0, len(periods))
	for _, p := range periods {
		u := unitByID[p.UnitID]
		utName := ""
		if u.UnitType != nil {
			utName = u.UnitType.Name
		}
		var endsStr *string
		if p.EndsOn != nil {
			s := p.EndsOn.String()
			endsStr = &s
		}
		current := p.CoversDate(bizDate)
		if current {
			for _, s := range sharesByPeriod[p.ID] {
				if activeUnitsByOwner[s.UnitOwnerID] == nil {
					activeUnitsByOwner[s.UnitOwnerID] = map[int64]bool{}
				}
				activeUnitsByOwner[s.UnitOwnerID][p.UnitID] = true
			}
		}
		views = append(views, OwnershipPeriodView{
			ID: p.ID, UnitID: p.UnitID, UnitName: u.Name, UnitTypeName: utName,
			StartsOn: p.StartsOn.String(), EndsOn: endsStr,
			ManagementFeePercent: p.ManagementFeePercent.Round(2).String(),
			IsCurrent:            current, Shares: sharesByPeriod[p.ID],
		})
	}
	counts := make(map[int64]int, ownerCount)
	for ownerID, unitSet := range activeUnitsByOwner {
		counts[ownerID] = len(unitSet)
	}
	return views, counts
}

type OTACommissionRow struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Percent string `json:"percent"`
}

type UnitOwnerConfigurationView struct {
	ShowAmounts          bool                `json:"showAmounts"`
	RevenueBase          string              `json:"revenueBase"`
	DefaultManagementFee string              `json:"defaultManagementFeePercent"`
	RevenueBaseOptions   []models.EnumOption `json:"revenueBaseOptions"`
	OTASources           []OTACommissionRow  `json:"otaSources"`
}

func LoadUnitOwnerConfiguration(ctx context.Context, prop *models.Property) (UnitOwnerConfigurationView, error) {
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return UnitOwnerConfigurationView{}, err
	}
	sources, err := db.Select[models.BookingSource](ctx, `
		select * from booking_sources
		where property_id = ? and type = 'ota' and deleted_at is null
		order by sort_order asc, name asc
	`, prop.ID)
	if err != nil {
		return UnitOwnerConfigurationView{}, err
	}

	rows := make([]OTACommissionRow, 0, len(sources))
	for _, s := range sources {
		rows = append(rows, OTACommissionRow{
			ID:      s.ID,
			Name:    s.Name,
			Percent: s.OTACommissionPercent.Round(2).String(),
		})
	}

	return UnitOwnerConfigurationView{
		ShowAmounts:          setting.UnitOwnerShowAmounts,
		RevenueBase:          string(setting.OwnerRevenueBase),
		DefaultManagementFee: setting.OwnerDefaultManagementFeePercent.Round(2).String(),
		RevenueBaseOptions:   models.OwnerRevenueBaseOptions(),
		OTASources:           rows,
	}, nil
}
