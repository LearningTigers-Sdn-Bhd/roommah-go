package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/mails"
	"app/models"
)

const agentDueTimeFormat = "2 Jan 2006, 15:04"

func SendAgentPaymentReminders(ctx context.Context) (int, error) {
	properties, err := model.Query[models.Property]().WhereEq("status", models.PropertyLive).OrderBy("id").Get(ctx)
	if err != nil {
		return 0, err
	}
	total := 0
	var errs []error
	for i := range properties {
		count, err := remindPropertyAgents(ctx, &properties[i])
		total += count
		if err != nil {
			errs = append(errs, fmt.Errorf("agent payment reminders for property %d: %w", properties[i].ID, err))
		}
	}
	return total, errors.Join(errs...)
}

func remindPropertyAgents(ctx context.Context, prop *models.Property) (int, error) {
	sent, after := 0, int64(0)
	var errs []error
	for {
		bookings, err := AgentPaymentBookings(ctx, prop.ID, after)
		if err != nil || len(bookings) == 0 {
			return sent, errors.Join(append(errs, err)...)
		}
		for _, booking := range bookings {
			count, err := remindAgent(ctx, prop, booking)
			sent += count
			if err != nil {
				errs = append(errs, fmt.Errorf("booking %d: %w", booking.GroupID, err))
			}
			after = booking.GroupID
		}
	}
}

func remindAgent(ctx context.Context, prop *models.Property, booking AgentPaymentBooking) (int, error) {
	if booking.ContactEmail == nil || strings.TrimSpace(*booking.ContactEmail) == "" {
		return 0, nil
	}
	group, err := FindStayGroup(ctx, prop.ID, booking.GroupID)
	if err != nil {
		return 0, err
	}
	schedule, err := ViewReservationPaymentSchedule(ctx, prop, group)
	if err != nil {
		return 0, err
	}
	stage, amount, due := schedule.NextDue()
	if !due {
		return 0, nil
	}

	message := agentReminderMessage(prop, booking, *schedule.Bill, schedule, stage, amount)
	message.BookingURL = fmt.Sprintf("%s/portal/%s/bookings/%d/payments", strings.TrimRight(config.From(ctx).App.URL, "/"), prop.Code, group.ID)
	reminder := models.AgentPaymentReminder{
		PropertyID: prop.ID, StayGroupID: group.ID, SentAt: date.Now(ctx),
		Stage: models.AgentReminderAll, Kind: models.AgentReminderSchedule,
	}
	sent, err := sendAgentReminder(ctx, reminder, *booking.ContactEmail, message)
	if err != nil {
		return sent, err
	}
	switch {
	case reminder.SentAt.After(stage.DueAt):
		reminder.Kind = models.AgentReminderOverdue
	case !reminder.SentAt.Before(stage.DueAt.Add(-24 * time.Hour)):
		reminder.Kind = models.AgentReminderUpcoming
	default:
		return sent, nil
	}
	reminder.Stage = models.AgentReminderStage(stage.Kind)
	followup, err := sendAgentReminder(ctx, reminder, *booking.ContactEmail, message)
	return sent + followup, err
}

// The queued scan sends each claimed message before committing, so a mail error leaves it eligible for retry.
func sendAgentReminder(ctx context.Context, reminder models.AgentPaymentReminder, email string, message mails.AgentPaymentReminder) (int, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int, error) {
		claim, err := db.Exec(ctx, `
			insert into agent_payment_reminders (property_id, stay_group_id, stage, kind, sent_at)
			values (?, ?, ?, ?, ?) on conflict (stay_group_id, stage, kind) do nothing
		`, reminder.PropertyID, reminder.StayGroupID, reminder.Stage, reminder.Kind, reminder.SentAt)
		if err != nil {
			return 0, err
		}
		count, err := claim.RowsAffected()
		if err != nil || count == 0 {
			return 0, err
		}
		message.Kind = reminder.Kind
		if err := mail.To(mail.Addr(strings.TrimSpace(email))).Send(ctx, message); err != nil {
			return 0, err
		}
		return 1, nil
	})
}

func agentReminderMessage(prop *models.Property, booking AgentPaymentBooking, bill AgentBill, schedule ReservationPaymentSchedule, stage PaymentStage, amount numeric.Decimal) mails.AgentPaymentReminder {
	message := mails.AgentPaymentReminder{
		PropertyName: prop.Name, Reference: booking.Reference, Currency: prop.Currency,
		Arrival: booking.Arrival.In(time.UTC).Format("2 Jan 2006"), AmountDue: amount.String(),
		Due: stage.DueAt.Format(agentDueTimeFormat), StageLabel: stage.Label,
		AgentLines: agentBillMailLines(bill.Agent, prop.Currency), GuestLines: agentBillMailLines(bill.Guest, prop.Currency),
	}
	for _, item := range schedule.Stages {
		message.Stages = append(message.Stages, mails.AgentPaymentMailStage{
			Label: item.Label, Amount: item.Amount.String(), Due: item.DueAt.Format(agentDueTimeFormat),
		})
	}
	return message
}

func agentBillMailLines(part AgentBillPart, currency string) []string {
	lines := make([]string, 0, len(part.Lines))
	for _, line := range part.Lines {
		label := line.Label
		if line.Quantity > 1 {
			label = fmt.Sprintf("%s ×%d", label, line.Quantity)
		}
		lines = append(lines, fmt.Sprintf("%s · %s %s", label, currency, line.Amount))
	}
	return lines
}
