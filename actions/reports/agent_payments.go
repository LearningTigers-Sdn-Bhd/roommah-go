package reports

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/models"
)

const (
	AgentPaymentsKey   = "agent-payments"
	AgentPaymentsTitle = "Agent payments due"
)

type AgentPaymentsRow struct {
	GroupID    int64           `json:"groupId"`
	Reference  string          `json:"reference"`
	Company    string          `json:"company"`
	Arrival    date.Date       `json:"arrival"`
	Stage      string          `json:"stage"`
	Amount     numeric.Decimal `json:"amount"`
	DueAt      time.Time       `json:"dueAt"`
	Due        string          `json:"due"`
	Status     models.Badge    `json:"status"`
	StayEnded  bool            `json:"stayEnded"`
	CanRelease bool            `json:"canRelease"`
}

func AgentPayments(ctx context.Context, prop *models.Property) ([]AgentPaymentsRow, error) {
	rows := []AgentPaymentsRow{}
	var after int64
	for {
		bookings, err := ledger.AgentPaymentBookings(ctx, prop.ID, after)
		if err != nil {
			return nil, err
		}
		if len(bookings) == 0 {
			break
		}
		for _, booking := range bookings {
			row, due, err := agentPaymentRow(ctx, prop, booking)
			if err != nil {
				return nil, err
			}
			if due {
				rows = append(rows, row)
			}
			after = booking.GroupID
		}
	}
	slices.SortStableFunc(rows, func(a, b AgentPaymentsRow) int {
		aOverdue := a.Status.Value == string(models.PaymentStageOverdue)
		bOverdue := b.Status.Value == string(models.PaymentStageOverdue)
		if aOverdue && !bOverdue {
			return -1
		}
		if bOverdue && !aOverdue {
			return 1
		}
		return a.DueAt.Compare(b.DueAt)
	})
	return rows, nil
}

func agentPaymentRow(ctx context.Context, prop *models.Property, booking ledger.AgentPaymentBooking) (AgentPaymentsRow, bool, error) {
	group, err := ledger.FindStayGroup(ctx, prop.ID, booking.GroupID)
	if err != nil {
		return AgentPaymentsRow{}, false, err
	}
	schedule, err := ledger.ViewReservationPaymentSchedule(ctx, prop, group)
	if err != nil {
		return AgentPaymentsRow{}, false, err
	}
	stage, amount, due := schedule.NextDue()
	if !due {
		return AgentPaymentsRow{}, false, nil
	}
	overdue := stage.Status == models.PaymentStageOverdue
	status := models.Badge{Value: string(stage.Status), Label: "Due", Tone: models.ToneWarning}
	if overdue {
		status.Label, status.Tone = "Overdue", models.ToneDanger
	}
	return AgentPaymentsRow{
		GroupID: group.ID, Reference: booking.Reference, Company: booking.CompanyName, Arrival: booking.Arrival,
		Stage: stage.Label, Amount: amount, DueAt: stage.DueAt, Due: stage.DueAt.Format("2 Jan 2006, 15:04"),
		Status: status, StayEnded: booking.StayEnded, CanRelease: overdue && booking.HasConfirmed,
	}, true, nil
}

func AgentPaymentTotals(rows []AgentPaymentsRow) numeric.Decimal {
	var total numeric.Decimal
	for _, row := range rows {
		total = total.Add(row.Amount)
	}
	return total.Round(2)
}

func AgentPaymentsSection(prop *models.Property, rows []AgentPaymentsRow) Section {
	columns := labels("Booking reference|Agent|Arrival|Stage|$Amount due|Due by|Status")
	columns[4].Label += " (" + prop.Currency + ")"
	values := make([][]string, 0, len(rows))
	for _, row := range rows {
		values = append(values, []string{row.Reference, row.Company, row.Arrival.String(), row.Stage, row.Amount.String(), row.Due, row.Status.Label})
	}
	return Section{Columns: columns, Rows: values, Totals: sumColumns(columns, values)}
}

func agentPaymentsReport(ctx context.Context, prop *models.Property, _ Filters) ([]Section, error) {
	rows, err := AgentPayments(ctx, prop)
	if err != nil {
		return nil, err
	}
	section := AgentPaymentsSection(prop, rows)
	// Build adds the currency to report headers.
	section.Columns[4].Label = "Amount due"
	return []Section{section}, nil
}
