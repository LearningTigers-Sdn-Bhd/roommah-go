package ledger

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type AgentBillLine struct {
	Label    string          `json:"label"`
	Quantity int             `json:"quantity"`
	Amount   numeric.Decimal `json:"amount"`
}

type AgentBillPart struct {
	Lines []AgentBillLine `json:"lines"`
	Total numeric.Decimal `json:"total"`
}

type AgentBill struct {
	Agent AgentBillPart   `json:"agent"`
	Guest AgentBillPart   `json:"guest"`
	Paid  numeric.Decimal `json:"-"`
}

type agentBillEntry struct {
	Label    string
	Quantity int
	Amount   numeric.Decimal
	Kind     models.TransactionKind
	Company  bool
}

func BuildAgentBill(ctx context.Context, prop *models.Property, group models.StayGroup) (AgentBill, error) {
	posted, err := postedAgentBill(ctx, prop.ID, group.ID)
	if err != nil {
		return AgentBill{}, err
	}
	scheduled, err := scheduledAgentBill(ctx, prop, group)
	if err != nil {
		return AgentBill{}, err
	}
	return summarizeAgentBill(append(posted, scheduled...)), nil
}

func postedAgentBill(ctx context.Context, propertyID, groupID int64) ([]agentBillEntry, error) {
	return db.Select[agentBillEntry](ctx, `
		select case when l.kind = 'charge' and l.source_type = 'stay_night' then 'Unit nights'
			else l.description end as label,
			l.quantity, l.amount, l.kind, f.payer_company_id is not null as company
		from folios f join folio_lines l on l.folio_id = f.id
		left join stays s on s.property_id = f.property_id and s.id = f.stay_id
		where f.property_id = ? and (f.master_stay_group_id = ? or f.third_party_stay_group_id = ? or s.stay_group_id = ?)
		and f.status <> 'voided' and l.reversal_of_id is null
		and not exists (select 1 from folio_lines r where r.folio_id = f.id and r.reversal_of_id = l.id)
		order by l.id
	`, propertyID, groupID, groupID, groupID)
}

func summarizeAgentBill(entries []agentBillEntry) AgentBill {
	bill := AgentBill{}
	agent, guest := []agentBillEntry{}, []agentBillEntry{}
	for _, entry := range entries {
		if entry.Kind == models.TransactionPayment || entry.Kind == models.TransactionRefund {
			if entry.Company {
				bill.Paid = bill.Paid.Sub(entry.Amount)
			}
		} else if entry.Company {
			agent = append(agent, entry)
		} else {
			guest = append(guest, entry)
		}
	}
	bill.Agent, bill.Guest, bill.Paid = billPart(agent), billPart(guest), bill.Paid.Round(2)
	return bill
}

func billPart(entries []agentBillEntry) AgentBillPart {
	slices.SortStableFunc(entries, func(a, b agentBillEntry) int { return billLineRank(a.Kind) - billLineRank(b.Kind) })
	indices := map[string]int{}
	part := AgentBillPart{Lines: []AgentBillLine{}}
	for _, entry := range entries {
		label := entry.Label
		if split := strings.LastIndex(label, " ×"); split >= 0 {
			suffix := label[split+len(" ×"):]
			if suffix != "" && strings.Trim(suffix, "0123456789") == "" {
				label = label[:split]
			}
		}
		if i, ok := indices[label]; ok {
			part.Lines[i].Quantity += entry.Quantity
			part.Lines[i].Amount = part.Lines[i].Amount.Add(entry.Amount)
		} else {
			indices[label] = len(part.Lines)
			part.Lines = append(part.Lines, AgentBillLine{label, entry.Quantity, entry.Amount.Round(2)})
		}
		part.Total = part.Total.Add(entry.Amount)
	}
	part.Lines = slices.DeleteFunc(part.Lines, func(line AgentBillLine) bool { return line.Amount.IsZero() })
	part.Total = part.Total.Round(2)
	return part
}

func billLineRank(kind models.TransactionKind) int {
	switch kind {
	case models.TransactionCharge:
		return 0
	case models.TransactionTax:
		return 2
	default:
		return 1
	}
}
