package adminfeatures

import (
	"go.laravel.com/web"

	"app/actions/booking"
	"app/actions/core"
	"app/models"
)

type doorLockProviders struct {
	TTLock bool `json:"ttlock"`
	ELock  bool `json:"elock"`
}

// childSettings reads the settings that sit under a feature switch, only for features that are on.
func childSettings(r *web.Request, p *models.Property, active map[string]bool) (*doorLockProviders, models.BookingWebsiteMode, error) {
	var providers *doorLockProviders
	if active["door-locks"] {
		setting, err := core.EnsurePropertySettings(r, p.ID)
		if err != nil {
			return nil, "", err
		}
		providers = &doorLockProviders{TTLock: setting.DoorLockTTLockEnabled, ELock: setting.DoorLockELockEnabled}
	}
	var mode models.BookingWebsiteMode
	if active["booking-engine"] {
		settings, err := booking.LoadBookingWebsite(r, p.ID)
		if err != nil {
			return nil, "", err
		}
		mode = settings.Mode
	}
	return providers, mode, nil
}
