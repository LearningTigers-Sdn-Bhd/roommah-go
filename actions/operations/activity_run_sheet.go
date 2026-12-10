package operations

import (
	"context"
	"fmt"
	"sort"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type ActivityParticipant struct {
	BookingID int64        `json:"bookingId"`
	Owner     string       `json:"owner"`
	Ref       string       `json:"ref"`
	Href      string       `json:"href"`
	IsEvent   bool         `json:"isEvent"`
	Quantity  int          `json:"quantity"`
	Adults    int          `json:"adults"`
	Children  int          `json:"children"`
	Private   bool         `json:"private"`
	Phone     string       `json:"phone"`
	Dietary   string       `json:"dietary"`
	Notes     string       `json:"notes"`
	Status    models.Badge `json:"status"`
}

type ActivitySlot struct {
	FacilityID   int64                 `json:"facilityId"`
	Facility     string                `json:"facility"`
	Date         string                `json:"date"`
	StartsAt     string                `json:"startsAt"`
	EndsAt       string                `json:"endsAt"`
	Capacity     int                   `json:"capacity"`
	Unit         string                `json:"unit"`
	Booked       int                   `json:"booked"`
	Bookings     int                   `json:"bookings"`
	IsSession    bool                  `json:"isSession"`
	NeedsGuide   bool                  `json:"needsGuide"`
	NeedsBoat    bool                  `json:"needsBoat"`
	GuideID      *int64                `json:"guideId"`
	GuideName    string                `json:"guideName"`
	GuideActive  bool                  `json:"guideActive"`
	BoatID       *int64                `json:"boatId"`
	BoatName     string                `json:"boatName"`
	BoatSeats    *int                  `json:"boatSeats"`
	BoatActive   bool                  `json:"boatActive"`
	Participants []ActivityParticipant `json:"participants"`
}

type CrewOption struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Seats *int   `json:"seats,omitempty"`
}

type ActivityRunSheetData struct {
	Date   string         `json:"date"`
	From   string         `json:"from"`
	To     string         `json:"to"`
	Slots  []ActivitySlot `json:"slots"`
	Guides []CrewOption   `json:"guides"`
	Boats  []CrewOption   `json:"boats"`
}

// PropertyHasActivity reports whether the property defines at least one activity (active or inactive).
func PropertyHasActivity(ctx context.Context, propertyID int64) (bool, error) {
	return db.SelectOne[bool](ctx, "select exists(select 1 from facilities where property_id = ? and kind = 'activity')", propertyID)
}

type activityBookingRow struct {
	ID         int64                        `db:"id"`
	FacilityID int64                        `db:"facility_id"`
	Date       date.Date                    `db:"booking_date"`
	EventID    *int64                       `db:"event_id"`
	StayID     *int64                       `db:"stay_id"`
	StartsAt   string                       `db:"starts_at"`
	EndsAt     string                       `db:"ends_at"`
	Quantity   int                          `db:"quantity"`
	Children   int                          `db:"children"`
	Private    bool                         `db:"private"`
	Status     models.FacilityBookingStatus `db:"status"`
	Notes      string                       `db:"notes"`
	Owner      string                       `db:"owner"`
	Ref        string                       `db:"ref"`
	Phone      string                       `db:"phone"`
	Dietary    string                       `db:"dietary"`
}

type slotCrewRow struct {
	FacilityID  int64     `db:"facility_id"`
	Date        date.Date `db:"slot_date"`
	StartsAt    string    `db:"starts_at"`
	EndsAt      string    `db:"ends_at"`
	GuideID     *int64    `db:"facility_guide_id"`
	GuideName   string    `db:"guide_name"`
	GuideActive bool      `db:"guide_active"`
	BoatID      *int64    `db:"facility_boat_id"`
	BoatName    string    `db:"boat_name"`
	BoatSeats   *int      `db:"boat_seats"`
	BoatActive  bool      `db:"boat_active"`
}

// BuildActivityRunSheet builds the Day view run sheet for one date in a constant number of queries.
func BuildActivityRunSheet(ctx context.Context, prop *models.Property, day date.Date) (ActivityRunSheetData, error) {
	return buildActivitySheet(ctx, prop, day, day, day)
}

// BuildActivityWeek builds the Monday to Sunday week that holds the date, with the same number of queries as one day.
func BuildActivityWeek(ctx context.Context, prop *models.Property, day date.Date) (ActivityRunSheetData, error) {
	monday := day.AddDays(-(int(day.Weekday()+6) % 7))
	return buildActivitySheet(ctx, prop, day, monday, monday.AddDays(6))
}

func buildActivitySheet(ctx context.Context, prop *models.Property, day, from, to date.Date) (ActivityRunSheetData, error) {
	activities, err := model.Query[models.Facility]().WhereEq("property_id", prop.ID).WhereEq("kind", models.FacilityKindActivity).OrderBy("position").OrderBy("id").Get(ctx)
	if err != nil {
		return ActivityRunSheetData{}, err
	}
	sessions, err := db.Select[models.FacilitySession](ctx, `
		select s.* from facility_sessions s join facilities f on f.id = s.facility_id
		where f.property_id = ? and f.kind = 'activity' and f.active order by s.starts_at, s.ends_at`, prop.ID)
	if err != nil {
		return ActivityRunSheetData{}, err
	}
	bookings, err := loadActivityBookings(ctx, prop.ID, from, to)
	if err != nil {
		return ActivityRunSheetData{}, err
	}
	crews, err := loadSlotCrews(ctx, prop.ID, from, to)
	if err != nil {
		return ActivityRunSheetData{}, err
	}
	guides, boats, err := loadActiveCrewOptions(ctx, prop.ID)
	if err != nil {
		return ActivityRunSheetData{}, err
	}
	return ActivityRunSheetData{
		Date:   day.String(),
		From:   from.String(),
		To:     to.String(),
		Slots:  assembleActivitySlots(prop.Code, from, to, activities, sessions, bookings, crews),
		Guides: guides,
		Boats:  boats,
	}, nil
}

func loadActivityBookings(ctx context.Context, propertyID int64, from, to date.Date) ([]activityBookingRow, error) {
	return db.Select[activityBookingRow](ctx, `
		select b.id, b.facility_id, b.booking_date, b.event_id, b.stay_id, b.starts_at, b.ends_at, b.quantity, b.children, b.private, b.status,
			coalesce(b.notes, '') as notes,
			coalesce(e.name, sg.name, '') as owner,
			coalesce(e.number, u.name, s.reference, '') as ref,
			coalesce(eg.phone, sg.phone, '') as phone,
			coalesce((select string_agg(sr.body, '; ' order by sr.id) from stay_remarks sr
				where sr.stay_id = b.stay_id and sr.kind = 'dietary'), '') as dietary
		from facility_bookings b
		join facilities f on f.id = b.facility_id and f.property_id = b.property_id
		left join events e on e.id = b.event_id and e.property_id = b.property_id
		left join guests eg on eg.id = e.payer_guest_id and eg.property_id = b.property_id
		left join stays s on s.id = b.stay_id and s.property_id = b.property_id
		left join guests sg on sg.id = s.guest_id and sg.property_id = b.property_id
		left join units u on u.id = s.unit_id and u.property_id = b.property_id
		where b.property_id = ? and f.kind = 'activity' and b.booking_date between ? and ? and b.status <> 'cancelled'
		order by b.starts_at, b.ends_at, b.id`, propertyID, from, to)
}

func loadSlotCrews(ctx context.Context, propertyID int64, from, to date.Date) ([]slotCrewRow, error) {
	return db.Select[slotCrewRow](ctx, `
		select sc.facility_id, sc.slot_date, sc.starts_at, sc.ends_at,
			sc.facility_guide_id, coalesce(fg.name, '') as guide_name, coalesce(fg.active and fg.deleted_at is null, false) as guide_active,
			sc.facility_boat_id, coalesce(fb.name, '') as boat_name, fb.seats as boat_seats, coalesce(fb.active and fb.deleted_at is null, false) as boat_active
		from facility_slot_crews sc
		left join facility_guides fg on fg.id = sc.facility_guide_id
		left join facility_boats fb on fb.id = sc.facility_boat_id
		where sc.property_id = ? and sc.slot_date between ? and ?`, propertyID, from, to)
}

func loadActiveCrewOptions(ctx context.Context, propertyID int64) ([]CrewOption, []CrewOption, error) {
	guides, err := db.Select[CrewOption](ctx, `select id, name from facility_guides where property_id = ? and active and deleted_at is null order by name`, propertyID)
	if err != nil {
		return nil, nil, err
	}
	boats, err := db.Select[CrewOption](ctx, `select id, name, seats from facility_boats where property_id = ? and active and deleted_at is null order by name`, propertyID)
	return guides, boats, err
}

type slotKey struct {
	day        date.Date
	facilityID int64
	startsAt   string
	endsAt     string
}

func assembleActivitySlots(
	propCode string,
	from, to date.Date,
	activities []models.Facility,
	sessions []models.FacilitySession,
	bookings []activityBookingRow,
	crews []slotCrewRow,
) []ActivitySlot {
	byAct := make(map[int64]models.Facility, len(activities))
	order := make(map[int64]int, len(activities))
	for i, a := range activities {
		byAct[a.ID], order[a.ID] = a, i
	}
	crewMap := map[slotKey]slotCrewRow{}
	for _, c := range crews {
		crewMap[slotKey{c.Date, c.FacilityID, c.StartsAt, c.EndsAt}] = c
	}
	slotMap := map[slotKey]*ActivitySlot{}
	ensure := func(k slotKey, isSession bool) *ActivitySlot {
		if s, ok := slotMap[k]; ok {
			return s
		}
		s := newActivitySlot(byAct[k.facilityID], k, isSession, crewMap[k])
		slotMap[k] = s
		return s
	}
	for _, s := range sessions {
		if _, ok := byAct[s.FacilityID]; ok {
			for day := from; !day.After(to); day = day.AddDays(1) {
				ensure(slotKey{day, s.FacilityID, s.StartsAt, s.EndsAt}, true)
			}
		}
	}
	for _, b := range bookings {
		if _, ok := byAct[b.FacilityID]; !ok {
			continue
		}
		s := ensure(slotKey{b.Date, b.FacilityID, b.StartsAt, b.EndsAt}, false)
		s.Booked += b.Quantity
		s.Bookings++
		s.Participants = append(s.Participants, makeParticipant(propCode, b))
	}
	return sortActivitySlots(slotMap, order)
}

func newActivitySlot(a models.Facility, k slotKey, isSession bool, c slotCrewRow) *ActivitySlot {
	return &ActivitySlot{
		FacilityID: a.ID, Facility: a.Name, Date: k.day.String(), StartsAt: k.startsAt, EndsAt: k.endsAt,
		Capacity: a.Capacity, Unit: a.BookedBy.Unit(2), IsSession: isSession,
		NeedsGuide: a.NeedsGuide, NeedsBoat: a.NeedsBoat,
		GuideID: c.GuideID, GuideName: c.GuideName, GuideActive: c.GuideActive,
		BoatID: c.BoatID, BoatName: c.BoatName, BoatSeats: c.BoatSeats, BoatActive: c.BoatActive,
		Participants: []ActivityParticipant{},
	}
}

func makeParticipant(propCode string, b activityBookingRow) ActivityParticipant {
	href := fmt.Sprintf("/p/%s/stays/%d/facilities", propCode, deref(b.StayID))
	if b.EventID != nil {
		href = fmt.Sprintf("/p/%s/events/%d", propCode, *b.EventID)
	}
	return ActivityParticipant{
		BookingID: b.ID, Owner: b.Owner, Ref: b.Ref, Href: href, IsEvent: b.EventID != nil,
		Quantity: b.Quantity, Adults: b.Quantity - b.Children, Children: b.Children,
		Private: b.Private, Phone: b.Phone, Dietary: b.Dietary, Notes: b.Notes, Status: b.Status.Badge(),
	}
}

func sortActivitySlots(slotMap map[slotKey]*ActivitySlot, order map[int64]int) []ActivitySlot {
	out := make([]ActivitySlot, 0, len(slotMap))
	for _, s := range slotMap {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date < out[j].Date
		}
		if order[out[i].FacilityID] != order[out[j].FacilityID] {
			return order[out[i].FacilityID] < order[out[j].FacilityID]
		}
		if out[i].StartsAt != out[j].StartsAt {
			return out[i].StartsAt < out[j].StartsAt
		}
		return out[i].EndsAt < out[j].EndsAt
	})
	return out
}

func deref(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}
