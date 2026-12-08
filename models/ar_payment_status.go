package models

type ArPaymentStatus string

const (
	ArPaymentRecorded ArPaymentStatus = "recorded"
	ArPaymentVoided   ArPaymentStatus = "voided"
)

func (p ArPayment) Status() ArPaymentStatus {
	if p.VoidedAt != nil {
		return ArPaymentVoided
	}
	return ArPaymentRecorded
}

func (s ArPaymentStatus) Badge() Badge {
	if s == ArPaymentVoided {
		return Badge{Value: string(s), Label: "Voided", Tone: ToneNeutral}
	}
	return Badge{Value: string(s), Label: "Recorded", Tone: ToneSuccess}
}
