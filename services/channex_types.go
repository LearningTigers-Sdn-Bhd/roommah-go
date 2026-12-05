package services

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrChannexNotConfigured = errors.New("Channel manager is off: Channex keys are not set.")

type ChannexHTTPError struct {
	StatusCode int
	RetryAfter time.Duration
	Message    string
}

func (e *ChannexHTTPError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("channex HTTP %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("channex HTTP %d", e.StatusCode)
}

func (e *ChannexHTTPError) IsRetryable() bool {
	return e.StatusCode == 429 || e.StatusCode >= 500 || e.StatusCode == 0
}

type ChannexPropertyInput struct {
	Title        string `json:"title"`
	Currency     string `json:"currency"`
	TimeZone     string `json:"timezone"`
	PropertyType string `json:"property_type"`
	Country      string `json:"country"`
	City         string `json:"city,omitempty"`
	Address      string `json:"address,omitempty"`
	ZipCode      string `json:"zip_code,omitempty"`
	Email        string `json:"email,omitempty"`
	Phone        string `json:"phone,omitempty"`
	GroupID      string `json:"group_id,omitempty"`
}

type ChannexRoomTypeInput struct {
	PropertyID       string `json:"property_id"`
	Title            string `json:"title"`
	CountOfRooms     int    `json:"count_of_rooms"`
	OccAdults        int    `json:"occ_adults"`
	OccChildren      int    `json:"occ_children"`
	OccInfants       int    `json:"occ_infants"`
	DefaultOccupancy int    `json:"default_occupancy"`
	RoomKind         string `json:"room_kind"`
}

type ChannexRatePlanOption struct {
	Occupancy int    `json:"occupancy"`
	IsPrimary bool   `json:"is_primary"`
	Rate      string `json:"rate"`
}

type ChannexRatePlanInput struct {
	PropertyID  string                  `json:"property_id"`
	RoomTypeID  string                  `json:"room_type_id"`
	Title       string                  `json:"title"`
	Currency    string                  `json:"currency"`
	SellMode    string                  `json:"sell_mode"`
	RateMode    string                  `json:"rate_mode"`
	ChildrenFee string                  `json:"children_fee"`
	InfantFee   string                  `json:"infant_fee"`
	Options     []ChannexRatePlanOption `json:"options"`
}

type ChannexChannelRatePlan struct {
	RatePlanID string         `json:"rate_plan_id"`
	Settings   map[string]any `json:"settings"`
}

type ChannexChannelInput struct {
	Channel    string                   `json:"channel"`
	GroupID    string                   `json:"group_id"`
	Title      string                   `json:"title"`
	Properties []string                 `json:"properties"`
	Settings   map[string]any           `json:"settings"`
	RatePlans  []ChannexChannelRatePlan `json:"rate_plans,omitempty"`
}

type ChannexAvailabilityValue struct {
	PropertyID   string `json:"property_id"`
	RoomTypeID   string `json:"room_type_id"`
	DateFrom     string `json:"date_from"`
	DateTo       string `json:"date_to"`
	Availability int    `json:"availability"`
}

type ChannexRestrictionRate struct {
	Occupancy int    `json:"occupancy"`
	Rate      string `json:"rate"`
}

type ChannexRestrictionValue struct {
	PropertyID        string                   `json:"property_id"`
	RatePlanID        string                   `json:"rate_plan_id"`
	DateFrom          string                   `json:"date_from"`
	DateTo            string                   `json:"date_to"`
	Rate              *string                  `json:"rate,omitempty"`
	Rates             []ChannexRestrictionRate `json:"rates,omitempty"`
	StopSell          bool                     `json:"stop_sell"`
	ClosedToArrival   bool                     `json:"closed_to_arrival"`
	ClosedToDeparture bool                     `json:"closed_to_departure"`
	MinStayArrival    int                      `json:"min_stay_arrival"`
	MaxStay           int                      `json:"max_stay"`
}

type ChannexPushResult struct {
	TaskID   string
	Warnings []string
}

type ChannexFeedRevision struct {
	ID         string         `json:"id"`
	Attributes map[string]any `json:"attributes"`
	RawJSON    string         `json:"-"`
}

type ChannexGateway interface {
	CreateProperty(ctx context.Context, input ChannexPropertyInput) (string, error)
	UpdateProperty(ctx context.Context, externalID string, input ChannexPropertyInput) error
	CreateRoomType(ctx context.Context, input ChannexRoomTypeInput) (string, error)
	UpdateRoomType(ctx context.Context, externalID string, input ChannexRoomTypeInput) error
	CreateRatePlan(ctx context.Context, input ChannexRatePlanInput) (string, error)
	UpdateRatePlan(ctx context.Context, externalID string, input ChannexRatePlanInput) error
	TestConnection(ctx context.Context, channexCode string, settings map[string]any) error
	CreateChannel(ctx context.Context, input ChannexChannelInput) (string, error)
	UpdateChannel(ctx context.Context, externalChannelID string, input ChannexChannelInput) error
	ActivateChannel(ctx context.Context, externalChannelID string) error
	DeactivateChannel(ctx context.Context, externalChannelID string) error
	PushAvailability(ctx context.Context, values []ChannexAvailabilityValue) (ChannexPushResult, error)
	PushRestrictions(ctx context.Context, values []ChannexRestrictionValue) (ChannexPushResult, error)
	FetchBookingRevisions(ctx context.Context, externalPropertyID string) ([]ChannexFeedRevision, error)
	AcknowledgeRevision(ctx context.Context, revisionID string) error
}
