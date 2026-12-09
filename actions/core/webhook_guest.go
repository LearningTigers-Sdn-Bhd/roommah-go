package core

import "app/models"

func WebhookGuest(guest models.Guest) map[string]any {
	if guest.IsAnonymized() || guest.MergedIntoID != nil {
		return nil
	}
	country := guest.CountryCode
	if country == nil {
		country = guest.NationalityCode
	}
	return map[string]any{
		"id": guest.ID, "name": guest.Name, "email": guest.Email, "phone": guest.Phone, "country_code": country,
	}
}
