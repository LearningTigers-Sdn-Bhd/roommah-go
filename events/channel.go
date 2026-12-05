package events

import (
	"go.laravel.com/date"

	"app/models"
)

type ChannelARIDirty struct {
	PropertyID int64
	UnitTypeID int64
	RatePlanID *int64
	Kind       models.ARIChangeKind
	From       date.Date
	To         date.Date
}

type ChannelARIFlushNeeded struct {
	ChannelPropertyID int64
	DelaySeconds      int
}

type ChannelRevisionsPullNeeded struct {
	ChannelPropertyID int64
}

type ChannelRevisionIngestNeeded struct {
	RevisionRowID int64
}
