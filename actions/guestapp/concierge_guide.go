package guestapp

import (
	"context"
	"strings"

	"go.laravel.com/model"

	"app/actions/ledger"
	"app/models"
)

type ConciergeGuide struct {
	PropertyName          string   `json:"propertyName"`
	PropertyAddress       string   `json:"propertyAddress"`
	PropertyAbout         *string  `json:"propertyAbout"`
	ContactPhone          *string  `json:"contactPhone"`
	ContactEmail          *string  `json:"contactEmail"`
	CheckInTime           string   `json:"checkInTime"`
	CheckOutTime          string   `json:"checkOutTime"`
	TimeZone              string   `json:"timeZone"`
	WelcomeMessage        *string  `json:"welcomeMessage"`
	ArrivalInstructions   *string  `json:"arrivalInstructions"`
	DepartureInstructions *string  `json:"departureInstructions"`
	HouseRules            string   `json:"houseRules"`
	HouseRuleItems        []string `json:"houseRuleItems"`
	EmergencyContact      *string  `json:"emergencyContact"`
}

func BuildConciergeGuide(ctx context.Context, prop *models.Property) (ConciergeGuide, error) {
	checkIn, checkOut, tz := loadPropertyStayTimes(ctx, prop.ID)
	settings, err := LoadConciergeSettings(ctx, prop)
	if err != nil {
		return ConciergeGuide{}, err
	}
	rulesBody, ruleItems := resolveConciergeHouseRules(ctx, prop, settings)
	return ConciergeGuide{
		PropertyName: prop.Name, PropertyAddress: formatPropertyAddress(prop), PropertyAbout: prop.About,
		ContactPhone: prop.ContactPhone, ContactEmail: prop.ContactEmail,
		CheckInTime: checkIn, CheckOutTime: checkOut, TimeZone: tz,
		WelcomeMessage: settings.WelcomeMessage, ArrivalInstructions: settings.ArrivalInstructions,
		DepartureInstructions: settings.DepartureInstructions, HouseRules: rulesBody,
		HouseRuleItems: ruleItems, EmergencyContact: settings.EmergencyContact,
	}, nil
}

func loadPropertyStayTimes(ctx context.Context, propertyID int64) (string, string, string) {
	checkIn, checkOut, tz := "15:00", "11:00", "Asia/Kuala_Lumpur"
	if ps, err := model.Query[models.PropertySetting]().WhereEq("property_id", propertyID).First(ctx); err == nil {
		if ps.CheckInTime != "" {
			checkIn = ps.CheckInTime
		}
		if ps.CheckOutTime != "" {
			checkOut = ps.CheckOutTime
		}
		if ps.TimeZone != "" {
			tz = ps.TimeZone
		}
	}
	return checkIn, checkOut, tz
}

func resolveConciergeHouseRules(ctx context.Context, prop *models.Property, settings models.PropertyConciergeSetting) (string, []string) {
	if settings.HouseRules != nil && strings.TrimSpace(*settings.HouseRules) != "" {
		return strings.TrimSpace(*settings.HouseRules), nil
	}
	terms, err := ledger.ActiveRegistrationTerms(ctx, prop)
	if err != nil {
		return "", nil
	}
	items := make([]string, len(terms.Items))
	for i, it := range terms.Items {
		items[i] = it.Label
	}
	return terms.Terms.Body, items
}

func formatPropertyAddress(prop *models.Property) string {
	var parts []string
	for _, p := range []*string{prop.AddressLine1, prop.City, prop.StateCode, prop.PostalCode} {
		if p != nil && strings.TrimSpace(*p) != "" {
			parts = append(parts, strings.TrimSpace(*p))
		}
	}
	return strings.Join(parts, ", ")
}
