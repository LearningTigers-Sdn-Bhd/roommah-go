package stays

import (
	"fmt"
	"slices"

	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/transport"
	"app/features"
	"app/models"
)

// attachStayLinks adds the links to the stay's group, transport and facilities pages.
func attachStayLinks(r *web.Request, prop *models.Property, stay models.Stay, props inertia.Props) error {
	base := fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID)
	modes, err := transport.Modes(r, prop)
	if err != nil {
		return err
	}
	if slices.Contains(modes, models.TransportRoad) || (len(modes) > 0 && !stay.IsDayUse()) {
		props["transportUrl"] = base + "/transport"
	}
	if stay.StayGroupID != nil {
		props["groupUrl"] = fmt.Sprintf("/p/%s/stay-groups/%d", prop.Code, *stay.StayGroupID)
	}
	if active, fErr := feature.For(prop).Active(r, features.Facilities); fErr == nil && active {
		props["facilitiesUrl"] = base + "/facilities"
	}
	return nil
}
