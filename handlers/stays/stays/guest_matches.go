package stays

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

func guestMatchesURL(r *web.Request, code string) string {
	if guards.HasPermission(r, models.PermGuestsView) {
		return "/p/" + code + "/guests/matches"
	}
	return ""
}

// attachReturningGuest tells staff when a self-service walk-in looks like a known guest. Staff merge the profiles:
// linking them automatically would show a stored profile to whoever typed its email or phone.
func attachReturningGuest(r *web.Request, prop *models.Property, stay models.Stay, props inertia.Props) error {
	if stay.ConciergeWalkInKey == nil || !guards.HasPermission(r, models.PermGuestsView) {
		return nil
	}
	guest, err := model.Query[models.Guest]().WhereEq("property_id", prop.ID).Find(r, stay.GuestID)
	if err != nil {
		return err
	}
	matches, err := ledger.MatchGuests(r, prop, ledger.GuestMatchInput{
		Name: guest.Name, Email: guest.Email, Phone: guest.Phone, DateOfBirth: guest.DateOfBirth, ExcludeGuestID: guest.ID,
	}, guards.HasPermission(r, models.PermGuestsViewDocuments))
	if err != nil {
		return err
	}
	if len(matches) > 0 && matches[0].Strong {
		props["returningGuestUrl"] = fmt.Sprintf("/p/%s/guests/%d", prop.Code, guest.ID)
	}
	return nil
}
