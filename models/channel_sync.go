package models

import (
	"time"

	"go.laravel.com/date"
)

type ARIChangeKind string

const (
	ARIKindAvailability ARIChangeKind = "availability"
	ARIKindRates        ARIChangeKind = "rates"
	ARIKindRestrictions ARIChangeKind = "restrictions"
)

type ChannelRevisionKind string

const (
	RevisionNew       ChannelRevisionKind = "new"
	RevisionModified  ChannelRevisionKind = "modified"
	RevisionCancelled ChannelRevisionKind = "cancelled"
)

func (k ChannelRevisionKind) Label() string {
	switch k {
	case RevisionNew:
		return "New"
	case RevisionModified:
		return "Modified"
	case RevisionCancelled:
		return "Cancelled"
	default:
		return string(k)
	}
}

type ChannelAlertEvent string

const (
	AlertNonAckedBooking     ChannelAlertEvent = "non_acked_booking"
	AlertBookingUnmappedRoom ChannelAlertEvent = "booking_unmapped_room"
	AlertBookingUnmappedRate ChannelAlertEvent = "booking_unmapped_rate"
	AlertSyncError           ChannelAlertEvent = "sync_error"
	AlertRateError           ChannelAlertEvent = "rate_error"
	AlertOverbooking         ChannelAlertEvent = "overbooking"
	AlertOTAPaymentNotPosted ChannelAlertEvent = "ota_payment_not_posted"
)

func (e ChannelAlertEvent) Label() string {
	switch e {
	case AlertNonAckedBooking:
		return "Unacknowledged booking"
	case AlertBookingUnmappedRoom:
		return "Unmapped unit type"
	case AlertBookingUnmappedRate:
		return "Unmapped rate plan"
	case AlertSyncError:
		return "Sync error"
	case AlertRateError:
		return "Rate push error"
	case AlertOverbooking:
		return "Overbooking (unassigned)"
	case AlertOTAPaymentNotPosted:
		return "OTA payment not posted"
	default:
		return string(e)
	}
}

type ChannelARIChange struct {
	ID                int64         `json:"id"`
	PropertyID        int64         `json:"property_id"`
	ChannelPropertyID int64         `json:"channel_property_id"`
	UnitTypeID        int64         `json:"unit_type_id"`
	RatePlanID        *int64        `json:"rate_plan_id"`
	Kind              ARIChangeKind `json:"kind"`
	DateFrom          date.Date     `json:"date_from"`
	DateTo            date.Date     `json:"date_to"`
	SentAt            *time.Time    `json:"sent_at"`
	TaskID            *string       `json:"task_id"`
	Attempts          int           `json:"attempts" db:",default"`
	LastError         *string       `json:"last_error"`
	CreatedAt         time.Time     `json:"created_at"`
}

type ChannelBookingRevision struct {
	ID                  int64               `json:"id"`
	PropertyID          int64               `json:"property_id"`
	ChannelPropertyID   int64               `json:"channel_property_id"`
	ChannelConnectionID *int64              `json:"channel_connection_id"`
	ExternalBookingID   string              `json:"external_booking_id"`
	RevisionID          string              `json:"revision_id"`
	RevisionOrder       int64               `json:"revision_order" db:",default"`
	Kind                ChannelRevisionKind `json:"kind"`
	Payload             string              `json:"payload"`
	ProcessedAt         *time.Time          `json:"processed_at"`
	AcknowledgedAt      *time.Time          `json:"acknowledged_at"`
	StayID              *int64              `json:"stay_id"`
	Error               *string             `json:"error"`
	CreatedAt           time.Time           `json:"created_at"`
}

type ChannelAlert struct {
	ID                int64             `json:"id"`
	PropertyID        int64             `json:"property_id"`
	ChannelPropertyID int64             `json:"channel_property_id"`
	Event             ChannelAlertEvent `json:"event"`
	ExternalBookingID *string           `json:"external_booking_id"`
	RevisionID        *string           `json:"revision_id"`
	Payload           string            `json:"payload"`
	ResolvedAt        *time.Time        `json:"resolved_at"`
	CreatedAt         time.Time         `json:"created_at"`
}
