package models

import "time"

type AccountingSyncStatus string

const (
	AccountingPending AccountingSyncStatus = "pending"
	AccountingPushed  AccountingSyncStatus = "pushed"
	AccountingFailed  AccountingSyncStatus = "failed"
	AccountingSkipped AccountingSyncStatus = "skipped"
)

func (s AccountingSyncStatus) Final() bool {
	return s == AccountingPushed || s == AccountingSkipped
}

type AccountingSync struct {
	ID                int64                `json:"id"`
	PropertyID        int64                `json:"-"`
	BusinessDateID    int64                `json:"-"`
	IdempotencyKey    string               `json:"reference"`
	Status            AccountingSyncStatus `json:"status"`
	CompanyDigest     *string              `json:"-"`
	ExternalID        *string              `json:"external_id"`
	LastError         *string              `json:"last_error"`
	Attempts          int                  `json:"attempts"`
	SentAt            *time.Time           `json:"sent_at"`
	PushedAt          *time.Time           `json:"pushed_at"`
	FailureNotifiedAt *time.Time           `json:"-"`
	CreatedAt         time.Time            `json:"-"`
	UpdatedAt         time.Time            `json:"-"`
}
