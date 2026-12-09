package guestregistrationcards

import (
	"errors"
	"io"

	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/guestapp"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

const maxSignatureBytes = 512 << 10

type SignCardForm struct {
	Locale           string      `json:"locale"`
	SignerName       string      `json:"signer_name"`
	TickedItemIDs    []int64     `json:"ticked_item_ids"`
	MarketingConsent bool        `json:"marketing_consent"`
	Signature        *web.Upload `json:"signature"`
}

func (f *SignCardForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SignerName, rule.Required, rule.Max(200)),
		rule.Field(&f.Signature, rule.Mimes("image/png"), rule.Max(maxSignatureBytes/1024)),
	)
}

type localeLink struct {
	Value string `json:"value"`
	Label string `json:"label"`
	URL   string `json:"url"`
}

func Show(r *web.Request) *web.Response {
	gs := guards.CurrentGuestStay(r)
	card, err := guestapp.PrepareRegistrationCard(r, &gs.Property, gs.Stay)
	if err != nil {
		return web.Fail(err)
	}
	var requested *models.Locale
	if loc, ok := models.ParseLocale(r.URL.Query().Get("locale")); ok {
		requested = &loc
	}
	resolved, err := ledger.ResolveRegistrationTermsForStay(r, &gs.Property, gs.Stay, requested)
	if err != nil {
		return web.Fail(err)
	}
	if resolved == nil {
		if err := ledger.SeedDefaultRegistrationTerms(r, &gs.Property); err != nil {
			return web.Fail(err)
		}
		resolved, err = ledger.ResolveRegistrationTermsForStay(r, &gs.Property, gs.Stay, requested)
		if err != nil || resolved == nil {
			return web.Fail(err)
		}
	}
	resolved.Terms.Body = ledger.RenderTermsText(r, &gs.Property, resolved.Terms.Body)

	preURL, err := urls.TemporarySignedRouteUntil(r, "guest.pre-check-in.show", gs.ExpiresAt, "code", gs.Property.Code, "stay", gs.Stay.ID)
	if err != nil {
		return web.Fail(err)
	}
	signURL, err := urls.TemporarySignedRouteUntil(r, "guest.registration-card.sign", gs.ExpiresAt, "code", gs.Property.Code, "stay", gs.Stay.ID)
	if err != nil {
		return web.Fail(err)
	}
	localeLinks, err := buildGuestLocaleLinks(r, gs, resolved.Locales)
	if err != nil {
		return web.Fail(err)
	}

	guestName := ""
	if gs.Stay.Guest != nil {
		guestName = gs.Stay.Guest.Name
	}

	return inertia.Render("Guest/RegistrationCard", inertia.Props{
		"propertyName": gs.Property.Name,
		"stay": map[string]any{
			"reference":     gs.Stay.Reference,
			"arrivalDate":   gs.Stay.ArrivalDate.String(),
			"departureDate": gs.Stay.DepartureDate.String(),
		},
		"guestName": guestName,
		"card": map[string]any{
			"number":   card.Number,
			"status":   card.Status.Badge(),
			"isSigned": card.Status == models.RegistrationSigned,
			"snapshot": card.Snapshot,
		},
		"terms":   resolved,
		"locale":  string(resolved.Locale),
		"locales": localeLinks,
		"labels":  ledger.RegistrationCardLabels(resolved.Locale),
		"urls": map[string]string{
			"preCheckIn": preURL,
			"signCard":   signURL,
		},
	})
}

func Store(r *web.Request) *web.Response {
	gs := guards.CurrentGuestStay(r)
	form, err := r.Validate[SignCardForm]()
	if err != nil {
		return web.Fail(err)
	}

	var sigBytes []byte
	if form.Signature != nil {
		if f, openErr := form.Signature.Open(); openErr == nil {
			defer f.Close()
			sigBytes, _ = io.ReadAll(io.LimitReader(f, maxSignatureBytes+1))
		}
	}
	var requested *models.Locale
	if loc, ok := models.ParseLocale(form.Locale); ok {
		requested = &loc
	}

	_, err = guestapp.SignRegistrationCard(r, &gs.Property, gs.Stay, guestapp.SignRegistrationCardInput{
		Locale:           requested,
		SignerName:       form.SignerName,
		TickedItemIDs:    form.TickedItemIDs,
		MarketingConsent: form.MarketingConsent,
		SignaturePNG:     sigBytes,
	})
	if err != nil {
		switch {
		case errors.Is(err, guestapp.ErrChecklistIncomplete):
			return web.Invalid("ticked_item_ids", err.Error())
		case errors.Is(err, guestapp.ErrSignerNameRequired), errors.Is(err, guestapp.ErrCardAlreadySigned):
			return web.Invalid("signer_name", err.Error())
		case errors.Is(err, guestapp.ErrSignatureInvalid):
			return web.Invalid("signature", err.Error())
		default:
			return web.Fail(err)
		}
	}

	cardURL, err := urls.TemporarySignedRouteUntil(r, "guest.registration-card.show", gs.ExpiresAt, "code", gs.Property.Code, "stay", gs.Stay.ID)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Registration card signed. Thank you!")
	return web.Redirect(cardURL)
}

func buildGuestLocaleLinks(r *web.Request, gs *guards.GuestStayContext, locales []models.Locale) ([]localeLink, error) {
	out := make([]localeLink, 0, len(locales))
	for _, loc := range locales {
		u, err := urls.TemporarySignedRouteUntil(r, "guest.registration-card.show", gs.ExpiresAt, "code", gs.Property.Code, "stay", gs.Stay.ID, "locale", string(loc))
		if err != nil {
			return nil, err
		}
		out = append(out, localeLink{Value: string(loc), Label: loc.Label(), URL: u})
	}
	return out, nil
}
