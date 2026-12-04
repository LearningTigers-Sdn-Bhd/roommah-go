package guestprecheckin

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type DetailsForm struct {
	Name                string     `json:"name"`
	Email               *string    `json:"email" transform:"lowercase"`
	Phone               *string    `json:"phone"`
	NationalityCode     *string    `json:"nationality_code"`
	DateOfBirth         *date.Date `json:"date_of_birth"`
	AddressLine1        *string    `json:"address_line1"`
	City                *string    `json:"city"`
	CountryCode         *string    `json:"country_code"`
	VehiclePlate        *string    `json:"vehicle_plate"`
	ExpectedArrivalTime *string    `json:"expected_arrival_time"`
	Remarks             *string    `json:"remarks"`
}

func (f *DetailsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(40)),
		rule.Field(&f.NationalityCode, rule.Max(4)),
		rule.Field(&f.AddressLine1, rule.Max(255)),
		rule.Field(&f.City, rule.Max(100)),
		rule.Field(&f.CountryCode, rule.Max(4)),
		rule.Field(&f.VehiclePlate, rule.Max(40)),
		rule.Field(&f.ExpectedArrivalTime, rule.Max(16)),
		rule.Field(&f.Remarks, rule.Max(500)),
	)
}

func Show(r *web.Request) *web.Response {
	gs := appmiddleware.CurrentGuestStay(r)
	card, err := actions.PrepareRegistrationCard(r, &gs.Property, gs.Stay)
	if err != nil {
		return web.Fail(err)
	}
	guest, err := model.Query[models.Guest]().WhereEq("id", gs.Stay.GuestID).WhereEq("property_id", gs.Property.ID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	docs, err := model.Query[models.GuestIdentityDocument]().
		WhereEq("property_id", gs.Property.ID).WhereEq("guest_id", guest.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	signedURLs, err := buildGuestSubURLs(r, gs.Property.Code, gs.Stay.ID, gs.ExpiresAt)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Guest/PreCheckIn", buildPreCheckInProps(gs, guest, card, docs, signedURLs))
}

func buildPreCheckInProps(
	gs *appmiddleware.GuestStayContext,
	guest models.Guest,
	card models.RegistrationCard,
	docs []models.GuestIdentityDocument,
	signedURLs map[string]string,
) inertia.Props {
	maskedDocs := make([]map[string]any, len(docs))
	for i, d := range docs {
		maskedDocs[i] = map[string]any{
			"id": d.ID, "docType": d.DocType.Label(), "maskedNumber": d.MaskedNumber(),
			"hasFrontScan": d.HasFrontScan(), "hasBackScan": d.HasBackScan(),
		}
	}
	unitName, unitTypeName := "", ""
	if gs.Stay.Unit != nil {
		unitName = gs.Stay.Unit.Name
	}
	if gs.Stay.UnitType != nil {
		unitTypeName = gs.Stay.UnitType.Name
	}
	return inertia.Props{
		"propertyName": gs.Property.Name,
		"stay": map[string]any{
			"reference": gs.Stay.Reference, "arrivalDate": gs.Stay.ArrivalDate.String(),
			"departureDate": gs.Stay.DepartureDate.String(),
			"nights":        gs.Stay.ArrivalDate.DaysUntil(gs.Stay.DepartureDate),
			"unitName":      unitName, "unitTypeName": unitTypeName,
		},
		"guest": map[string]any{
			"name": guest.Name, "email": guest.Email, "phone": guest.Phone,
			"nationalityCode": guest.NationalityCode, "dateOfBirth": guest.DateOfBirth,
			"addressLine1": guest.AddressLine1, "city": guest.City, "countryCode": guest.CountryCode,
		},
		"card": map[string]any{
			"number": card.Number, "status": card.Status.Badge(),
			"isSigned":     card.Status == models.RegistrationSigned,
			"vehiclePlate": card.VehiclePlate, "expectedArrivalTime": card.ExpectedArrivalTime,
			"remarks": card.Remarks,
		},
		"documents": maskedDocs,
		"docTypes": []models.EnumOption{
			{Value: string(models.DocMyKad), Label: models.DocMyKad.Label()},
			{Value: string(models.DocPassport), Label: models.DocPassport.Label()},
			{Value: string(models.DocOther), Label: models.DocOther.Label()},
		},
		"urls": signedURLs,
	}
}

func Store(r *web.Request) *web.Response {
	gs := appmiddleware.CurrentGuestStay(r)
	form, err := r.Validate[DetailsForm]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = actions.UpdateGuestPreCheckIn(r, &gs.Property, gs.Stay, actions.PreCheckInInput{
		Name:                form.Name,
		Email:               form.Email,
		Phone:               form.Phone,
		NationalityCode:     form.NationalityCode,
		DateOfBirth:         form.DateOfBirth,
		AddressLine1:        form.AddressLine1,
		City:                form.City,
		CountryCode:         form.CountryCode,
		VehiclePlate:        form.VehiclePlate,
		ExpectedArrivalTime: form.ExpectedArrivalTime,
		Remarks:             form.Remarks,
	})
	if err != nil {
		if errors.Is(err, actions.ErrCardAlreadySigned) {
			return web.Invalid("name", err.Error())
		}
		return web.Fail(err)
	}

	nextURL, err := urls.TemporarySignedRouteUntil(r, "guest.pre-check-in.show", gs.ExpiresAt, "code", gs.Property.Code, "stay", gs.Stay.ID)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Your details were saved.")
	return web.Redirect(nextURL)
}

func buildGuestSubURLs(r *web.Request, code string, stayID int64, expiresAt time.Time) (map[string]string, error) {
	preShow, err := urls.TemporarySignedRouteUntil(r, "guest.pre-check-in.show", expiresAt, "code", code, "stay", stayID)
	if err != nil {
		return nil, err
	}
	preStore, err := urls.TemporarySignedRouteUntil(r, "guest.pre-check-in.store", expiresAt, "code", code, "stay", stayID)
	if err != nil {
		return nil, err
	}
	docStore, err := urls.TemporarySignedRouteUntil(r, "guest.pre-check-in.documents.store", expiresAt, "code", code, "stay", stayID)
	if err != nil {
		return nil, err
	}
	cardShow, err := urls.TemporarySignedRouteUntil(r, "guest.registration-card.show", expiresAt, "code", code, "stay", stayID)
	if err != nil {
		return nil, err
	}
	cardSign, err := urls.TemporarySignedRouteUntil(r, "guest.registration-card.sign", expiresAt, "code", code, "stay", stayID)
	if err != nil {
		return nil, err
	}
	return map[string]string{
		"preCheckIn":       preShow,
		"saveDetails":      preStore,
		"uploadDocument":   docStore,
		"registrationCard": cardShow,
		"signCard":         cardSign,
	}, nil
}

var _ = http.StatusOK
