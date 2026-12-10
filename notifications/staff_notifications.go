package notifications

import (
	"go.laravel.com/notification"

	"app/mails"
	"app/models"
)

type StaffEventPayload struct {
	PropertyName string
	Title        string
	Body         string
	ActionLabel  string
	ActionURL    string
	DeliveryRef  string
}

// SetDeliveryRef links one recipient's email to its mail log row.
func (p *StaffEventPayload) SetDeliveryRef(ref string) { p.DeliveryRef = ref }

func (p StaffEventPayload) mailMessage() notification.Messages {
	return notification.Messages{
		Mail: mails.StaffAlert{
			PropertyName: p.PropertyName,
			Title:        p.Title,
			Body:         p.Body,
			ActionLabel:  p.ActionLabel,
			ActionURL:    p.ActionURL,
			DeliveryRef:  p.DeliveryRef,
		},
	}
}

type BookingCreated struct {
	StayID int64
	StaffEventPayload
}

func (n BookingCreated) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}

type CleaningAssigned struct {
	TaskID int64
	StaffEventPayload
}

func (n CleaningAssigned) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}

type UnitNeedsMaintenance struct {
	TaskID int64
	StaffEventPayload
}

func (n UnitNeedsMaintenance) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}

type PreCheckInCompleted struct {
	StayID int64
	StaffEventPayload
}

func (n PreCheckInCompleted) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}

type NightAuditCompleted struct {
	AuditID int64
	StaffEventPayload
}

func (n NightAuditCompleted) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}

type NightAuditExceptions struct {
	AuditID int64
	StaffEventPayload
}

func (n NightAuditExceptions) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}

type NightAuditFailed struct {
	AuditID int64
	StaffEventPayload
}

func (n NightAuditFailed) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}

type OnlineBookingEvent struct {
	StayID int64
	StaffEventPayload
}

func (n OnlineBookingEvent) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}

type ChannelEvent struct {
	StayID *int64
	StaffEventPayload
}

func (n ChannelEvent) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}

type DoorLockFailed struct {
	StayID *int64
	StaffEventPayload
}

func (n DoorLockFailed) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}

type OnlineRefundNeedsAttention struct {
	StayID *int64
	StaffEventPayload
}

func (n OnlineRefundNeedsAttention) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}
