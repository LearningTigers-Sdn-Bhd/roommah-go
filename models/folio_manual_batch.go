package models

import (
	"strings"
	"time"
)

type ManualFolioReason string

const (
	ManualReasonPaperFolio    ManualFolioReason = "paper_folio"
	ManualReasonMissedCharge  ManualFolioReason = "missed_charge"
	ManualReasonMissedPayment ManualFolioReason = "missed_payment"
	ManualReasonOldSystem     ManualFolioReason = "old_system"
	ManualReasonFixMistake    ManualFolioReason = "fix_mistake"
	ManualReasonOther         ManualFolioReason = "other"
)

func (r ManualFolioReason) Label() string {
	switch r {
	case ManualReasonPaperFolio:
		return "Entering charges from the paper folio"
	case ManualReasonMissedCharge:
		return "A charge was missed"
	case ManualReasonMissedPayment:
		return "A payment was not recorded"
	case ManualReasonOldSystem:
		return "Moving from the old system"
	case ManualReasonFixMistake:
		return "Fixing a mistake"
	case ManualReasonOther:
		return "Other"
	default:
		return ""
	}
}

func (r ManualFolioReason) Valid() bool {
	return r.Label() != ""
}

func ManualFolioReasonOptions() []EnumOption {
	ordered := []ManualFolioReason{
		ManualReasonPaperFolio,
		ManualReasonMissedCharge,
		ManualReasonMissedPayment,
		ManualReasonOldSystem,
		ManualReasonFixMistake,
		ManualReasonOther,
	}
	out := make([]EnumOption, 0, len(ordered))
	for _, r := range ordered {
		out = append(out, EnumOption{Value: string(r), Label: r.Label()})
	}
	return out
}

// ResolveManualReasonText turns a reason option + optional details (or direct text) into the stored reason string.
func ResolveManualReasonText(option ManualFolioReason, details, fallback string) string {
	if option == ManualReasonOther {
		return strings.TrimSpace(details)
	}
	if option.Valid() {
		return option.Label()
	}
	return strings.TrimSpace(fallback)
}

type FolioManualBatch struct {
	ID             int64     `json:"id"`
	PropertyID     int64     `json:"property_id"`
	FolioID        int64     `json:"folio_id"`
	Reason         string    `json:"reason"`
	IdempotencyKey string    `json:"idempotency_key"`
	UserID         *int64    `json:"user_id"`
	CreatedAt      time.Time `json:"created_at"`
}
