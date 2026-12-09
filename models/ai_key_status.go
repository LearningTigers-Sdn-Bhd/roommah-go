package models

type AIKeyStatus string

const (
	AIKeyWorking AIKeyStatus = "working"
	AIKeyFailing AIKeyStatus = "failing"
)

func (s AIKeyStatus) Label() string {
	switch s {
	case AIKeyWorking:
		return "Working"
	case AIKeyFailing:
		return "Not working"
	default:
		return string(s)
	}
}

func (s AIKeyStatus) Tone() Tone {
	switch s {
	case AIKeyWorking:
		return ToneSuccess
	case AIKeyFailing:
		return ToneDanger
	default:
		return ToneNeutral
	}
}

func AIKeyBadge(hasKey bool, status *AIKeyStatus) Badge {
	if !hasKey {
		return Badge{Value: "none", Label: "No key", Tone: ToneNeutral}
	}
	if status == nil {
		return Badge{Value: "untested", Label: "Not tested", Tone: ToneWarning}
	}
	return Badge{Value: string(*status), Label: status.Label(), Tone: status.Tone()}
}
