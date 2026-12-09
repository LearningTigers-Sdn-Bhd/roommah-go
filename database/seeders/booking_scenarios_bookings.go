package seeders

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/models"
)

var nonAlpha = regexp.MustCompile(`[^a-z]+`)

var scenarioGuests = [][2]string{
	{"Ahmad Faizal bin Hassan", "MY"}, {"Tan Mei Ling", "MY"}, {"Rajesh Kumar", "MY"}, {"Nur Izzati binti Azman", "MY"},
	{"Chong Wei Jie", "MY"}, {"Siti Hajar binti Ali", "MY"}, {"Vincent Majalap", "MY"}, {"Lim Jia Hui", "MY"},
	{"Mohd Aiman bin Rosli", "MY"}, {"Kavitha Subramaniam", "MY"}, {"Ong Kok Leong", "MY"}, {"Azlina binti Jaafar", "MY"},
	{"Rosmah Gimbang", "MY"}, {"Daniel Liew", "MY"}, {"Hidayah binti Salleh", "MY"}, {"Benedict Sipaun", "MY"},
	{"Goh Siew Lan", "MY"}, {"Arif Danial bin Zainal", "MY"}, {"Melissa Yap", "MY"}, {"Suresh Pillai", "MY"},
	{"Kenneth Teo", "SG"}, {"Grace Tan", "SG"}, {"Hafiz Rahmat", "SG"}, {"Joanne Koh", "SG"},
	{"Wang Lei", "CN"}, {"Liu Yang", "CN"}, {"Zhao Min", "CN"}, {"Huang Jing", "CN"},
	{"Suzuki Ren", "JP"}, {"Ito Yui", "JP"}, {"Nakamura Sho", "JP"}, {"Kobayashi Mio", "JP"},
	{"Choi Yuna", "KR"}, {"Jung Hoseok", "KR"}, {"Kang Dahye", "KR"}, {"Yoon Jisung", "KR"},
	{"Thomas Wright", "GB"}, {"Sophie Hughes", "GB"}, {"Harry Evans", "GB"}, {"Chloe Turner", "GB"},
	{"Lukas Becker", "DE"}, {"Hannah Wagner", "DE"}, {"Felix Schulz", "DE"}, {"Lea Hoffmann", "DE"},
	{"Liam O'Connor", "AU"}, {"Mia Robinson", "AU"}, {"Noah Clarke", "AU"}, {"Ava Thompson", "AU"},
	{"Lucas Martin", "FR"}, {"Camille Dubois", "FR"}, {"Hugo Bernard", "FR"}, {"Manon Petit", "FR"},
	{"Budi Santoso", "ID"}, {"Dewi Lestari", "ID"}, {"Agus Wijaya", "ID"}, {"Putri Maharani", "ID"},
	{"Nguyen Van Minh", "VN"}, {"Tran Thi Lan", "VN"}, {"Somchai Prasert", "TH"}, {"Nattaya Srisuk", "TH"},
	{"Juan dela Cruz", "PH"}, {"Maria Santos", "PH"}, {"Emily Johnson", "US"}, {"Michael Brown", "US"},
}

func (b *scenarioBench) setupGuests(ctx context.Context) error {
	for i, g := range scenarioGuests {
		slug := strings.Trim(nonAlpha.ReplaceAllString(strings.ToLower(g[0]), "."), ".")
		email := slug + "@guests.test"
		phone := fmt.Sprintf("+6013%07d", 5200000+i*151)
		nat := g[1]
		guest, err := ledger.CreateGuest(ctx, &b.property, &b.owner, ledger.GuestInput{
			Name: g[0], Email: &email, Phone: &phone, NationalityCode: &nat, CountryCode: &nat,
		})
		if err != nil {
			return err
		}
		b.guests = append(b.guests, guest)
	}
	return nil
}

func (b *scenarioBench) nextGuest() (models.Guest, error) {
	if b.guestCursor >= len(b.guests) {
		return models.Guest{}, errors.New("booking scenarios seeder ran out of guests")
	}
	g := b.guests[b.guestCursor]
	b.guestCursor++
	return g, nil
}

func (b *scenarioBench) bookingSource(ctx context.Context, name string) (int64, error) {
	if name == "" {
		defaults := []string{"Phone", "WhatsApp", "Email"}
		name = defaults[b.srcCursor%len(defaults)]
		b.srcCursor++
	}
	src, err := model.Query[models.BookingSource]().WhereEq("property_id", b.property.ID).WhereEq("name", name).WhereNull("deleted_at").First(ctx)
	if err == nil {
		return src.ID, nil
	}
	if !db.IsNotFound(err) {
		return 0, err
	}
	created, err := ledger.CreateBookingSource(ctx, &b.property, &b.owner, ledger.BookingSourceInput{
		Name: name, Type: models.SourceOTA, IsActive: true, BadgeLetters: new("BC"), BadgeColor: "blue",
	})
	return created.ID, err
}

func (b *scenarioBench) line(unitType, plan string, from, to, adults int) ledger.CreateStayInput {
	return ledger.CreateStayInput{
		UnitTypeID: b.unitTypes[unitType].ID, RatePlanID: b.plans[plan].ID,
		ArrivalDate: b.day(from), DepartureDate: b.day(to), Adults: adults,
	}
}

func (b *scenarioBench) lines(count int, unitType, plan string, from, to, adults int) []ledger.CreateStayInput {
	out := make([]ledger.CreateStayInput, count)
	for i := range count {
		out[i] = b.line(unitType, plan, from, to, adults)
	}
	return out
}

func (b *scenarioBench) bookSingle(ctx context.Context, code, note string, in ledger.CreateStayInput, source string) error {
	g, err := b.nextGuest()
	if err != nil {
		return err
	}
	srcID, err := b.bookingSource(ctx, source)
	if err != nil {
		return err
	}
	in.GuestID = new(g.ID)
	in.GuestName = g.Name
	in.BookingSourceID = new(srcID)
	in.Notes = new(fmt.Sprintf("[%s] %s", code, note))
	stay, err := ledger.CreateStay(ctx, &b.property, &b.owner, in)
	if err != nil {
		return fmt.Errorf("scenario %s: %w", code, err)
	}
	b.singles[code] = stay
	return nil
}

func (b *scenarioBench) bookGroup(ctx context.Context, code, note string, units []ledger.CreateStayInput, mode models.BillingMode, name *string, companyID *int64) error {
	booker, err := b.nextGuest()
	if err != nil {
		return err
	}
	srcID, err := b.bookingSource(ctx, "")
	if err != nil {
		return err
	}
	fullNote := fmt.Sprintf("[%s] %s", code, note)
	for i := range units {
		units[i].Notes = new(fullNote)
	}
	group, err := ledger.CreateStayGroup(ctx, &b.property, &b.owner, ledger.CreateStayGroupInput{
		BookerID: booker.ID, Name: name, BillingMode: mode, CompanyID: companyID,
		BookingSourceID: new(srcID), Units: units,
	})
	if err != nil {
		return fmt.Errorf("scenario %s: %w", code, err)
	}
	b.groups[code] = group
	return b.assignDistinctGroupGuests(ctx, group.ID)
}

func (b *scenarioBench) assignDistinctGroupGuests(ctx context.Context, groupID int64) error {
	stays, err := model.Query[models.Stay]().WhereEq("property_id", b.property.ID).WhereEq("stay_group_id", groupID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	for i := 1; i < len(stays); i++ {
		g, err := b.nextGuest()
		if err != nil {
			return err
		}
		if _, err := ledger.ChangeStayGuests(ctx, &b.property, &b.owner, stays[i].ID, g.ID, []int64{g.ID}); err != nil {
			return err
		}
	}
	return nil
}

func (b *scenarioBench) seedSingles(ctx context.Context) error {
	s2 := b.line("Family Suite", "Bed & Breakfast", 9, 12, 2)
	s2.Children, s2.ChildAges = 3, []int{4, 9, 17}
	s3 := b.line("Standard Double", "Room Only", 8, 9, 2)
	s3.OverrideTotal, s3.OverrideReason = new(numeric.MustParse("0.00")), new("Complimentary night for a travel blogger.")
	s4 := b.line("Standard Double", "Room Only", 9, 12, 2)
	s4.OverrideTotal, s4.OverrideReason = new(numeric.MustParse("100.00")), new("Long-stay regular, agreed price.")
	s5 := b.line("Standard Double", "Room Only", 15, 16, 2)
	s5.AllowRestrictionOverride, s5.RestrictionOverrideReason = true, new("Owner approved one night for a returning guest.")
	s6 := b.line("Family Suite", "Room Only", 9, 12, 4)
	s6.ExternalReference = new("BDC-4417829356")
	s7 := b.line("Deluxe Twin", "Corporate", 7, 9, 1)
	s7.CompanyID = new(b.company.ID)
	s14 := b.line("Standard Double", "Room Only", 6, 8, 2)
	s14.LateArrivalExpected = true

	cases := []struct {
		code, note, src string
		in              ledger.CreateStayInput
	}{
		{"S1", "Plain stay, finished.", "", b.line("Standard Double", "Room Only", 0, 2, 2)},
		{"S2", "Family with children aged 4, 9 and 17.", "", s2},
		{"S3", "Complimentary stay.", "", s3},
		{"S4", "Price override with a remainder.", "", s4},
		{"S5", "One night against a three-night minimum stay.", "", s5},
		{"S6", "OTA booking. With S2, the Family Suites are sold out.", "Booking.com", s6},
		{"S7", "Company single on the Corporate plan. Arrives today.", "", s7},
		{"S8", "Moves room from night D6.", "", b.line("Standard Double", "Bed & Breakfast", 4, 9, 2)},
		{"S9", "Stay extended by two nights.", "", b.line("Deluxe Twin", "Room Only", 3, 6, 2)},
		{"S10", "Leaves three nights early.", "", b.line("Standard Double", "Room Only", 2, 7, 1)},
		{"S11", "Departs today with a balance due.", "", b.line("Standard Double", "Bed & Breakfast", 5, 7, 2)},
		{"S12", "Cancelled, then reinstated.", "", b.line("Standard Double", "Room Only", 20, 22, 2)},
		{"S13", "No room assigned. Arrives today.", "", b.line("Standard Double", "Room Only", 7, 9, 2)},
		{"S14", "Late arrival expected. Kept by the audit.", "Phone", s14},
	}
	for _, c := range cases {
		if err := b.bookSingle(ctx, c.code, c.note, c.in, c.src); err != nil {
			return err
		}
	}
	return nil
}

func (b *scenarioBench) seedGroups(ctx context.Context) error {
	g1 := append(b.lines(2, "Standard Double", "Bed & Breakfast", 6, 9, 2), b.lines(3, "Deluxe Twin", "Bed & Breakfast", 8, 10, 2)...)
	g7 := append([]ledger.CreateStayInput{b.line("Deluxe Twin", "Room Only", 1, 3, 2)}, b.lines(2, "Deluxe Twin", "Room Only", 9, 11, 2)...)
	cases := []struct {
		code, note string
		units      []ledger.CreateStayInput
		mode       models.BillingMode
		name       *string
		companyID  *int64
	}{
		{"G1", "Wedding party with staggered arrivals.", g1, models.BillingMasterPays, new("Lee and Aisyah Wedding"), nil},
		{"G2", "Corporate team, the company pays everything.", b.lines(4, "Deluxe Twin", "Corporate", 5, 9, 1), models.BillingMasterPaysAll, new("Borneo Ventures Sales Retreat"), new(b.company.ID)},
		{"G3", "Friends trip, each room pays its own bill.", b.lines(3, "Standard Double", "Room Only", 6, 8, 2), models.BillingEachPays, new("KK Hiking Club"), nil},
		{"G4", "Partly cancelled group.", b.lines(4, "Standard Double", "Room Only", 12, 14, 2), models.BillingMasterPays, new("Sabah Teachers Union"), nil},
		{"G5", "Fully cancelled group.", b.lines(2, "Standard Double", "Room Only", 18, 20, 2), models.BillingEachPays, new("Tawau Badminton Team"), nil},
		{"G6", "One room cancelled, the other a no-show.", b.lines(2, "Standard Double", "Room Only", 4, 6, 2), models.BillingEachPays, new("Penang Cousins"), nil},
		{"G7", "One room came and left, two still to arrive.", g7, models.BillingMasterPays, new("Mount Kinabalu Climbers"), nil},
		{"G8", "The Master folio holds an advance, so the billing mode is locked.", b.lines(2, "Deluxe Twin", "Room Only", 10, 12, 2), models.BillingMasterPays, new("Sandakan Photo Society"), nil},
		{"G9", "A third room is added later.", b.lines(2, "Standard Double", "Room Only", 10, 13, 2), models.BillingMasterPays, new("Labuan Ferry Crew"), nil},
		{"G10", "No group name, so the booker names it.", b.lines(2, "Deluxe Twin", "Bed & Breakfast", 14, 16, 2), models.BillingEachPays, nil, nil},
	}
	for _, c := range cases {
		if err := b.bookGroup(ctx, c.code, c.note, c.units, c.mode, c.name, c.companyID); err != nil {
			return err
		}
	}
	return nil
}

func (b *scenarioBench) seedDormBeds(ctx context.Context) error {
	b1 := b.line("6-Bed Dorm", "Dorm Bed", 5, 9, 1)
	b1.Beds = 1
	if err := b.bookSingle(ctx, "B1", "Solo backpacker.", b1, ""); err != nil {
		return err
	}
	b2 := b.line("6-Bed Dorm", "Dorm Bed", 3, 9, 1)
	b2.Beds = 4
	if err := b.bookGroup(ctx, "B2", "Four backpackers, each bed on its own bill.", []ledger.CreateStayInput{b2}, models.BillingEachPays, new("Euro Backpackers"), nil); err != nil {
		return err
	}
	b3Beds := b.line("6-Bed Dorm", "Dorm Bed", 10, 12, 1)
	b3Beds.Beds = 3
	b3Units := append(b.lines(2, "Standard Double", "Room Only", 10, 12, 2), b3Beds)
	if err := b.bookGroup(ctx, "B3", "Two rooms and three dorm beds in one booking.", b3Units, models.BillingEachPays, new("University Field Trip"), nil); err != nil {
		return err
	}
	b4 := b.line("6-Bed Dorm", "Dorm Bed", 16, 17, 1)
	b4.Beds = 6
	return b.bookGroup(ctx, "B4", "The whole dorm for one night.", []ledger.CreateStayInput{b4}, models.BillingMasterPays, new("Scout Troop 12"), nil)
}
