package aiassistantsettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/actions/core"
	"app/guards"
)

type generalSettingsProp struct {
	HasKey                 bool    `json:"hasKey"`
	CapUSD                 *string `json:"capUsd"`
	HandoverMessage        *string `json:"handoverMessage"`
	DefaultHandoverMessage string  `json:"defaultHandoverMessage"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	setting, err := core.EnsurePropertySettings(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	status, err := aiassistant.BuildStatus(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/AiAssistantGeneral", inertia.Props{
		"base": "/p/" + prop.Code + "/settings/ai-assistant",
		"settings": generalSettingsProp{
			HasKey:                 aiassistant.HasKey(&setting),
			CapUSD:                 aiassistant.MicrosToDollars(setting.AIMonthlyCapMicros),
			HandoverMessage:        setting.AIHandoverMessage,
			DefaultHandoverMessage: aiassistant.DefaultHandoverMessage,
		},
		"status": status,
	}).WithHeader("Cache-Control", "no-store")
}
