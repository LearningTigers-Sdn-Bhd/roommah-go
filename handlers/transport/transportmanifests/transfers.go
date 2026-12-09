package transportmanifests

import (
	"fmt"
	"strconv"

	"go.laravel.com/web"

	"app/actions/reports"
	"app/actions/transport"
	"app/guards"
	"app/models"
)

var transferHeaders = []string{"Pick-up", "Direction", "Route", "Place", "Room", "Lead guest", "Phone", "Pax", "Bags", "Flight", "Type", "Vehicle", "Driver", "Reservation no.", "Note"}

type transferGroup struct {
	title string
	rows  [][]string
	pax   int
}

func transferSections(r *web.Request, form manifestForm) ([]reports.Section, error) {
	board, err := transport.TransfersFor(r, guards.CurrentProperty(r), form.Date)
	if err != nil {
		return nil, err
	}
	canSeeGuest := guards.HasPermission(r, models.PermGuestsView)
	type pair struct{ vehicle, driver int64 }
	groups := map[pair]*transferGroup{}
	var order []pair
	adults, children, bags := 0, 0, 0
	for _, leg := range board.Legs {
		if !form.includes(leg.ID, leg.Direction) {
			continue
		}
		key := pair{number(leg.VehicleID), number(leg.DriverID)}
		group := groups[key]
		if group == nil {
			group = &transferGroup{title: transferTitle(leg)}
			groups[key] = group
			if key != (pair{}) {
				order = append(order, key)
			}
		}
		group.rows = append(group.rows, transferRow(leg, canSeeGuest))
		group.pax += leg.Adults + leg.Children
		adults, children = adults+leg.Adults, children+leg.Children
		if leg.Bags != nil {
			bags += *leg.Bags
		}
	}
	if groups[pair{}] != nil {
		order = append(order, pair{})
	}
	sections := make([]reports.Section, 0, len(order)+1)
	for _, key := range order {
		group := groups[key]
		section := titled(group.title, transferHeaders, group.rows)
		section.Totals = []string{fmt.Sprintf("%d transfers · %d pax", len(group.rows), group.pax)}
		sections = append(sections, section)
	}
	return append(sections, titled("Totals", []string{"Adults", "Children", "Pax", "Bags"},
		[][]string{append(pax(adults, children), strconv.Itoa(bags))})), nil
}

func transferTitle(leg transport.LegRow) string {
	vehicle, driver := van(leg), driver(leg)
	if vehicle == "" && driver == "" {
		return "Vehicle and driver not set"
	}
	if vehicle == "" {
		vehicle = "Vehicle not set"
	}
	if driver == "" {
		driver = "Driver not set"
	}
	return vehicle + " · " + driver
}

func transferRow(leg transport.LegRow, canSeeGuest bool) []string {
	guest, phone, bags := "", "", ""
	if canSeeGuest {
		guest, phone = leg.Guest, str(leg.Phone)
	}
	if leg.Bags != nil {
		bags = strconv.Itoa(*leg.Bags)
	}
	return []string{str(leg.Time), leg.Direction.Label(models.TransportRoad), str(leg.RouteName), str(leg.Place),
		leg.Room, guest, phone, strconv.Itoa(leg.Adults + leg.Children), bags, str(leg.FlightNumber),
		leg.ChargeLabel, van(leg), driver(leg), leg.Reference, str(leg.Note)}
}

func van(leg transport.LegRow) string {
	if leg.VehicleRegistration != nil {
		return str(leg.VehicleName) + " · " + *leg.VehicleRegistration
	}
	return str(leg.VehicleName)
}

func driver(leg transport.LegRow) string {
	if leg.DriverWorksFor != nil {
		return str(leg.DriverName) + " (" + *leg.DriverWorksFor + ")"
	}
	return str(leg.DriverName)
}

func number(id *int64) int64 {
	if id == nil {
		return 0
	}
	return *id
}
