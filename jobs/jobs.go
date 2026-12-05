package jobs

var All = []any{
	ProcessCurlecEvent{},
	SyncChannelStructure{},
	FlushChannelARI{},
	PullChannelRevisions{},
	ProcessChannexBookingRevision{},
	SyncStayPasscodes{},
	SyncDoorLocks{},
	ProcessEInvoice{},
	CancelEInvoice{},
	PrepareClosedFolioEInvoice{},
	ConsolidateEInvoices{},
	PushDailyJournal{},
}
