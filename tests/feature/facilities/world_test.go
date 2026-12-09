package facilities_test

import (
	"strconv"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

// world is a property on business date 14 Oct 2026 with the Facilities feature on and its owner.
type world struct {
	t      *testing.T
	client *laraveltest.Client
	fx     fixtures.StayFixture
	prop   *models.Property
	owner  *models.User
}

func newWorld(t *testing.T) world {
	t.Helper()
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	fx.Prop.BusinessDate = day("2026-10-14")
	if _, err := db.Exec(client.Context(), "update properties set business_date = ? where id = ?", fx.Prop.BusinessDate, fx.Prop.ID); err != nil {
		t.Fatal(err)
	}
	if err := feature.For(&fx.Prop).Activate(client.Context(), features.Facilities); err != nil {
		t.Fatal(err)
	}
	return world{t: t, client: client, fx: fx, prop: &fx.Prop, owner: &fx.User}
}

func day(s string) date.Date {
	d, err := date.Parse(s)
	if err != nil {
		panic(err)
	}
	return d
}

func money(s string) *numeric.Decimal { return new(numeric.MustParse(s)) }

func (w world) facility(name string, bookedBy models.FacilityBookedBy, capacity int, basis models.FacilityRateBasis, price string, mutate ...func(*ledger.FacilityInput)) models.Facility {
	w.t.Helper()
	input := ledger.FacilityInput{Name: name, BookedBy: bookedBy, Capacity: capacity, RateBasis: basis, Active: true}
	if price != "" {
		input.DefaultAmount = money(price)
	}
	for _, m := range mutate {
		m(&input)
	}
	f, err := ledger.CreateFacility(w.client.Context(), w.prop, w.owner, input)
	if err != nil {
		w.t.Fatalf("create facility %s: %v", name, err)
	}
	return f
}

func (w world) hall() models.Facility {
	return w.facility("Riverside Hall", models.FacilityByItem, 1, models.RateBasisDay, "1500.00")
}

func (w world) event(name string, status models.EventStatus, starts, ends string) models.Event {
	w.t.Helper()
	e, err := ledger.CreateEvent(w.client.Context(), w.prop, w.owner, ledger.EventInput{
		Name: name, Status: status, StartsOn: day(starts), EndsOn: day(ends), NewGuestName: "Lim Wei Jie",
	})
	if err != nil {
		w.t.Fatalf("create event: %v", err)
	}
	return e
}

func (w world) weddingOn20Oct() models.Event {
	return w.event("Lim & Tan wedding dinner", models.EventConfirmed, "2026-10-20", "2026-10-20")
}

// input is a booking on 20 Oct 2026, 18:00–23:00 for one, at the list price.
func input(f models.Facility, mutate ...func(*ledger.FacilityBookingInput)) ledger.FacilityBookingInput {
	in := ledger.FacilityBookingInput{FacilityID: f.ID, BookingDate: day("2026-10-20"), StartsAt: "18:00", EndsAt: "23:00", Quantity: 1}
	for _, m := range mutate {
		m(&in)
	}
	return in
}

func at(from, to string, qty int) func(*ledger.FacilityBookingInput) {
	return func(in *ledger.FacilityBookingInput) { in.StartsAt, in.EndsAt, in.Quantity = from, to, qty }
}

func (w world) bookEvent(e models.Event, in ledger.FacilityBookingInput) (models.FacilityBooking, error) {
	return ledger.BookFacilityForEvent(w.client.Context(), w.prop, w.owner, e.ID, in)
}

func (w world) mustBookEvent(e models.Event, in ledger.FacilityBookingInput) models.FacilityBooking {
	w.t.Helper()
	b, err := w.bookEvent(e, in)
	if err != nil {
		w.t.Fatalf("book: %v", err)
	}
	return b
}

func (w world) refusal(err error, want string) {
	w.t.Helper()
	if got := ledger.FacilityRefusalCode(err); got != want {
		w.t.Fatalf("refusal = %q (%v), want %q", got, err, want)
	}
}

func (w world) count(query string, args ...any) int {
	w.t.Helper()
	n, err := db.SelectOne[int](w.client.Context(), query, args...)
	if err != nil {
		w.t.Fatal(err)
	}
	return n
}

func (w world) booking(id int64) models.FacilityBooking {
	w.t.Helper()
	b, err := model.Query[models.FacilityBooking]().WhereEq("id", id).First(w.client.Context())
	if err != nil {
		w.t.Fatal(err)
	}
	return b
}

// taxedHall is the Riverside Hall at 500.00 a day with an 8% exclusive tax on its charge code.
func (w world) taxedHall() models.Facility {
	w.t.Helper()
	hall := w.facility("Riverside Hall", models.FacilityByItem, 1, models.RateBasisDay, "500.00")
	tax := w.client.Create(factories.Tax.For("property", *w.prop))
	codeID, err := db.SelectOne[int64](w.client.Context(), "select transaction_code_id from charge_items where id = ?", hall.ChargeItemID)
	if err != nil {
		w.t.Fatal(err)
	}
	fixtures.LinkTaxToCode(w.t, w.client, tax.ID, codeID)
	return hall
}

func (w world) staff(def models.DefaultRole) models.User {
	w.t.Helper()
	ctx := w.client.Context()
	u := w.client.Create(factories.User.State(factories.ForProperty(*w.prop)))
	role, err := model.Query[models.Role]().WhereEq("property_id", w.prop.ID).WhereEq("default_role", def).First(ctx)
	if err != nil {
		w.t.Fatal(err)
	}
	if err := model.Create(ctx, &models.PropertyMembership{PropertyID: w.prop.ID, UserID: u.ID, RoleID: role.ID}); err != nil {
		w.t.Fatal(err)
	}
	return u
}

func itoa(id int64) string { return strconv.FormatInt(id, 10) }
