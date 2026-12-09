package transportmanifests

import (
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/actions/reports"
	"app/actions/transport"
	"app/guards"
	"app/handlers/reports/reportdownloads"
	"app/models"
)

var boatHeaders = []string{"Departure", "Room", "Lead guest", "Booking source", "Phone", "Adults", "Children", "Total", "Boat", "Crew", "Tick", "Reservation", "Note"}

func boatSections(r *web.Request, form manifestForm) ([]reports.Section, error) {
	board, err := transport.BoatBoardFor(r, guards.CurrentProperty(r), form.Date)
	if err != nil {
		return nil, err
	}
	if !guards.HasPermission(r, models.PermGuestsView) {
		board.HideGuests()
	}
	byRun := map[string][]transport.LegRow{}
	for _, leg := range board.Legs {
		if form.includes(leg.ID, leg.Direction) {
			byRun[leg.RunKey] = append(byRun[leg.RunKey], leg)
		}
	}
	sections := []reports.Section{}
	adults, children := 0, 0
	for _, sailing := range board.Sailings {
		if sailing.Cancelled || (form.Direction.Valid() && sailing.Direction != form.Direction) {
			continue
		}
		rows := byRun[sailing.Key]
		if len(form.LegIDs) > 0 && len(rows) == 0 {
			continue
		}
		section, a, c := sailingSection(sailing, rows)
		sections = append(sections, section)
		adults, children = adults+a, children+c
	}
	for _, group := range []struct{ key, title string }{{"private", "Charter"}, {"own", "Own boat"}} {
		var rows [][]string
		for _, leg := range byRun[group.key] {
			rows = append(rows, boatRow(leg, leg.ChargeLabel+" "+str(leg.Time), leg.ChargeLabel, ""))
			adults, children = adults+leg.Adults, children+leg.Children
		}
		if len(rows) > 0 {
			sections = append(sections, titled(group.title, boatHeaders, rows))
		}
	}
	if !form.Direction.Valid() && len(form.LegIDs) == 0 {
		sections = append(sections, boatJobsSection(board.Jobs)...)
	}
	notSet, a, c := missingBoatRows(board.NotSet, form)
	if len(notSet) > 0 {
		sections = append(sections, titled("Boat not set", boatHeaders, notSet))
	}
	sections = append(sections, titled("Totals", []string{"Adults", "Children", "Total"}, [][]string{pax(adults+a, children+c)}))
	return sections, nil
}

func sailingSection(s transport.Sailing, legs []transport.LegRow) (reports.Section, int, int) {
	stop := s.LeavesAt + " " + s.Place + " → " + s.ArrivesAt
	if s.Changed {
		stop += " (changed)"
	}
	boat, crew := str(s.VehicleName), crewNames(s.Crew)
	title := s.Direction.Label(models.TransportBoat) + " · " + stop
	for _, value := range []string{boat, crew} {
		if value != "" {
			title += " · " + value
		}
	}
	var rows [][]string
	adults, children := 0, 0
	for _, leg := range legs {
		rows = append(rows, boatRow(leg, stop, boat, crew))
		adults, children = adults+leg.Adults, children+leg.Children
	}
	section := titled(title, boatHeaders, rows)
	seats := fmt.Sprintf("%d seats", adults+children)
	if s.Limit != nil {
		seats = fmt.Sprintf("%d / %d seats", adults+children, *s.Limit)
	}
	section.Totals = []string{seats}
	return section, adults, children
}

func boatRow(leg transport.LegRow, departure, boat, crew string) []string {
	row := []string{departure, leg.Room, leg.Guest, leg.Source, str(leg.Phone)}
	row = append(row, pax(leg.Adults, leg.Children)...)
	return append(row, boat, crew, yes(leg.Ticked), leg.Reference, str(leg.Note))
}

func missingBoatRows(legs []transport.NotSetRow, form manifestForm) ([][]string, int, int) {
	var rows [][]string
	adults, children := 0, 0
	for _, leg := range legs {
		if !form.includes(0, leg.Direction) || len(form.LegIDs) > 0 {
			continue
		}
		row := []string{leg.Direction.Label(models.TransportBoat), leg.Room, leg.Guest, leg.Source, str(leg.Phone)}
		row = append(row, pax(leg.Adults, leg.Children)...)
		rows = append(rows, append(row, "", "", "", leg.Reference, ""))
		adults, children = adults+leg.Adults, children+leg.Children
	}
	return rows, adults, children
}

func boatJobsSection(jobs []transport.JobRow) []reports.Section {
	var rows [][]string
	for _, job := range jobs {
		rows = append(rows, []string{str(job.LeavesAt), job.JobType.Label(), str(job.VehicleName), crewNames(job.Crew), str(job.Note), yes(job.DoneAt != nil)})
	}
	if len(rows) == 0 {
		return nil
	}
	return []reports.Section{titled("Boat jobs", []string{"Time", "Job", "Boat", "Crew", "Note", "Done"}, rows)}
}

func crewNames(crew []transport.CrewOnRun) string {
	names := make([]string, 0, len(crew))
	for _, member := range crew {
		name := member.Name
		if member.InCharge {
			name += " (in charge)"
		}
		names = append(names, name)
	}
	return strings.Join(names, ", ")
}

func titled(title string, headers []string, rows [][]string) reports.Section {
	section := reportdownloads.Section(headers, rows)
	section.Title = title
	return section
}

func pax(adults, children int) []string {
	return []string{strconv.Itoa(adults), strconv.Itoa(children), strconv.Itoa(adults + children)}
}

func yes(value bool) string {
	if value {
		return "Yes"
	}
	return ""
}

func str(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
