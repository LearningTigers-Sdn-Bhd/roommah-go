package models

import (
	"time"

	"go.laravel.com/numeric"
)

type BookingWebsiteMode string

const (
	BookingMicrosite BookingWebsiteMode = "microsite"
	BookingAPIOnly   BookingWebsiteMode = "api"
)

type GatewayMode string

const (
	GatewayTest GatewayMode = "test"
	GatewayLive GatewayMode = "live"
)

type BookingTemplate string

const (
	BookingClassic   BookingTemplate = "classic"
	BookingEditorial BookingTemplate = "editorial"
)

func BookingTemplateOptions() []EnumOption {
	return []EnumOption{
		{Value: string(BookingClassic), Label: "Classic"},
		{Value: string(BookingEditorial), Label: "Editorial"},
	}
}

type BookingWebsiteSetting struct {
	ConciergeSecurityDeposit *numeric.Decimal   `db:"-" json:"-"`
	HeroImageMIME            string             `json:"-"`
	ID                       int64              `json:"-"`
	PropertyID               int64              `json:"-"`
	Mode                     BookingWebsiteMode `json:"mode"`
	Published                bool               `json:"published"`
	PaymentMode              GatewayMode        `json:"payment_mode"`
	DepositPercent           numeric.Decimal    `json:"deposit_percent"`
	CancellationDays         int                `json:"cancellation_days"`
	CancellationPercent      numeric.Decimal    `json:"cancellation_percent"`
	Title                    string             `json:"title"`
	Description              string             `json:"description"`
	Template                 BookingTemplate    `json:"template"`
	HeroURL                  string             `json:"hero_url"`
	SEOTitle                 string             `json:"seo_title"`
	SEODescription           string             `json:"seo_description"`
	CreatedAt                time.Time          `json:"-"`
	UpdatedAt                time.Time          `json:"-"`
}
