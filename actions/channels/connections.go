package channels

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/integrations/channex"
	"app/models"
	"app/services"
)

type ConnectChannelInput struct {
	OTACode         string
	ExternalHotelID *string
	AirbnbListingID *string
}

type OTAMappingInput struct {
	RatePlanMappingID int64
	Occupancy         int
	OTARoomCode       string
	OTARateCode       string
	IsPrimary         bool
}

func ConnectChannel(ctx context.Context, prop *models.Property, actor *models.User, input ConnectChannelInput) (models.ChannelConnection, error) {
	if err := requireChannelPush(ctx, prop.ID); err != nil {
		return models.ChannelConnection{}, err
	}
	svc := services.From(ctx)
	if !svc.ChannexConfigured() {
		return models.ChannelConnection{}, channex.ErrNotConfigured
	}
	ota, ok := models.LookupChannelOTA(strings.TrimSpace(input.OTACode))
	if !ok {
		return models.ChannelConnection{}, ErrChannelOTAInvalid
	}
	cp, err := GetOrCreateChannelProperty(ctx, prop)
	if err != nil {
		return models.ChannelConnection{}, err
	}
	if cp.ExternalPropertyID == nil || strings.TrimSpace(*cp.ExternalPropertyID) == "" {
		return models.ChannelConnection{}, ErrChannelNotSynced
	}

	settings := buildChannelAdapterSettings(ota, input.ExternalHotelID, input.AirbnbListingID)
	if err := svc.Channex.TestConnection(ctx, ota.ChannexCode, settings); err != nil {
		return models.ChannelConnection{}, err
	}
	extChanID, err := svc.Channex.CreateChannel(ctx, channex.ChannelInput{
		Channel:    ota.ChannexCode,
		GroupID:    svc.ChannexGroupID,
		Title:      fmt.Sprintf("%s · %s", prop.Name, ota.Name),
		Properties: []string{*cp.ExternalPropertyID},
		Settings:   settings,
	})
	if err != nil {
		return models.ChannelConnection{}, err
	}

	conn, err := upsertChannelConnection(ctx, prop.ID, cp.ID, ota, extChanID, input)
	if err != nil {
		return models.ChannelConnection{}, err
	}
	_ = core.LogActivity(ctx, new(prop.ID), actor, "channel.connected", "channel_connection", conn.ID, map[string]any{
		"ota_code": ota.Code,
	})
	return conn, nil
}

func SaveChannelMappings(ctx context.Context, prop *models.Property, actor *models.User, connectionID int64, inputs []OTAMappingInput) (models.ChannelConnection, error) {
	if err := requireChannelPush(ctx, prop.ID); err != nil {
		return models.ChannelConnection{}, err
	}
	conn, err := model.Query[models.ChannelConnection]().
		WhereEq("id", connectionID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return models.ChannelConnection{}, err
	}
	svc := services.From(ctx)
	if !svc.ChannexConfigured() {
		return models.ChannelConnection{}, channex.ErrNotConfigured
	}
	cp, err := model.Find[models.ChannelProperty](ctx, conn.ChannelPropertyID)
	if err != nil || cp.ExternalPropertyID == nil || conn.ExternalChannelID == nil {
		return models.ChannelConnection{}, ErrChannelNotSynced
	}

	channexPlans, validated, err := resolveOTAMappings(ctx, prop.ID, cp.ID, inputs)
	if err != nil {
		return models.ChannelConnection{}, err
	}
	settings := buildChannelAdapterSettings(models.ChannelOTAOption{Code: conn.OTACode, ChannexCode: conn.ChannexCode}, conn.ExternalHotelID, conn.AirbnbListingID)
	if err := svc.Channex.UpdateChannel(ctx, *conn.ExternalChannelID, channex.ChannelInput{
		Channel:    conn.ChannexCode,
		GroupID:    svc.ChannexGroupID,
		Title:      fmt.Sprintf("%s · %s", prop.Name, conn.OTAName),
		Properties: []string{*cp.ExternalPropertyID},
		Settings:   settings,
		RatePlans:  channexPlans,
	}); err != nil {
		return models.ChannelConnection{}, err
	}

	return persistOTAMappings(ctx, prop.ID, actor, conn, validated)
}

func SetChannelConnectionActive(ctx context.Context, prop *models.Property, actor *models.User, connectionID int64, activate bool) (models.ChannelConnection, error) {
	if err := requireChannelPush(ctx, prop.ID); err != nil {
		return models.ChannelConnection{}, err
	}
	conn, err := model.Query[models.ChannelConnection]().
		WhereEq("id", connectionID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return models.ChannelConnection{}, err
	}
	svc := services.From(ctx)
	if !svc.ChannexConfigured() {
		return models.ChannelConnection{}, channex.ErrNotConfigured
	}
	if conn.ExternalChannelID == nil {
		return models.ChannelConnection{}, ErrChannelNotSynced
	}

	if activate {
		count, err := model.Query[models.ChannelOTAMapping]().WhereEq("channel_connection_id", conn.ID).Count(ctx)
		if err != nil {
			return models.ChannelConnection{}, err
		}
		if count == 0 {
			return models.ChannelConnection{}, ErrChannelMappingRequired
		}
		if err := svc.Channex.ActivateChannel(ctx, *conn.ExternalChannelID); err != nil {
			return models.ChannelConnection{}, err
		}
		now := date.Now(ctx)
		conn.Status = models.ChannelConnActive
		conn.ActivatedAt = &now
		conn.LastError = nil
	} else {
		if err := svc.Channex.DeactivateChannel(ctx, *conn.ExternalChannelID); err != nil {
			return models.ChannelConnection{}, err
		}
		conn.Status = models.ChannelConnPaused
	}

	if err := model.Save(ctx, &conn); err != nil {
		return models.ChannelConnection{}, err
	}
	action := "channel.paused"
	if activate {
		action = "channel.activated"
	}
	_ = core.LogActivity(ctx, new(prop.ID), actor, action, "channel_connection", conn.ID, map[string]any{"ota_code": conn.OTACode})
	return conn, nil
}

func ResolveChannelAlert(ctx context.Context, prop *models.Property, actor *models.User, alertID int64) error {
	alert, err := model.Query[models.ChannelAlert]().
		WhereEq("id", alertID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	alert.ResolvedAt = &now
	if err := model.Save(ctx, &alert); err != nil {
		return err
	}
	return core.LogActivity(ctx, new(prop.ID), actor, "channel.alert_resolved", "channel_alert", alert.ID, map[string]any{
		"event": alert.Event,
	})
}

func buildChannelAdapterSettings(ota models.ChannelOTAOption, hotelID, airbnbListingID *string) map[string]any {
	settings := map[string]any{}
	if h := core.TrimOptional(hotelID); h != nil {
		settings["hotel_id"] = *h
	}
	if ota.Code == "airbnb" {
		if l := core.TrimOptional(airbnbListingID); l != nil {
			settings["listing_id"] = *l
		}
	}
	return settings
}

func upsertChannelConnection(ctx context.Context, propID, cpID int64, ota models.ChannelOTAOption, extChanID string, input ConnectChannelInput) (models.ChannelConnection, error) {
	existing, err := model.Query[models.ChannelConnection]().
		WhereEq("channel_property_id", cpID).WhereEq("ota_code", ota.Code).First(ctx)
	if err == nil {
		existing.ExternalChannelID = &extChanID
		existing.ExternalHotelID = core.TrimOptional(input.ExternalHotelID)
		existing.AirbnbListingID = core.TrimOptional(input.AirbnbListingID)
		existing.LastError = nil
		return existing, model.Save(ctx, &existing)
	}
	conn := models.ChannelConnection{
		PropertyID: propID, ChannelPropertyID: cpID,
		OTACode: ota.Code, OTAName: ota.Name, ChannexCode: ota.ChannexCode,
		ExternalChannelID: &extChanID,
		ExternalHotelID:   core.TrimOptional(input.ExternalHotelID),
		AirbnbListingID:   core.TrimOptional(input.AirbnbListingID),
		Status:            models.ChannelConnDraft,
	}
	return conn, model.Create(ctx, &conn)
}

func resolveOTAMappings(ctx context.Context, propID, cpID int64, inputs []OTAMappingInput) ([]channex.ChannelRatePlan, []OTAMappingInput, error) {
	channexPlans := make([]channex.ChannelRatePlan, 0, len(inputs))
	validated := make([]OTAMappingInput, 0, len(inputs))
	for _, in := range inputs {
		roomCode := strings.TrimSpace(in.OTARoomCode)
		rateCode := strings.TrimSpace(in.OTARateCode)
		if roomCode == "" || rateCode == "" || in.RatePlanMappingID <= 0 {
			continue
		}
		rpm, err := model.Query[models.ChannelRatePlanMapping]().
			WhereEq("id", in.RatePlanMappingID).WhereEq("property_id", propID).WhereEq("channel_property_id", cpID).First(ctx)
		if err != nil {
			return nil, nil, err
		}
		occ := max(1, in.Occupancy)
		channexPlans = append(channexPlans, channex.ChannelRatePlan{
			RatePlanID: rpm.ExternalRatePlanID,
			Settings: map[string]any{
				"room_type_code": roomCode, "rate_plan_code": rateCode,
				"occupancy": occ, "primary_occ": in.IsPrimary,
			},
		})
		validated = append(validated, OTAMappingInput{
			RatePlanMappingID: rpm.ID, Occupancy: occ,
			OTARoomCode: roomCode, OTARateCode: rateCode, IsPrimary: in.IsPrimary,
		})
	}
	return channexPlans, validated, nil
}

func persistOTAMappings(ctx context.Context, propID int64, actor *models.User, conn models.ChannelConnection, validated []OTAMappingInput) (models.ChannelConnection, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.ChannelConnection, error) {
		if _, err := db.Exec(ctx, "delete from channel_ota_mappings where channel_connection_id = ? and property_id = ?", conn.ID, propID); err != nil {
			return models.ChannelConnection{}, err
		}
		for _, v := range validated {
			row := models.ChannelOTAMapping{
				PropertyID: propID, ChannelConnectionID: conn.ID,
				ChannelRatePlanMappingID: v.RatePlanMappingID, Occupancy: v.Occupancy,
				OTARoomCode: v.OTARoomCode, OTARateCode: v.OTARateCode, IsPrimary: v.IsPrimary,
			}
			if err := model.Create(ctx, &row); err != nil {
				return models.ChannelConnection{}, err
			}
		}
		if len(validated) > 0 && conn.Status == models.ChannelConnDraft {
			conn.Status = models.ChannelConnMapped
		} else if len(validated) == 0 && conn.Status == models.ChannelConnMapped {
			conn.Status = models.ChannelConnDraft
		}
		if err := model.Save(ctx, &conn); err != nil {
			return models.ChannelConnection{}, err
		}
		err := core.LogActivity(ctx, new(propID), actor, "channel.mappings_saved", "channel_connection", conn.ID, map[string]any{
			"ota_code": conn.OTACode, "count": len(validated),
		})
		return conn, err
	})
}
