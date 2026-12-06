package models

import (
	"time"

	"go.laravel.com/numeric"
)

type SupportCorrectionKind string

const (
	SupportRefund       SupportCorrectionKind = "refund"
	SupportPaymentVoid  SupportCorrectionKind = "payment_void"
	SupportFolioVoid    SupportCorrectionKind = "folio_void"
	SupportOnlineRefund SupportCorrectionKind = "online_refund"
)

func (k SupportCorrectionKind) Label() string {
	switch k {
	case SupportPaymentVoid:
		return "Payment void"
	case SupportFolioVoid:
		return "Folio void"
	case SupportOnlineRefund:
		return "Online refund requested"
	default:
		return "Refund"
	}
}

type SupportMoneyCorrection struct {
	ID               int64                 `json:"id"`
	PropertyID       int64                 `json:"property_id"`
	SupportSessionID int64                 `json:"support_session_id"`
	FolioID          int64                 `json:"folio_id"`
	Kind             SupportCorrectionKind `json:"kind"`
	Amount           numeric.Decimal       `json:"amount"`
	CreatedAt        time.Time             `json:"created_at"`
}
