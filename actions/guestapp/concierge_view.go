package guestapp

import (
	"context"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/actions/doorlocks"
	"app/actions/ledger"
	"app/models"
)

type ConciergeWifiItem struct {
	ID       int64   `json:"id"`
	SSID     string  `json:"ssid"`
	Password *string `json:"password,omitempty"`
	Note     *string `json:"note,omitempty"`
	IsMain   bool    `json:"isMain"`
}

type ConciergeFolioLine struct {
	ServiceDate string `json:"serviceDate"`
	Description string `json:"description"`
	Amount      string `json:"amount"`
	State       string `json:"state"`
}

type ConciergeFolioView struct {
	Currency       string               `json:"currency"`
	FolioNumber    *string              `json:"folioNumber"`
	InvoiceNumber  *string              `json:"invoiceNumber"`
	Balance        string               `json:"balance"`
	ProjectedTotal string               `json:"projectedTotal"`
	IsClosed       bool                 `json:"isClosed"`
	Lines          []ConciergeFolioLine `json:"lines"`
}

type GuestConciergeView struct {
	ConciergeGuide
	IsActiveStay bool                        `json:"isActiveStay"`
	IsCheckedOut bool                        `json:"isCheckedOut"`
	Stay         map[string]any              `json:"stay"`
	DoorCode     doorlocks.GuestDoorCodeView `json:"doorCode"`
	WifiNetworks []ConciergeWifiItem         `json:"wifiNetworks"`
	Folio        ConciergeFolioView          `json:"folio"`
	Links        map[string]string           `json:"links"`
}

func BuildGuestConciergeView(ctx context.Context, prop *models.Property, stay models.Stay, expiresAt time.Time) (GuestConciergeView, error) {
	guide, err := BuildConciergeGuide(ctx, prop)
	if err != nil {
		return GuestConciergeView{}, err
	}

	if stay.IsDayUse() && stay.DayUseStart != nil && stay.DayUseEnd != nil {
		guide.CheckInTime = models.ClockLabel(*stay.DayUseStart)
		guide.CheckOutTime = models.ClockLabel(*stay.DayUseEnd)
	}
	isActive := stay.Status == models.StayConfirmed || stay.Status == models.StayCheckedIn
	isCheckedOut := stay.Status == models.StayCheckedOut

	doorCode := doorlocks.GuestDoorCodeView{Status: "none"}
	wifi := []ConciergeWifiItem{}
	links := map[string]string{}

	if isActive {
		doorCode = doorlocks.DecryptStayActivePasscode(ctx, prop, stay)
		wifi, err = loadGuestWifiNetworks(ctx, prop.ID)
		if err != nil {
			return GuestConciergeView{}, err
		}
		links = buildConciergeSubLinks(ctx, prop.Code, stay.ID, expiresAt)
	}

	folioView, err := buildConciergeFolio(ctx, prop, &stay)
	if err != nil {
		return GuestConciergeView{}, err
	}

	return GuestConciergeView{
		ConciergeGuide: guide,
		IsActiveStay:   isActive,
		IsCheckedOut:   isCheckedOut,
		Stay:           formatConciergeStay(stay),
		DoorCode:       doorCode,
		WifiNetworks:   wifi,
		Folio:          folioView,
		Links:          links,
	}, nil
}

func loadGuestWifiNetworks(ctx context.Context, propertyID int64) ([]ConciergeWifiItem, error) {
	rows, err := model.Query[models.PropertyWifiNetwork]().
		WhereEq("property_id", propertyID).WhereEq("is_active", true).
		OrderByDesc("is_main").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ConciergeWifiItem, len(rows))
	for i, row := range rows {
		var pass *string
		if row.PasswordEncrypted != nil && *row.PasswordEncrypted != "" {
			if plain, decErr := crypt.DecryptString(ctx, *row.PasswordEncrypted); decErr == nil {
				pass = &plain
			}
		}
		out[i] = ConciergeWifiItem{
			ID: row.ID, SSID: row.SSID, Password: pass, Note: row.Note, IsMain: row.IsMain,
		}
	}
	return out, nil
}

func buildConciergeFolio(ctx context.Context, prop *models.Property, stay *models.Stay) (ConciergeFolioView, error) {
	stmt, err := ledger.BuildFolioStatement(ctx, prop, stay)
	if err != nil {
		return ConciergeFolioView{}, err
	}
	bal := "0.00"
	if stmt.Balance != nil {
		bal = *stmt.Balance
	}
	lines := make([]ConciergeFolioLine, 0, len(stmt.Rows))
	for _, row := range stmt.Rows {
		lines = append(lines, ConciergeFolioLine{
			ServiceDate: row.ServiceDate,
			Description: row.Description,
			Amount:      row.Amount,
			State:       row.State,
		})
	}
	return ConciergeFolioView{
		Currency:       stmt.Currency,
		FolioNumber:    stmt.Number,
		InvoiceNumber:  stmt.InvoiceNumber,
		Balance:        bal,
		ProjectedTotal: stmt.ProjectedTotal,
		IsClosed:       stmt.IsClosed,
		Lines:          lines,
	}, nil
}

func buildConciergeSubLinks(ctx context.Context, code string, stayID int64, expiresAt time.Time) map[string]string {
	links := map[string]string{}
	if pre, err := urls.TemporarySignedRouteUntil(ctx, "guest.pre-check-in.show", expiresAt, "code", code, "stay", stayID); err == nil {
		links["preCheckIn"] = pre
	}
	if card, err := urls.TemporarySignedRouteUntil(ctx, "guest.registration-card.show", expiresAt, "code", code, "stay", stayID); err == nil {
		links["registrationCard"] = card
	}
	return links
}

func formatConciergeStay(stay models.Stay) map[string]any {
	guestName, unitName, unitTypeName := "", "", ""
	if stay.Guest != nil {
		guestName = stay.Guest.Name
	}
	if stay.Unit != nil {
		unitName = stay.Unit.Name
	}
	if stay.UnitType != nil {
		unitTypeName = stay.UnitType.Name
	}
	return map[string]any{
		"reference":     stay.Reference,
		"shortCode":     stay.ShortCode,
		"guestName":     guestName,
		"unitName":      unitName,
		"unitTypeName":  unitTypeName,
		"arrivalDate":   stay.ArrivalDate.String(),
		"departureDate": stay.DepartureDate.String(),
		"nights":        stay.ArrivalDate.DaysUntil(stay.DepartureDate),
		"adults":        stay.Adults,
		"children":      stay.Children,
		"status":        stay.Status.Badge(),
	}
}
