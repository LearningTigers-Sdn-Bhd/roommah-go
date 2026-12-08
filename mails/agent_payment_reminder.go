package mails

import (
	"fmt"
	"strings"

	"go.laravel.com/mail"

	"app/models"
)

type AgentPaymentReminder struct {
	Kind         models.AgentReminderKind
	PropertyName string
	BookingURL   string
	Reference    string
	Currency     string
	Arrival      string
	AmountDue    string
	Due          string
	StageLabel   string
	Stages       []AgentPaymentMailStage
	AgentLines   []string
	GuestLines   []string
}

type AgentPaymentMailStage struct {
	Label  string
	Amount string
	Due    string
}

func (m AgentPaymentReminder) Build() mail.Message {
	subject := "Payment schedule"
	switch m.Kind {
	case models.AgentReminderUpcoming:
		subject = m.StageLabel + " due soon"
	case models.AgentReminderOverdue:
		subject = m.StageLabel + " overdue"
	}
	var body strings.Builder
	fmt.Fprintf(&body, "%s\nBooking %s · Arrival %s\n\n", m.PropertyName, m.Reference, m.Arrival)
	if m.Kind == models.AgentReminderOverdue {
		fmt.Fprintf(&body, "%s of %s %s was due on %s. Please contact the property to arrange payment.\n", m.StageLabel, m.Currency, m.AmountDue, m.Due)
	} else {
		fmt.Fprintf(&body, "Please pay %s %s by %s.\n", m.Currency, m.AmountDue, m.Due)
	}
	body.WriteString("\nPayment schedule\n")
	for _, stage := range m.Stages {
		fmt.Fprintf(&body, "%s · %s %s · %s\n", stage.Label, m.Currency, stage.Amount, stage.Due)
	}
	writeAgentBillLines(&body, "You pay", m.AgentLines)
	writeAgentBillLines(&body, "Guest pays at the property", m.GuestLines)
	if m.BookingURL != "" {
		fmt.Fprintf(&body, "\nView your booking and upload payment proof: %s\n", m.BookingURL)
	}
	return mail.Message{Subject: subject + " · " + m.Reference, Text: body.String()}
}

func writeAgentBillLines(body *strings.Builder, heading string, lines []string) {
	fmt.Fprintf(body, "\n%s\n", heading)
	if len(lines) == 0 {
		body.WriteString("No charges\n")
	}
	for _, line := range lines {
		fmt.Fprintln(body, line)
	}
}
