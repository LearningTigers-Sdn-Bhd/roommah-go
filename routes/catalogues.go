package routes

import (
	"go.laravel.com/routing"

	"app/handlers/settings/agentpayments"
	"app/handlers/settings/bankaccountorders"
	"app/handlers/settings/bankaccounts"
	"app/handlers/settings/cataloguecodes"
	"app/handlers/settings/catalogues"
	"app/handlers/settings/chargeitemaddons"
	"app/handlers/settings/chargeitems"
	"app/handlers/settings/chargeitemtaxes"
	"app/handlers/settings/companies"
	"app/handlers/settings/dayusetaxes"
	"app/handlers/settings/discountorders"
	"app/handlers/settings/discounts"
	"app/handlers/settings/paymentmethods"
	"app/handlers/settings/taxes"
	"app/handlers/settings/unitrevenuetaxes"
)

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
	route.Put("/settings/day-use-taxes", dayusetaxes.Update).Name("settings.day-use-taxes.update")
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
