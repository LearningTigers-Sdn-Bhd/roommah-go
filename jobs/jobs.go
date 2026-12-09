package jobs

var All = []any{
	SendAgentPaymentReminders{},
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
	ReconcileCompanyBilling{},
	DeliverOutgoingWebhook{},
	SendStayWebhookWelcome{},
}
