package myinvois

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type Gateway interface {
	Login(context.Context, Credentials) (string, error)
	Submit(context.Context, Credentials, string, string, []byte) (Submission, error)
	Status(context.Context, Credentials, string, string, string) (DocumentStatus, error)
	Find(context.Context, Credentials, string, string, time.Time) (DocumentStatus, error)
	Cancel(context.Context, Credentials, string, string, string) error
	Available(sandbox bool) bool
}

type Credentials struct {
	ClientID string
	Secret   string
	Sandbox  bool
}

type Submission struct {
	UID      string
	UUID     string
	Rejected bool
	Code     string
}

type DocumentStatus struct {
	UUID          string     `json:"uuid"`
	SubmissionUID string     `json:"submissionUid,case:ignore"`
	LongID        string     `json:"longId"`
	Number        string     `json:"internalId"`
	Status        string     `json:"status"`
	ValidatedAt   *time.Time `json:"dateTimeValidated"`
	CancelledAt   *time.Time `json:"cancelDateTime"`
}

type APIError struct {
	Operation string
	Status    int
}

func (e *APIError) Error() string {
	if e.Status == 0 {
		return fmt.Sprintf("MyInvois %s could not be confirmed.", e.Operation)
	}
	return fmt.Sprintf("MyInvois %s returned HTTP %d.", e.Operation, e.Status)
}

func Definitive(err error) bool {
	var e *APIError
	return errors.As(err, &e) && e.Status >= 400 && e.Status < 500 &&
		e.Status != 408 && e.Status != 409 && e.Status != 422 && e.Status != 425 && e.Status != 429
}

func SafeRejectionCode(code string) string {
	if len(code) > 16 || strings.IndexFunc(code, func(r rune) bool {
		return !(r >= '0' && r <= '9' || r >= 'A' && r <= 'Z')
	}) >= 0 {
		return ""
	}
	return code
}

func VerificationURL(sandbox bool, uuid, longID string) string {
	home := "https://myinvois.hasil.gov.my"
	if sandbox {
		home = "https://preprod.myinvois.hasil.gov.my"
	}
	return home + "/" + url.PathEscape(uuid) + "/share/" + url.PathEscape(longID)
}
