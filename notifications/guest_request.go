package notifications

import (
	"go.laravel.com/notification"

	"app/models"
)

type GuestRequest struct {
	RequestID int64
	StaffEventPayload
}

func (n GuestRequest) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}
