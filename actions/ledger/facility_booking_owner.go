package ledger

import (
	"context"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// facilityOwner is the event or stay a booking belongs to, with the folio it charges to.
type facilityOwner struct {
	EventID *int64
	StayID  *int64
	Event   *models.Event
	Stay    *models.Stay
	Folio   models.Folio
}

func (o facilityOwner) subject() (string, int64) {
	if o.EventID != nil {
		return "event", *o.EventID
	}
	return "stay", *o.StayID
}

func (o facilityOwner) bookingStatus() models.FacilityBookingStatus {
	if o.Event != nil {
		return o.Event.Status.BookingStatus()
	}
	return models.FacilityBookingConfirmed
}

func lockEventOwner(ctx context.Context, prop *models.Property, eventID int64) (facilityOwner, error) {
	event, err := lockEvent(ctx, prop.ID, eventID)
	if err != nil {
		return facilityOwner{}, err
	}
	if !event.Status.Open() {
		return facilityOwner{}, errEventNotOpen
	}
	folio, err := eventFolio(ctx, prop.ID, event.ID, true)
	if err != nil {
		return facilityOwner{}, err
	}
	return facilityOwner{EventID: &event.ID, Event: &event, Folio: folio}, nil
}

func lockStayOwner(ctx context.Context, prop *models.Property, stayID int64, f models.Facility, chargeTo string) (facilityOwner, error) {
	stay, err := LockStay(ctx, prop.ID, stayID)
	if err != nil {
		return facilityOwner{}, err
	}
	if stay.Status != models.StayConfirmed && stay.Status != models.StayCheckedIn {
		return facilityOwner{}, errStayNotLive
	}
	folio, err := stayChargeToFolio(ctx, prop, stay, f, chargeTo)
	if err != nil {
		return facilityOwner{}, err
	}
	return facilityOwner{StayID: &stay.ID, Stay: &stay, Folio: folio}, nil
}

// stayChargeToFolio resolves Charge to: "" is the folio the stay's routing sends the facility charge to, "stay" the
// stay's own folio (created when missing), and "f{id}" an open folio of the stay or of its stay group.
func stayChargeToFolio(ctx context.Context, prop *models.Property, stay models.Stay, f models.Facility, chargeTo string) (models.Folio, error) {
	switch chargeTo = strings.TrimSpace(chargeTo); {
	case chargeTo == "":
		item, err := model.Query[models.ChargeItem]().WhereEq("id", f.ChargeItemID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.Folio{}, err
		}
		key, err := itemChargeRoutingKey(ctx, prop.ID, &item)
		if err != nil {
			return models.Folio{}, err
		}
		return targetFolioForCharge(ctx, prop, stay, key)
	case chargeTo == "stay":
		return FindOrCreateFolio(ctx, prop, &stay)
	case strings.HasPrefix(chargeTo, "f"):
		id, err := strconv.ParseInt(chargeTo[1:], 10, 64)
		if err != nil {
			return models.Folio{}, errFolioNotOfOwner
		}
		folio, err := db.SelectOne[models.Folio](ctx, `
			select * from folios where property_id = ? and id = ? and status <> 'voided' and (stay_id = ?
				or (?::bigint is not null and (master_stay_group_id = ?::bigint or third_party_stay_group_id = ?::bigint)))
			for update`, prop.ID, id, stay.ID, stay.StayGroupID, stay.StayGroupID, stay.StayGroupID)
		if db.IsNotFound(err) {
			return models.Folio{}, errFolioNotOfOwner
		}
		return folio, err
	default:
		return models.Folio{}, errFolioNotOfOwner
	}
}

// ChargeToOption is one folio a stay's facility booking can charge to.
type ChargeToOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// StayChargeToOptions lists the stay's own folio and the open master and third-party folios of its group.
func StayChargeToOptions(ctx context.Context, prop *models.Property, stay models.Stay) ([]ChargeToOption, error) {
	type row struct {
		ID     int64
		Number string
		Kind   string
		Payer  *string
	}
	rows, err := db.Select[row](ctx, `
		select f.id, f.number,
			case when f.stay_id is not null then 'Unit folio' when f.master_stay_group_id is not null then 'Master folio' else 'Third-party folio' end as kind,
			coalesce(c.name, g.name) as payer
		from folios f left join companies c on c.id = f.payer_company_id left join guests g on g.id = f.payer_guest_id
		where f.property_id = ? and f.status = 'open' and (f.stay_id = ?
			or (?::bigint is not null and (f.master_stay_group_id = ?::bigint or f.third_party_stay_group_id = ?::bigint)))
		order by (f.stay_id is null), f.id`, prop.ID, stay.ID, stay.StayGroupID, stay.StayGroupID, stay.StayGroupID)
	if err != nil {
		return nil, err
	}
	out := []ChargeToOption{{Value: "", Label: "Default (routing rules)"}}
	hasStayFolio := false
	for _, r := range rows {
		label := r.Kind + " · " + r.Number
		if r.Payer != nil {
			label += " · " + *r.Payer
		}
		hasStayFolio = hasStayFolio || r.Kind == "Unit folio"
		out = append(out, ChargeToOption{Value: "f" + strconv.FormatInt(r.ID, 10), Label: label})
	}
	if !hasStayFolio {
		out = append(out, ChargeToOption{Value: "stay", Label: "Unit folio (new)"})
	}
	return out, nil
}
