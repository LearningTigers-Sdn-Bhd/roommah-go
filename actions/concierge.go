package actions

import (
	"context"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/models"
)

type ConciergeSettingsInput struct {
	WelcomeMessage        *string
	ArrivalInstructions   *string
	DepartureInstructions *string
	HouseRules            *string
	EmergencyContact      *string
}

type WifiNetworkInput struct {
	SSID          string
	Password      *string
	ClearPassword bool
	Note          *string
	IsMain        bool
	IsActive      bool
}

func BuildGuestConciergeURL(ctx context.Context, prop *models.Property, stayID int64) (string, error) {
	return urls.TemporarySignedRoute(ctx, "guest.concierge.show", GuestLinkLifetime, "code", prop.Code, "stay", stayID)
}

func LoadConciergeSettings(ctx context.Context, prop *models.Property) (models.PropertyConciergeSetting, error) {
	row, err := model.Query[models.PropertyConciergeSetting]().WhereEq("property_id", prop.ID).First(ctx)
	if db.IsNotFound(err) {
		return models.PropertyConciergeSetting{PropertyID: prop.ID}, nil
	}
	return row, err
}

func SaveConciergeSettings(ctx context.Context, prop *models.Property, actor *models.User, input ConciergeSettingsInput) (models.PropertyConciergeSetting, error) {
	row, err := model.Query[models.PropertyConciergeSetting]().WhereEq("property_id", prop.ID).First(ctx)
	isNew := db.IsNotFound(err)
	if err != nil && !isNew {
		return models.PropertyConciergeSetting{}, err
	}
	if isNew {
		row = models.PropertyConciergeSetting{PropertyID: prop.ID}
	}
	row.WelcomeMessage = trimOptional(input.WelcomeMessage)
	row.ArrivalInstructions = trimOptional(input.ArrivalInstructions)
	row.DepartureInstructions = trimOptional(input.DepartureInstructions)
	row.HouseRules = trimOptional(input.HouseRules)
	row.EmergencyContact = trimOptional(input.EmergencyContact)

	if isNew {
		err = model.Create(ctx, &row)
	} else {
		err = model.Save(ctx, &row)
	}
	if err != nil {
		return models.PropertyConciergeSetting{}, err
	}
	_ = LogActivity(ctx, new(prop.ID), actor, "concierge.settings_updated", "property_concierge_setting", row.ID, nil)
	return row, nil
}

func CreateWifiNetwork(ctx context.Context, prop *models.Property, actor *models.User, input WifiNetworkInput) (models.PropertyWifiNetwork, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.PropertyWifiNetwork, error) {
		var passEnc *string
		if input.Password != nil && strings.TrimSpace(*input.Password) != "" {
			enc, err := crypt.EncryptString(ctx, strings.TrimSpace(*input.Password))
			if err != nil {
				return models.PropertyWifiNetwork{}, err
			}
			passEnc = &enc
		}
		if input.IsMain {
			if _, err := db.Exec(ctx, "update property_wifi_networks set is_main = false where property_id = ?", prop.ID); err != nil {
				return models.PropertyWifiNetwork{}, err
			}
		}
		row := models.PropertyWifiNetwork{
			PropertyID: prop.ID, SSID: strings.TrimSpace(input.SSID),
			PasswordEncrypted: passEnc, Note: trimOptional(input.Note),
			IsMain: input.IsMain, IsActive: input.IsActive,
		}
		if err := model.Create(ctx, &row); err != nil {
			return models.PropertyWifiNetwork{}, err
		}
		// Never log Wi-Fi password.
		_ = LogActivity(ctx, new(prop.ID), actor, "concierge.wifi_created", "property_wifi_network", row.ID, map[string]any{
			"ssid": row.SSID, "is_main": row.IsMain, "is_active": row.IsActive,
		})
		return row, nil
	})
}

func UpdateWifiNetwork(ctx context.Context, prop *models.Property, actor *models.User, networkID int64, input WifiNetworkInput) (models.PropertyWifiNetwork, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.PropertyWifiNetwork, error) {
		row, err := model.Query[models.PropertyWifiNetwork]().WhereEq("id", networkID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.PropertyWifiNetwork{}, err
		}
		if input.IsMain {
			if _, err := db.Exec(ctx, "update property_wifi_networks set is_main = false where property_id = ? and id <> ?", prop.ID, row.ID); err != nil {
				return models.PropertyWifiNetwork{}, err
			}
		}
		row.SSID = strings.TrimSpace(input.SSID)
		row.Note = trimOptional(input.Note)
		row.IsMain = input.IsMain
		row.IsActive = input.IsActive
		if input.ClearPassword {
			row.PasswordEncrypted = nil
		} else if input.Password != nil && strings.TrimSpace(*input.Password) != "" {
			enc, err := crypt.EncryptString(ctx, strings.TrimSpace(*input.Password))
			if err != nil {
				return models.PropertyWifiNetwork{}, err
			}
			row.PasswordEncrypted = &enc
		}
		if err := model.Save(ctx, &row); err != nil {
			return models.PropertyWifiNetwork{}, err
		}
		// Never log Wi-Fi password.
		_ = LogActivity(ctx, new(prop.ID), actor, "concierge.wifi_updated", "property_wifi_network", row.ID, map[string]any{
			"ssid": row.SSID, "is_main": row.IsMain, "is_active": row.IsActive,
		})
		return row, nil
	})
}

func DeleteWifiNetwork(ctx context.Context, prop *models.Property, actor *models.User, networkID int64) error {
	row, err := model.Query[models.PropertyWifiNetwork]().WhereEq("id", networkID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "delete from property_wifi_networks where id = ? and property_id = ?", row.ID, prop.ID); err != nil {
		return err
	}
	_ = LogActivity(ctx, new(prop.ID), actor, "concierge.wifi_deleted", "property_wifi_network", row.ID, map[string]any{"ssid": row.SSID})
	return nil
}
