package models

type LockProvider string

const (
	LockProviderTTLock LockProvider = "ttlock"
	LockProviderELock  LockProvider = "elock"
)

func (p LockProvider) Label() string {
	switch p {
	case LockProviderTTLock:
		return "TTLock"
	case LockProviderELock:
		return "eLock"
	default:
		return string(p)
	}
}

func IsValidLockProvider(p LockProvider) bool {
	return p == LockProviderTTLock || p == LockProviderELock
}
