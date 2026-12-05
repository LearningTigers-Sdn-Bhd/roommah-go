package channex

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrNotConfigured = errors.New("Channel manager is off: Channex keys are not set.")

type HTTPError struct {
	StatusCode int
	RetryAfter time.Duration
	Message    string
}

func (e *HTTPError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("channex HTTP %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("channex HTTP %d", e.StatusCode)
}

func (e *HTTPError) IsRetryable() bool {
	return e.StatusCode == 429 || e.StatusCode >= 500 || e.StatusCode == 0
}

type PropertyInput struct {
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

type RoomTypeInput struct {
	PropertyID       string `json:"property_id"`
	Title            string `json:"title"`
	CountOfRooms     int    `json:"count_of_rooms"`
	OccAdults        int    `json:"occ_adults"`
	OccChildren      int    `json:"occ_children"`
	OccInfants       int    `json:"occ_infants"`
	DefaultOccupancy int    `json:"default_occupancy"`
	RoomKind         string `json:"room_kind"`
}

type RatePlanOption struct {
	Occupancy int    `json:"occupancy"`
	IsPrimary bool   `json:"is_primary"`
	Rate      string `json:"rate"`
}

type RatePlanInput struct {
	PropertyID  string           `json:"property_id"`
	RoomTypeID  string           `json:"room_type_id"`
	Title       string           `json:"title"`
	Currency    string           `json:"currency"`
	SellMode    string           `json:"sell_mode"`
	RateMode    string           `json:"rate_mode"`
	ChildrenFee string           `json:"children_fee"`
	InfantFee   string           `json:"infant_fee"`
	Options     []RatePlanOption `json:"options"`
}

type ChannelRatePlan struct {
	RatePlanID string         `json:"rate_plan_id"`
	Settings   map[string]any `json:"settings"`
}

type ChannelInput struct {
	Channel    string            `json:"channel"`
	GroupID    string            `json:"group_id"`
	Title      string            `json:"title"`
	Properties []string          `json:"properties"`
	Settings   map[string]any    `json:"settings"`
	RatePlans  []ChannelRatePlan `json:"rate_plans,omitempty"`
}

type AvailabilityValue struct {
	PropertyID   string `json:"property_id"`
	RoomTypeID   string `json:"room_type_id"`
	DateFrom     string `json:"date_from"`
	DateTo       string `json:"date_to"`
	Availability int    `json:"availability"`
}

type RestrictionRate struct {
	Occupancy int    `json:"occupancy"`
	Rate      string `json:"rate"`
}

type RestrictionValue struct {
	PropertyID        string            `json:"property_id"`
	RatePlanID        string            `json:"rate_plan_id"`
	DateFrom          string            `json:"date_from"`
	DateTo            string            `json:"date_to"`
	Rate              *string           `json:"rate,omitempty"`
	Rates             []RestrictionRate `json:"rates,omitempty"`
	StopSell          bool              `json:"stop_sell"`
	ClosedToArrival   bool              `json:"closed_to_arrival"`
	ClosedToDeparture bool              `json:"closed_to_departure"`
	MinStayArrival    int               `json:"min_stay_arrival"`
	MaxStay           int               `json:"max_stay"`
}

type PushResult struct {
	TaskID   string
	Warnings []string
}

type FeedRevision struct {
	ID         string         `json:"id"`
	Attributes map[string]any `json:"attributes"`
	RawJSON    string         `json:"-"`
}

type Gateway interface {
	CreateProperty(ctx context.Context, input PropertyInput) (string, error)
	UpdateProperty(ctx context.Context, externalID string, input PropertyInput) error
	CreateRoomType(ctx context.Context, input RoomTypeInput) (string, error)
	UpdateRoomType(ctx context.Context, externalID string, input RoomTypeInput) error
	CreateRatePlan(ctx context.Context, input RatePlanInput) (string, error)
	UpdateRatePlan(ctx context.Context, externalID string, input RatePlanInput) error
	TestConnection(ctx context.Context, channexCode string, settings map[string]any) error
	CreateChannel(ctx context.Context, input ChannelInput) (string, error)
	UpdateChannel(ctx context.Context, externalChannelID string, input ChannelInput) error
	ActivateChannel(ctx context.Context, externalChannelID string) error
	DeactivateChannel(ctx context.Context, externalChannelID string) error
	PushAvailability(ctx context.Context, values []AvailabilityValue) (PushResult, error)
	PushRestrictions(ctx context.Context, values []RestrictionValue) (PushResult, error)
	FetchBookingRevisions(ctx context.Context, externalPropertyID string) ([]FeedRevision, error)
	AcknowledgeRevision(ctx context.Context, revisionID string) error
}
