package models

import "net/http"

type KeyportJobType string

const (
	KeyportJobIssue   KeyportJobType = "guest_card.issue"
	KeyportJobRewrite KeyportJobType = "guest_card.rewrite"
	KeyportJobErase   KeyportJobType = "guest_card.erase"
	KeyportJobRead    KeyportJobType = "guest_card.read"
)

func (t KeyportJobType) Label() string {
	switch t {
	case KeyportJobIssue:
		return "Make key card"
	case KeyportJobRewrite:
		return "Rewrite key card"
	case KeyportJobErase:
		return "Erase key card"
	case KeyportJobRead:
		return "Read key card"
	default:
		return string(t)
	}
}

func (t KeyportJobType) IsWrite() bool {
	return t != KeyportJobRead
}

func IsValidKeyportJobType(t KeyportJobType) bool {
	switch t {
	case KeyportJobIssue, KeyportJobRewrite, KeyportJobErase, KeyportJobRead:
		return true
	default:
		return false
	}
}

type KeyportJobStatus string

const (
	KeyportJobPending   KeyportJobStatus = "pending"
	KeyportJobClaimed   KeyportJobStatus = "claimed"
	KeyportJobSucceeded KeyportJobStatus = "succeeded"
	KeyportJobFailed    KeyportJobStatus = "failed"
	KeyportJobUncertain KeyportJobStatus = "uncertain"
	KeyportJobCancelled KeyportJobStatus = "cancelled"
	KeyportJobExpired   KeyportJobStatus = "expired"
)

func (s KeyportJobStatus) Label() string {
	switch s {
	case KeyportJobPending:
		return "Waiting for the front desk PC"
	case KeyportJobClaimed:
		return "In progress"
	case KeyportJobSucceeded:
		return "Done"
	case KeyportJobFailed:
		return "Failed"
	case KeyportJobUncertain:
		return "Check the card"
	case KeyportJobCancelled:
		return "Cancelled"
	case KeyportJobExpired:
		return "Expired"
	default:
		return string(s)
	}
}

func (s KeyportJobStatus) Badge() Badge {
	tone := ToneNeutral
	switch s {
	case KeyportJobClaimed:
		tone = ToneInfo
	case KeyportJobSucceeded:
		tone = ToneSuccess
	case KeyportJobFailed, KeyportJobUncertain:
		tone = ToneDanger
	case KeyportJobCancelled, KeyportJobExpired:
		tone = ToneWarning
	}
	return Badge{Value: string(s), Label: s.Label(), Tone: tone}
}

func (s KeyportJobStatus) IsFinished() bool {
	return s != KeyportJobPending && s != KeyportJobClaimed
}

func (s KeyportJobStatus) CanTransitionTo(next KeyportJobStatus) bool {
	switch s {
	case KeyportJobPending:
		return next == KeyportJobClaimed || next == KeyportJobCancelled || next == KeyportJobExpired
	case KeyportJobClaimed:
		return next == KeyportJobSucceeded || next == KeyportJobFailed ||
			next == KeyportJobUncertain || next == KeyportJobCancelled || next == KeyportJobExpired
	default:
		return false
	}
}

func IsReportableKeyportJobStatus(s KeyportJobStatus) bool {
	switch s {
	case KeyportJobSucceeded, KeyportJobFailed, KeyportJobUncertain, KeyportJobCancelled, KeyportJobExpired:
		return true
	default:
		return false
	}
}

type KeyportDeviceStatus string

const (
	KeyportDeviceOnline  KeyportDeviceStatus = "online"
	KeyportDeviceOffline KeyportDeviceStatus = "offline"
	KeyportDeviceRevoked KeyportDeviceStatus = "revoked"
)

func (s KeyportDeviceStatus) Badge() Badge {
	switch s {
	case KeyportDeviceOnline:
		return Badge{Value: string(s), Label: "Online", Tone: ToneSuccess}
	case KeyportDeviceOffline:
		return Badge{Value: string(s), Label: "Offline", Tone: ToneWarning}
	case KeyportDeviceRevoked:
		return Badge{Value: string(s), Label: "Revoked", Tone: ToneNeutral}
	default:
		return Badge{Value: string(s), Label: string(s), Tone: ToneNeutral}
	}
}

type KeyportAPIError string

const (
	KeyportErrInvalidPairingCode KeyportAPIError = "invalid_pairing_code"
	KeyportErrPairingCodeExpired KeyportAPIError = "pairing_code_expired"
	KeyportErrPairingCodeUsed    KeyportAPIError = "pairing_code_used"
	KeyportErrUnauthorized       KeyportAPIError = "unauthorized"
	KeyportErrDoorLocksDisabled  KeyportAPIError = "door_locks_disabled"
	KeyportErrUpgradeRequired    KeyportAPIError = "upgrade_required"
	KeyportErrJobNotFound        KeyportAPIError = "job_not_found"
	KeyportErrJobAlreadyFinished KeyportAPIError = "job_already_finished"
	KeyportErrInvalidRequest     KeyportAPIError = "invalid_request"
)

func (e KeyportAPIError) Status() int {
	switch e {
	case KeyportErrInvalidPairingCode, KeyportErrJobNotFound:
		return http.StatusNotFound
	case KeyportErrPairingCodeExpired:
		return http.StatusGone
	case KeyportErrPairingCodeUsed, KeyportErrJobAlreadyFinished:
		return http.StatusConflict
	case KeyportErrUnauthorized:
		return http.StatusUnauthorized
	case KeyportErrDoorLocksDisabled:
		return http.StatusForbidden
	case KeyportErrUpgradeRequired:
		return http.StatusUpgradeRequired
	default:
		return http.StatusUnprocessableEntity
	}
}

func (e KeyportAPIError) Message() string {
	switch e {
	case KeyportErrInvalidPairingCode:
		return "This pairing code is not valid."
	case KeyportErrPairingCodeExpired:
		return "This pairing code has expired. Make a new one in Roommah."
	case KeyportErrPairingCodeUsed:
		return "This pairing code was already used. Make a new one in Roommah."
	case KeyportErrUnauthorized:
		return "This computer is not paired, or was removed in Roommah."
	case KeyportErrDoorLocksDisabled:
		return "Door locks are not turned on for this property."
	case KeyportErrUpgradeRequired:
		return "This version of Keyport is too old. Update Keyport."
	case KeyportErrJobNotFound:
		return "This job was not found for this computer."
	case KeyportErrJobAlreadyFinished:
		return "This job already finished with a different result."
	default:
		return "The request is not valid."
	}
}
