package events

type StayPasscodeSyncNeeded struct {
	PropertyID int64
	StayID     int64
	CheckedIn  bool
}
