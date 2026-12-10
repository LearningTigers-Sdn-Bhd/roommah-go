package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&Test{},
	&AIEval{},
	&NightAudit{},
	&PreArrivalEmails{},
	&ChannelsFullSync{},
	&ChannelsPullRevisions{},
	&DoorLocksExpire{},
	&BookingHoldsExpire{},
	&BookingRefundsSubmit{},
	&AgentPaymentReminders{},
	&OnboardingReminders{},
	&RecordCommissions{},
	&GeneratePayoutVouchers{},
	&MonthlyEInvoices{},
	&RecoverEInvoices{},
	&RecoverAccountingJournals{},
	&PruneSignIns{},
	&SweepSupport{},
	&PruneAPIIdempotency{},
	&RecoverOutgoingWebhooks{},
	&PruneOutgoingWebhooks{},
	&PurgeExpiredIdentityScans{},
	&PruneMailLogs{},
	&PruneNotifications{},
	&PurgeBookingHoldGuestDetails{},
}
