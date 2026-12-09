package notifications

import (
	"go.laravel.com/notification"

	"app/models"
)

type AIKeyFailing struct {
	StaffEventPayload
}

func (n AIKeyFailing) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}

type AICapNearlyReached struct {
	SpentUSD string
	CapUSD   string
	StaffEventPayload
}

func (n AICapNearlyReached) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}

type AIThreadEscalated struct {
	StaffEventPayload
}

func (n AIThreadEscalated) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}
