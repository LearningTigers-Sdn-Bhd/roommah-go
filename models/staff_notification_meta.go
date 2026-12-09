package models

type NotificationTypeMeta struct {
	Label          string
	Description    string
	Group          string
	SupportsMail   bool
	SupportsInApp  bool
	CanOptOutMail  bool
	CanOptOutInApp bool
}

var notificationTypeRegistry = map[NotificationType]NotificationTypeMeta{
	NotifBookingCreated: {
		Label: "New booking created", Description: "Sent to operations staff when a new stay is booked.",
		Group: "Reservations", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifOnlineBookingReceived: {
		Label: "Direct online booking received", Description: "Sent to reservations staff when a guest books online.",
		Group: "Reservations", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifOnlineBookingCancelled: {
		Label: "Direct online booking cancelled", Description: "Sent to reservations staff when an online booking is cancelled or auto-refunded.",
		Group: "Reservations", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifPreCheckInCompleted: {
		Label: "Guest completed pre-check-in", Description: "Sent to staff when a guest completes online pre-check-in and signs the card.",
		Group: "Reservations", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifSelfCheckedIn: {
		Label: "Guest checked in at kiosk", Description: "Shown in-app to front-desk staff when a guest completes kiosk self check-in.",
		Group: "Reservations", SupportsMail: false, SupportsInApp: true, CanOptOutMail: false, CanOptOutInApp: true,
	},
	NotifWalkInBooked: {
		Label: "Walk-in booked at kiosk", Description: "Shown in-app to reservations staff when a guest books a walk-in stay at a kiosk.",
		Group: "Reservations", SupportsMail: false, SupportsInApp: true, CanOptOutMail: false, CanOptOutInApp: true,
	},
	NotifChannelBookingReceived: {
		Label: "Channel booking received", Description: "Sent to reservations staff when an OTA booking arrives via Channex.",
		Group: "Channels", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifChannelBookingCancelled: {
		Label: "Channel booking cancelled", Description: "Sent to reservations staff when an OTA booking is cancelled.",
		Group: "Channels", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifChannelOverbooking: {
		Label: "Channel overbooking alert", Description: "Always sent to reservations staff when an OTA booking arrives with no free unit.",
		Group: "Channels", SupportsMail: true, SupportsInApp: true, CanOptOutMail: false, CanOptOutInApp: false,
	},
	NotifChannelAlert: {
		Label: "Channel sync alert", Description: "Always sent to reservations staff when an OTA booking has an unmapped unit or rate.",
		Group: "Channels", SupportsMail: true, SupportsInApp: true, CanOptOutMail: false, CanOptOutInApp: false,
	},
	NotifPortalBookingCreated: {
		Label: "Company booked a stay", Description: "Sent to reservations staff when a company books through the corporate portal.",
		Group: "Corporate portal", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifPortalBookingCancelled: {
		Label: "Company cancelled a booking", Description: "Sent to reservations staff when a company cancels a portal booking.",
		Group: "Corporate portal", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifPortalCancellationRequested: {
		Label: "Company requested cancellation", Description: "Sent to reservations staff when a company requests cancellation inside the penalty window.",
		Group: "Corporate portal", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifPaymentSlipReceived: {
		Label: "Company submitted a payment slip", Description: "Sent to billing staff when a company uploads proof of payment.",
		Group: "Corporate portal", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifCleaningAssigned: {
		Label: "Cleaning task assigned", Description: "Sent to a cleaner when a turnover task is assigned to them.",
		Group: "Housekeeping", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifUnitNeedsMaintenance: {
		Label: "Unit needs maintenance", Description: "Sent to staff who can block units when maintenance is flagged.",
		Group: "Housekeeping", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifGuestRequestOpened: {
		Label: "Guest submitted a request", Description: "Sent to eligible staff when a guest submits a request.",
		Group: "Guest requests & AI", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifGuestRequestAssigned: {
		Label: "Guest request assigned", Description: "Sent to the staff member assigned to a request.",
		Group: "Guest requests & AI", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifAIThreadEscalated: {
		Label: "Chat handed over", Description: "Sent to reservations staff when a guest chat is handed over.",
		Group: "Guest requests & AI", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifAIKeyFailing: {
		Label: "AI key stopped working", Description: "Sent to settings managers when OpenAI refuses the property's API key.",
		Group: "Guest requests & AI", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: false,
	},
	NotifAICapNearlyReached: {
		Label: "AI monthly cap nearly reached", Description: "Sent once a month to settings managers when AI spend reaches 80% of the monthly cap.",
		Group: "Guest requests & AI", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifNightAuditCompleted: {
		Label: "Night audit completed", Description: "Sent to night audit operators when a business date closes cleanly.",
		Group: "Finance & night audit", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifNightAuditExceptions: {
		Label: "Night audit finished with exceptions", Description: "Always sent to night audit operators when a business date closes with exceptions to review.",
		Group: "Finance & night audit", SupportsMail: true, SupportsInApp: true, CanOptOutMail: false, CanOptOutInApp: false,
	},
	NotifNightAuditFailed: {
		Label: "Night audit failed", Description: "Always sent to night audit operators when the night audit stops before closing the day.",
		Group: "Finance & night audit", SupportsMail: true, SupportsInApp: true, CanOptOutMail: false, CanOptOutInApp: false,
	},
	NotifOnlineRefundAttention: {
		Label: "Online refund needs attention", Description: "Always sent to staff who can refund when Curlec refuses an online refund.",
		Group: "Finance & night audit", SupportsMail: true, SupportsInApp: true, CanOptOutMail: false, CanOptOutInApp: false,
	},
	NotifEInvoiceRejected: {
		Label: "E-invoice rejected by MyInvois", Description: "Shown in-app to e-invoice managers when MyInvois rejects or invalidates a submission.",
		Group: "Finance & night audit", SupportsMail: false, SupportsInApp: true, CanOptOutMail: false, CanOptOutInApp: true,
	},
	NotifAccountingSyncFailed: {
		Label: "Bukku journal could not be pushed", Description: "Sent to accounting managers when a daily journal needs attention.",
		Group: "Finance & night audit", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: false,
	},
	NotifDoorLockFailed: {
		Label: "Door lock passcode failed", Description: "Sent to staff with lock access when issuing or revoking a TTLock passcode fails.",
		Group: "Operations & governance", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifOnboardingReminder: {
		Label: "Property setup reminder", Description: "Sent to property owners when setup has stalled.",
		Group: "Operations & governance", SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	},
	NotifGoLiveApproved: {
		Label: "Go-live approved", Description: "Always sent to property owners when the property is approved to go live.",
		Group: "Operations & governance", SupportsMail: true, SupportsInApp: true, CanOptOutMail: false, CanOptOutInApp: false,
	},
	NotifGoLiveRejected: {
		Label: "Go-live needs changes", Description: "Always sent to property owners when a go-live request is returned with feedback.",
		Group: "Operations & governance", SupportsMail: true, SupportsInApp: true, CanOptOutMail: false, CanOptOutInApp: false,
	},
	NotifWebhookEndpointDisabled: {
		Label: "Webhook endpoint disabled", Description: "Always sent to property owners when an outgoing webhook endpoint is turned off automatically.",
		Group: "Operations & governance", SupportsMail: true, SupportsInApp: true, CanOptOutMail: false, CanOptOutInApp: false,
	},
	NotifSupportCorrection: {
		Label: "Support money correction", Description: "Always shown in-app to property owners when platform support posts a money correction.",
		Group: "Operations & governance", SupportsMail: false, SupportsInApp: true, CanOptOutMail: false, CanOptOutInApp: false,
	},
	NotifNearbyPlaceRemoved: {
		Label: "Nearby place removed", Description: "Always shown in-app to property owners when a nearby place is removed from the registry.",
		Group: "Operations & governance", SupportsMail: false, SupportsInApp: true, CanOptOutMail: false, CanOptOutInApp: false,
	},
}

func (t NotificationType) Meta() NotificationTypeMeta {
	if meta, ok := notificationTypeRegistry[t]; ok {
		return meta
	}
	return NotificationTypeMeta{
		Label: string(t), Group: "Other",
		SupportsMail: true, SupportsInApp: true, CanOptOutMail: true, CanOptOutInApp: true,
	}
}

func (t NotificationType) Label() string        { return t.Meta().Label }
func (t NotificationType) Description() string  { return t.Meta().Description }
func (t NotificationType) Group() string        { return t.Meta().Group }
func (t NotificationType) SupportsMail() bool   { return t.Meta().SupportsMail }
func (t NotificationType) SupportsInApp() bool  { return t.Meta().SupportsInApp }
func (t NotificationType) CanOptOutMail() bool  { return t.Meta().CanOptOutMail }
func (t NotificationType) CanOptOutInApp() bool { return t.Meta().CanOptOutInApp }
