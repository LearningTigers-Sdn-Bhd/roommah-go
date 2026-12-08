package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/handlers/access/roles"
	"app/handlers/access/staff"
	"app/handlers/access/staffaccess"
	"app/handlers/access/staffbatches"
	"app/handlers/access/staffdeactivations"
	"app/handlers/access/staffimports"
	"app/handlers/access/staffimporttemplates"
	"app/handlers/access/staffinvitations"
	"app/handlers/booking/bookingsources"
	"app/handlers/cleaning/cleaningtaskassignments"
	"app/handlers/cleaning/cleaningtasknotes"
	"app/handlers/cleaning/cleaningtasks"
	"app/handlers/cleaning/cleaningtaskstarts"
	"app/handlers/cleaning/cleaningtaskstatuses"
	"app/handlers/folio/curlecorders"
	"app/handlers/folio/discountremovals"
	"app/handlers/folio/foliocharges"
	"app/handlers/folio/folioclosures"
	"app/handlers/folio/foliocreditrefunds"
	"app/handlers/folio/foliodiscountquotes"
	"app/handlers/folio/foliodiscounts"
	"app/handlers/folio/folioinvoices"
	"app/handlers/folio/folios"
	"app/handlers/folio/foliovoids"
	"app/handlers/folio/linereversals"
	"app/handlers/folio/nightcharges"
	"app/handlers/folio/nightprices"
	"app/handlers/folio/paymentrefunds"
	"app/handlers/folio/payments"
	"app/handlers/folio/paymentvoids"
	"app/handlers/guests/guestanonymizations"
	"app/handlers/guests/guestblacklists"
	"app/handlers/guests/guestdocumentreveals"
	"app/handlers/guests/guestdocuments"
	"app/handlers/guests/guestdocumentscans"
	"app/handlers/guests/guestmatches"
	"app/handlers/guests/guestmerges"
	"app/handlers/guests/guestnotes"
	"app/handlers/guests/guestrequests"
	"app/handlers/guests/guestrequestupdates"
	"app/handlers/guests/guests"
	"app/handlers/guests/guestvip"
	"app/handlers/inventory/availability"
	"app/handlers/inventory/derivedrateplans"
	"app/handlers/inventory/ratecalendar"
	"app/handlers/inventory/ratechildprices"
	"app/handlers/inventory/ratederivations"
	"app/handlers/inventory/ratediscountcopies"
	"app/handlers/inventory/ratediscounts"
	"app/handlers/inventory/rateextensions"
	"app/handlers/inventory/rateplanarchives"
	"app/handlers/inventory/rateplans"
	"app/handlers/inventory/unitarchives"
	"app/handlers/inventory/unitblockcompletions"
	"app/handlers/inventory/unitblocks"
	"app/handlers/inventory/unitgroups"
	"app/handlers/inventory/units"
	"app/handlers/inventory/unittypearchives"
	"app/handlers/inventory/unittypes"
	"app/handlers/operations/calendar"
	"app/handlers/operations/dashboard"
	"app/handlers/operations/nightaudits"
	"app/handlers/operations/notificationreadalls"
	"app/handlers/operations/notificationreads"
	"app/handlers/operations/operations"
	"app/handlers/operations/staffnotifications"
	"app/handlers/reports/maillogs"
	"app/handlers/settings/agegroups"
	"app/handlers/settings/agentpayments"
	"app/handlers/settings/bankaccountorders"
	"app/handlers/settings/bankaccounts"
	"app/handlers/settings/cataloguecodes"
	"app/handlers/settings/catalogues"
	"app/handlers/settings/chargeitemaddons"
	"app/handlers/settings/chargeitems"
	"app/handlers/settings/chargeitemtaxes"
	"app/handlers/settings/companies"
	"app/handlers/settings/discountorders"
	"app/handlers/settings/discounts"
	"app/handlers/settings/guestemailsettings"
	"app/handlers/settings/marketsegments"
	"app/handlers/settings/notificationpreferences"
	"app/handlers/settings/otachecklists"
	"app/handlers/settings/paymentmethods"
	"app/handlers/settings/printsettings"
	"app/handlers/settings/propertycountries"
	"app/handlers/settings/propertysettings"
	"app/handlers/settings/registrationcardsettings"
	"app/handlers/settings/supportmoneysettings"
	"app/handlers/settings/taxes"
	"app/handlers/settings/unitrevenuetaxes"
	"app/handlers/stays/checkinundos"
	"app/handlers/stays/earlycheckouts"
	"app/handlers/stays/registrationcardvoids"
	"app/handlers/stays/stayaddons"
	"app/handlers/stays/staycancellations"
	"app/handlers/stays/staycompanies"
	"app/handlers/stays/stayemails"
	"app/handlers/stays/staygroups"
	"app/handlers/stays/staygroupunits"
	"app/handlers/stays/stayguests"
	"app/handlers/stays/staymarketsegments"
	"app/handlers/stays/staynoshows"
	"app/handlers/stays/stayprecheckinlinks"
	"app/handlers/stays/stayregistrationcards"
	"app/handlers/stays/stayremarks"
	"app/handlers/stays/stays"
	"app/handlers/stays/staysalespeople"
	"app/handlers/stays/staystatuses"
	"app/handlers/stays/staysummaries"
	"app/handlers/stays/staytimelinepreviews"
	"app/handlers/stays/staytimelines"
	"app/handlers/stays/unitassignments"
	"app/handlers/stays/unitautoassigns"
	"app/models"
)

func can(p models.Permission) guards.RequirePermission {
	return guards.RequirePermission{Permission: p}
}

func registerPropertyRoutes(route *routing.Router) {
	route.Prefix("/p/{code}").Middleware(guards.EnsurePropertyAccess{}, auth.RequireVerifiedEmail{}, sharePropertyNavigation{}).Group(func(route *routing.Router) {
		route.Get("", func(r *web.Request) *web.Response {
			prop := guards.CurrentProperty(r)
			return web.Redirect(access.PropertyLandingPath(r, prop, models.CurrentUser(r)))
		}).Name("property.home")

		registerOnboardingRoutes(route)
		registerPropertySettingsRoutes(route)
		registerBookingWebsiteRoutes(route)
		registerUnitRoutes(route)
		registerCleaningRoutes(route)
		registerRateRoutes(route)
		registerGuestCRMRoutes(route)
		registerOperationsRoutes(route)
		registerIntegrationRoutes(route)
		registerUnitOwnerRoutes(route)
		registerFinanceRoutes(route)
		registerPropertyPayoutRoutes(route)
		registerEInvoiceRoutes(route)
		registerAccountingRoutes(route)
		registerReportRoutes(route)
	})
}

func registerGuestCRMRoutes(route *routing.Router) {
	currentGuest := guards.EnsureGuestIsNotMerged{}
	route.Middleware(can(models.PermGuestRequestsView)).Get("/requests", guestrequests.Index).Name("guest-requests.index")
	route.Middleware(can(models.PermGuestRequestsManage)).Post("/requests", guestrequests.Store).Name("guest-requests.store")
	route.Middleware(can(models.PermGuestRequestsView)).Put("/requests/{request}", guestrequestupdates.Update).Name("guest-requests.update")

	route.Middleware(can(models.PermGuestsView)).Group(func(route *routing.Router) {
		route.Get("/guests", guests.Index).Name("guests.index")
		route.Middleware(currentGuest).Get("/guests/{guest}", guests.Show).Name("guests.show")
		route.Post("/guests/matches", guestmatches.Store).Name("guests.matches")
	})
	route.Middleware(can(models.PermGuestsMerge), currentGuest).Post("/guests/{guest}/merge", guestmerges.Store).Name("guests.merge.store")
	route.Middleware(can(models.PermGuestsManage)).Group(func(route *routing.Router) {
		route.Post("/guests", guests.Store).Name("guests.store")
		route.Middleware(currentGuest).Group(func(route *routing.Router) {
			route.Put("/guests/{guest}", guests.Update).Name("guests.update")
			route.Post("/guests/{guest}/vip", guestvip.Store).Name("guests.vip.store")
			route.Delete("/guests/{guest}/vip", guestvip.Destroy).Name("guests.vip.destroy")
			route.Post("/guests/{guest}/notes", guestnotes.Store).Name("guests.notes.store")
		})
	})
	route.Middleware(can(models.PermGuestsBlacklist), currentGuest).Group(func(route *routing.Router) {
		route.Post("/guests/{guest}/blacklist", guestblacklists.Store).Name("guests.blacklist.store")
		route.Delete("/guests/{guest}/blacklist", guestblacklists.Destroy).Name("guests.blacklist.destroy")
	})
	route.Middleware(can(models.PermGuestsAnonymize), currentGuest).
		Post("/guests/{guest}/anonymizations", guestanonymizations.Store).Name("guests.anonymize.store")

	route.Middleware(can(models.PermGuestsViewDocuments)).Group(func(route *routing.Router) {
		route.Middleware(currentGuest).Get("/guests/{guest}/documents", guestdocuments.Index).Name("guests.documents.index")
		route.Middleware(currentGuest).Post("/guests/{guest}/documents/{doc}/reveals", guestdocumentreveals.Store).Name("guests.documents.reveal")
		route.Middleware(currentGuest).Get("/guests/{guest}/documents/{doc}/scans/{side}", guestdocumentscans.Show).Name("guests.documents.scan")
		route.Middleware(can(models.PermGuestsManage), currentGuest).Group(func(route *routing.Router) {
			route.Post("/guests/{guest}/documents", guestdocuments.Store).Name("guests.documents.store")
			route.Delete("/guests/{guest}/documents/{doc}", guestdocuments.Destroy).Name("guests.documents.destroy")
		})
	})
}

func registerRateRoutes(route *routing.Router) {
	route.Middleware(can(models.PermRatesView)).Group(func(route *routing.Router) {
		route.Get("/rates/plans", rateplans.Index).Name("rates.plans.index")
		route.Get("/rates/calendar", ratecalendar.Index).Name("rates.calendar")
	})
	route.Middleware(can(models.PermRatesManage)).Group(func(route *routing.Router) {
		route.Post("/rates/plans", rateplans.Store).Name("rates.plans.store")
		route.Put("/rates/plans/{plan}", rateplans.Update).Name("rates.plans.update")
		route.Post("/rates/plans/{plan}/archives", rateplanarchives.Store).Name("rates.plans.archives.store")
		route.Delete("/rates/plans/{plan}/archives", rateplanarchives.Destroy).Name("rates.plans.archives.destroy")
		route.Get("/rates/plans/{plan}/derivation", ratederivations.Edit).Name("rates.plans.derivation.edit")
		route.Put("/rates/plans/{plan}/derivation", ratederivations.Update).Name("rates.plans.derivation.update")
		route.Post("/rates/plans/{plan}/derivation-previews", ratederivations.Preview).Name("rates.plans.derivation-previews.store")
		route.Post("/rates/plans/{plan}/followers", derivedrateplans.Store).Name("rates.plans.followers.store")
		route.Post("/rates/plans/{plan}/discount-copies", ratediscountcopies.Store).Name("rates.plans.discount-copies.store")
		route.Get("/rates/plans/{plan}/child-prices", ratechildprices.Edit).Name("rates.plans.child-prices.edit")
		route.Put("/rates/plans/{plan}/child-prices", ratechildprices.Update).Name("rates.plans.child-prices.update")
		route.Put("/rates/plans/{plan}/discounts", ratediscounts.Update).Name("rates.plans.discounts.update")
		route.Put("/rates/calendar", ratecalendar.Update).Name("rates.calendar.update")
		route.Post("/rates/plans/{plan}/extensions", rateextensions.Store).Name("rates.plans.extensions.store")
	})
	route.Middleware(can(models.PermReservationsView)).Get("/availability", availability.Index).Name("availability.index")
}

func registerUnitRoutes(route *routing.Router) {
	route.Middleware(can(models.PermUnitsView)).Group(func(route *routing.Router) {
		route.Get("/units", units.Index).Name("units.index")
		route.Get("/unit-types", unittypes.Index).Name("unit-types.index")
	})
	route.Middleware(can(models.PermUnitsManage)).Group(func(route *routing.Router) {
		route.Post("/units", units.Store).Name("units.store")
		route.Put("/units/{unit}", units.Update).Name("units.update")
		route.Post("/units/{unit}/archives", unitarchives.Store).Name("units.archives.store")
		route.Delete("/units/{unit}/archives", unitarchives.Destroy).Name("units.archives.destroy")
		route.Post("/unit-types", unittypes.Store).Name("unit-types.store")
		route.Put("/unit-types/{unitType}", unittypes.Update).Name("unit-types.update")
		route.Post("/unit-types/{unitType}/archives", unittypearchives.Store).Name("unit-types.archives.store")
		route.Delete("/unit-types/{unitType}/archives", unittypearchives.Destroy).Name("unit-types.archives.destroy")
		route.Post("/unit-groups", unitgroups.Store).Name("unit-groups.store")
		route.Put("/unit-groups/{group}", unitgroups.Update).Name("unit-groups.update")
		route.Delete("/unit-groups/{group}", unitgroups.Destroy).Name("unit-groups.destroy")
	})
	route.Middleware(can(models.PermUnitsBlock)).Group(func(route *routing.Router) {
		route.Get("/unit-blocks", unitblocks.Index).Name("unit-blocks.index")
		route.Post("/unit-blocks", unitblocks.Store).Name("unit-blocks.store")
		route.Put("/unit-blocks/{block}", unitblocks.Update).Name("unit-blocks.update")
		route.Delete("/unit-blocks/{block}", unitblocks.Destroy).Name("unit-blocks.destroy")
		route.Post("/unit-blocks/{block}/completions", unitblockcompletions.Store).Name("unit-blocks.completions.store")
	})
}

func registerCleaningRoutes(route *routing.Router) {
	route.Middleware(can(models.PermCleaningView)).Get("/cleaning", cleaningtasks.Index).Name("cleaning.index")
	route.Middleware(can(models.PermCleaningAssign)).Group(func(route *routing.Router) {
		route.Post("/cleaning/tasks", cleaningtasks.Store).Name("cleaning.tasks.store")
		route.Put("/cleaning/tasks/{task}/assignment", cleaningtaskassignments.Update).Name("cleaning.tasks.assignment.update")
	})
	route.Middleware(can(models.PermCleaningUpdate)).Group(func(route *routing.Router) {
		route.Post("/cleaning/tasks/{task}/start", cleaningtaskstarts.Store).Name("cleaning.tasks.start")
		route.Put("/cleaning/tasks/{task}/status", cleaningtaskstatuses.Update).Name("cleaning.tasks.status.update")
		route.Put("/cleaning/tasks/{task}/notes", cleaningtasknotes.Update).Name("cleaning.tasks.notes.update")
	})
}

func registerOperationsRoutes(route *routing.Router) {
	route.Middleware(can(models.PermReservationsView)).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard.show")
		route.Get("/calendar", calendar.Index).Name("calendar.index")
		route.Get("/operations", operations.Index).Name("operations.index")
	})
	route.Middleware(can(models.PermNightAuditRun), guards.EnsurePropertyIsLive{}).Get("/night-audit", nightaudits.Index).Name("night-audit.index")
	route.Middleware(can(models.PermNightAuditRun), guards.EnsurePropertyIsLive{}).Post("/night-audit", nightaudits.Store).Name("night-audit.store")
	route.Middleware(can(models.PermReservationsView)).Get("/stays", stays.Index).Name("stays.index")
	registerArrivalImportRoutes(route)
	registerGroupFolioRoutes(route)
	registerFolioTaxRoutes(route)
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Group(func(route *routing.Router) {
		route.Get("/stay-groups/create", staygroups.Create).Name("stay-groups.create")
		route.Post("/stay-groups", staygroups.Store).Name("stay-groups.store")
		route.Put("/stay-groups/{group}", staygroups.Update).Name("stay-groups.update")
		route.Put("/stay-groups/{group}/company", staycompanies.UpdateGroup).Name("stay-groups.company.update")
		route.Post("/stay-groups/{group}/stays", staygroupunits.Store).Name("stay-groups.stays.store")
	})
	route.Middleware(can(models.PermReservationsView)).Get("/stay-groups/{group}", staygroups.Show).Name("stay-groups.show")
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Get("/stays/create", stays.Create).Name("stays.create")
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Post("/stays", stays.Store).Name("stays.store")
	route.Middleware(can(models.PermReservationsView)).Get("/stays/{stay}", stays.Show).Name("stays.show")
	route.Middleware(can(models.PermReservationsView)).Get("/stays/{stay}/summary", staysummaries.Show).Name("stays.summary")
	route.Middleware(can(models.PermReservationsManage)).Put("/stays/{stay}/guests", stayguests.Update).Name("stays.guests.update")
	route.Middleware(can(models.PermReservationsManage)).Put("/stays/{stay}/company", staycompanies.Update).Name("stays.company.update")
	route.Middleware(can(models.PermReservationsManage)).Put("/stays/{stay}/market-segment", staymarketsegments.Update).Name("stays.market-segment.update")
	route.Middleware(can(models.PermReservationsManage)).Put("/stays/{stay}/sales-person", staysalespeople.Update).Name("stays.sales-person.update")
	route.Middleware(can(models.PermReservationsManage)).Put("/stays/{stay}/remarks", stayremarks.Update).Name("stays.remarks.update")
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Group(func(route *routing.Router) {
		route.Post("/stays/{stay}/add-ons", stayaddons.Store).Name("stays.add-ons.store")
		route.Delete("/stays/{stay}/add-ons/{addOn}", stayaddons.Destroy).Name("stays.add-ons.destroy")
	})
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/status", staystatuses.Store).Name("stays.status.store")
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/cancel", staycancellations.Store).Name("stays.cancel.store")
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/no-show", staynoshows.Store).Name("stays.no-show.store")
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/undo-check-in", checkinundos.Store).Name("stays.undo-check-in.store")
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/early-check-out", earlycheckouts.Store).Name("stays.early-check-out.store")
	route.Middleware(can(models.PermReservationsManage)).Get("/stays/{stay}/unit-assignment", unitassignments.Show).Name("stays.unit-assignment.show")
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/unit-assignment", unitassignments.Store).Name("stays.unit-assignment.store")
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/auto-assign", unitautoassigns.Store).Name("stays.auto-assign.store")
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/timeline-preview", staytimelinepreviews.Store).Name("stays.timeline.preview")
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Put("/stays/{stay}/timeline", staytimelines.Update).Name("stays.timeline.update")
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/emails", stayemails.Store).Name("stays.emails.store")
	route.Middleware(can(models.PermRegistrationCardView), guards.EnsurePropertyIsLive{}).Get("/stays/{stay}/registration-card", stayregistrationcards.Show).Name("stays.registration-card.show")
	route.Middleware(can(models.PermRegistrationCardSendLink), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/pre-check-in-link", stayprecheckinlinks.Store).Name("stays.pre-check-in-link.store")
	route.Middleware(can(models.PermRegistrationCardVoid)).Post("/stays/{stay}/registration-cards/{card}/void", registrationcardvoids.Store).Name("stays.registration-cards.void")
	route.Middleware(can(models.PermReservationsChangePrice)).Post("/stays/{stay}/night-prices", nightprices.Store).Name("stays.night-prices.store")
	route.Middleware(can(models.PermReservationsView)).Get("/stays/{stay}/folio", folios.Show).Name("stays.folio")
	route.Middleware(can(models.PermFolioPrintVoucher)).Get("/stays/{stay}/invoice", folioinvoices.Show).Name("stays.invoice")
	route.Middleware(can(models.PermFolioPostCharge)).Post("/stays/{stay}/charges", foliocharges.Store).Name("stays.charges.store")
	route.Middleware(can(models.PermFolioPostCharge)).Post("/stays/{stay}/night-charges", nightcharges.Store).Name("stays.night-charges.store")
	route.Middleware(can(models.PermPaymentRecord), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/payments", payments.Store).Name("stays.payments.store")
	route.Middleware(can(models.PermPaymentRecord), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/curlec-orders", curlecorders.Store).Name("stays.curlec-orders.store")
	route.Middleware(can(models.PermPaymentRefund), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/payments/{payment}/refunds", paymentrefunds.Store).Name("stays.payments.refunds.store")
	route.Middleware(can(models.PermPaymentRefund), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/credit-refunds", foliocreditrefunds.Store).Name("stays.credit-refunds.store")
	route.Middleware(can(models.PermPaymentRefund), guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/payments/{payment}/voids", paymentvoids.Store).Name("stays.payments.voids.store")
	route.Middleware(can(models.PermFolioReverse)).Post("/stays/{stay}/folio-lines/{line}/reversals", linereversals.Store).Name("stays.folio-lines.reversals.store")
	route.Middleware(can(models.PermFolioDiscount)).Group(func(route *routing.Router) {
		route.Post("/stays/{stay}/discount-quotes", foliodiscountquotes.Store).Name("stays.discount-quotes.store")
		route.Post("/stays/{stay}/discounts", foliodiscounts.Store).Name("stays.discounts.store")
		route.Post("/stays/{stay}/folio-lines/{line}/discount-removals", discountremovals.Store).Name("stays.folio-lines.discount-removals.store")
	})
	route.Middleware(can(models.PermFolioClose)).Post("/stays/{stay}/folio-closures", folioclosures.Store).Name("stays.folio-closures.store")
	route.Middleware(can(models.PermFolioReopen)).Delete("/stays/{stay}/folio-closures", folioclosures.Destroy).Name("stays.folio-closures.destroy")
	route.Middleware(can(models.PermFolioVoid)).Post("/stays/{stay}/folio-voids", foliovoids.Store).Name("stays.folio-voids.store")
}

func registerPropertySettingsRoutes(route *routing.Router) {
	route.Middleware(can(models.PermSettingsManage)).Group(func(route *routing.Router) {
		route.Get("/settings/property", propertysettings.Edit).Name("settings.property.edit")
		route.Get("/settings/age-groups", agegroups.Edit).Name("settings.age-groups.edit")
		route.Put("/settings/age-groups", agegroups.Update).Name("settings.age-groups.update")
		route.Get("/settings/printing", printsettings.Edit).Name("settings.printing.edit")
		route.Put("/settings/printing", printsettings.Update).Name("settings.printing.update")
		route.Middleware(requirePropertyOwner{}).Get("/settings/country", propertycountries.Edit).Name("settings.country.edit")
		route.Middleware(requirePropertyOwner{}).Put("/settings/country", propertycountries.Update).Name("settings.country.update")
		route.Get("/settings/ota-checklist", otachecklists.Edit).Name("settings.ota-checklist.edit")
		route.Put("/settings/ota-checklist/{ota}", otachecklists.Update).Name("settings.ota-checklist.update")
		route.Put("/settings/property", propertysettings.Update).Name("settings.property.update")
		route.Middleware(requirePropertyOwner{}).Put("/settings/support", supportmoneysettings.Update).Name("settings.support.update")
		registerCatalogueRoutes(route)
		route.Get("/settings/booking-sources", bookingsources.Index).Name("settings.booking-sources.index")
		route.Get("/settings/market-segments", marketsegments.Index).Name("settings.market-segments.index")
		route.Post("/settings/market-segments", marketsegments.Store).Name("settings.market-segments.store")
		route.Put("/settings/market-segments/{segment}", marketsegments.Update).Name("settings.market-segments.update")
		route.Delete("/settings/market-segments/{segment}", marketsegments.Destroy).Name("settings.market-segments.destroy")
		route.Post("/settings/booking-sources", bookingsources.Store).Name("settings.booking-sources.store")
		route.Put("/settings/booking-sources/{source}", bookingsources.Update).Name("settings.booking-sources.update")
		route.Delete("/settings/booking-sources/{source}", bookingsources.Destroy).Name("settings.booking-sources.destroy")
		route.Get("/settings/emails", guestemailsettings.Index).Name("settings.emails.index")
		route.Put("/settings/emails/{kind}", guestemailsettings.Update).Name("settings.emails.update")
		route.Delete("/settings/emails/{kind}", guestemailsettings.Destroy).Name("settings.emails.destroy")
		route.Get("/settings/mail-log", maillogs.Index).Name("settings.mail-log.index")
		route.Get("/settings/registration-card", registrationcardsettings.Edit).Name("settings.registration-card.edit")
		route.Put("/settings/registration-card", registrationcardsettings.Update).Name("settings.registration-card.update")
	})

	route.Middleware(can(models.PermNotificationsView)).Group(func(route *routing.Router) {
		route.Get("/notifications", staffnotifications.Index).Name("notifications.index")
		route.Post("/notifications/read-all", notificationreadalls.Store).Name("notifications.read-all")
		route.Post("/notifications/{notification}/read", notificationreads.Store).Name("notifications.read")
		route.Get("/settings/notifications", notificationpreferences.Edit).Name("settings.notifications.edit")
		route.Put("/settings/notifications", notificationpreferences.Update).Name("settings.notifications.update")
	})

	route.Middleware(can(models.PermStaffView)).Get("/settings/staff", staff.Index).Name("settings.staff.index")

	route.Middleware(can(models.PermStaffManage)).Group(func(route *routing.Router) {
		route.Post("/settings/invitations", staffinvitations.Store).Name("settings.staff.invitations.store")
		route.Delete("/settings/invitations/{invitation}", staffinvitations.Destroy).Name("settings.staff.invitations.destroy")
		route.Get("/settings/staff/bulk", staffbatches.Create).Name("settings.staff.bulk.create")
		route.Post("/settings/staff/bulk", staffbatches.Store).Name("settings.staff.bulk.store")
		route.Post("/settings/staff/import", staffimports.Store).Name("settings.staff.imports.store")
		route.Get("/settings/staff/import-template/{format}", staffimporttemplates.Show).Name("settings.staff.import-templates.show")
		route.Post("/settings/staff/{user}/deactivations", staffdeactivations.Store).Name("settings.staff.deactivations.store")
		route.Delete("/settings/staff/{user}/deactivations", staffdeactivations.Destroy).Name("settings.staff.deactivations.destroy")
		route.Post("/settings/staff/access", staffaccess.Store).Name("settings.staff.access.store")
	})

	route.Middleware(can(models.PermRolesManage)).Group(func(route *routing.Router) {
		route.Post("/settings/roles", roles.Store).Name("settings.roles.store")
		route.Put("/settings/roles/{role}", roles.Update).Name("settings.roles.update")
	})
}

func registerCatalogueRoutes(route *routing.Router) {
	route.Get("/settings/catalogues", catalogues.Index).Name("settings.catalogues.index")
	route.Put("/settings/catalogues/{catalogue}/{item}/code", cataloguecodes.Update).Name("settings.catalogues.code.update")
	route.Get("/settings/discounts", discounts.Index).Name("settings.discounts.index")
	route.Post("/settings/discounts", discounts.Store).Name("settings.discounts.store")
	route.Put("/settings/discounts/{discount}", discounts.Update).Name("settings.discounts.update")
	route.Put("/settings/discount-order", discountorders.Update).Name("settings.discount-order.update")
	route.Get("/settings/bank-accounts", bankaccounts.Index).Name("settings.bank-accounts.index")
	route.Post("/settings/bank-accounts", bankaccounts.Store).Name("settings.bank-accounts.store")
	route.Put("/settings/bank-accounts/{account}", bankaccounts.Update).Name("settings.bank-accounts.update")
	route.Delete("/settings/bank-accounts/{account}", bankaccounts.Destroy).Name("settings.bank-accounts.destroy")
	route.Put("/settings/bank-account-order", bankaccountorders.Update).Name("settings.bank-account-order.update")
	route.Post("/settings/charge-items", chargeitems.Store).Name("settings.charge-items.store")
	route.Put("/settings/charge-items/{item}", chargeitems.Update).Name("settings.charge-items.update")
	route.Get("/settings/charge-items/{item}/add-ons", chargeitemaddons.Edit).Name("settings.charge-items.add-ons.edit")
	route.Put("/settings/charge-items/{item}/add-ons", chargeitemaddons.Update).Name("settings.charge-items.add-ons.update")
	route.Put("/settings/charge-items/{item}/taxes", chargeitemtaxes.Update).Name("settings.charge-items.taxes.update")
	route.Put("/settings/unit-revenue-taxes", unitrevenuetaxes.Update).Name("settings.unit-revenue-taxes.update")
	route.Get("/settings/agent-payments", agentpayments.Edit).Name("settings.agent-payments.edit")
	route.Put("/settings/agent-payments", agentpayments.Update).Name("settings.agent-payments.update")
	route.Post("/settings/companies", companies.Store).Name("settings.companies.store")
	route.Put("/settings/companies/{company}", companies.Update).Name("settings.companies.update")
	route.Post("/settings/taxes", taxes.Store).Name("settings.taxes.store")
	route.Put("/settings/taxes/{tax}", taxes.Update).Name("settings.taxes.update")
	route.Post("/settings/payment-methods", paymentmethods.Store).Name("settings.payment-methods.store")
	route.Put("/settings/payment-methods/{method}", paymentmethods.Update).Name("settings.payment-methods.update")
}
