package models

import "time"

type SignInResult string

const (
	SignInSucceeded       SignInResult = "succeeded"
	SignInFailed          SignInResult = "failed"
	SignInTwoFactorFailed SignInResult = "two_factor_failed"
	SignInLockedOut       SignInResult = "locked_out"
)

type SignInEvent struct {
	ID           int64        `json:"id"`
	UserID       *int64       `json:"user_id"`
	Result       SignInResult `json:"result"`
	EncryptedIP  string       `json:"-"`
	Browser      string       `json:"browser"`
	OS           string       `json:"os"`
	OccurredAt   time.Time    `json:"occurred_at"`
	LastActiveAt *time.Time   `json:"last_active_at"`
	SignedOutAt  *time.Time   `json:"signed_out_at"`
}
