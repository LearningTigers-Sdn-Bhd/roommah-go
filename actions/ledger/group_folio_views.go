package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type GroupFolioView struct {
	models.Folio
	Payer              string             `json:"payer"`
	Balance            numeric.Decimal    `json:"balance"`
	Lines              []models.FolioLine `json:"lines"`
	Movable            []int64            `json:"movable_line_ids"`
	UndoableTaxLineIDs []int64            `json:"undoable_tax_line_ids"`
}

func GroupFolioViews(ctx context.Context, propertyID, groupID int64) ([]GroupFolioView, error) {
	folios, err := db.Select[GroupFolioView](ctx, `
		select f.*, coalesce(c.name, g.name, '') as payer, coalesce(balance.amount, 0)::numeric(12,2) as balance
		from folios f
		left join stays s on s.property_id = f.property_id and s.id = f.stay_id
		left join companies c on c.property_id = f.property_id and c.id = f.payer_company_id
		left join guests g on g.property_id = f.property_id and g.id = f.payer_guest_id
		left join lateral (select sum(l.amount) as amount from folio_lines l where l.folio_id = f.id) balance on true
		where f.property_id = ? and (f.master_stay_group_id = ? or f.third_party_stay_group_id = ? or s.stay_group_id = ?)
		order by f.master_stay_group_id is null, f.id
	`, propertyID, groupID, groupID, groupID)
	if err != nil {
		return nil, err
	}
	return folios, loadGroupFolioLines(ctx, propertyID, folios)
}

func loadGroupFolioLines(ctx context.Context, propertyID int64, folios []GroupFolioView) error {
	if len(folios) == 0 {
		return nil
	}
	ids := make([]int64, len(folios))
	index := make(map[int64]*GroupFolioView, len(folios))
	for i := range folios {
		folio := &folios[i]
		ids[i], index[folio.ID] = folio.ID, folio
		folio.Lines, folio.Movable, folio.UndoableTaxLineIDs = []models.FolioLine{}, []int64{}, []int64{}
	}
	lines, err := db.Select[models.FolioLine](ctx, `
		select l.* from folio_lines l join folios f on f.id = l.folio_id where f.property_id = ? and f.id = any(?) order by l.id
	`, propertyID, ids)
	if err != nil {
		return err
	}
	reversed := map[int64]bool{}
	byID := make(map[int64]models.FolioLine, len(lines))
	for _, line := range lines {
		byID[line.ID] = line
		if line.ReversalOfID != nil {
			reversed[*line.ReversalOfID] = true
		}
	}
	originals, err := movedCollectedTaxOriginals(ctx, lines)
	if err != nil {
		return err
	}
	for _, line := range lines {
		folio := index[line.FolioID]
		folio.Lines = append(folio.Lines, line)
		if folio.Status != models.FolioOpen || line.ReversalOfID != nil || reversed[line.ID] {
			continue
		}
		if line.Kind == models.TransactionCharge && line.ParentLineID == nil {
			folio.Movable = append(folio.Movable, line.ID)
		} else if line.Kind == models.TransactionTax && line.ParentLineID != nil {
			if parent, ok := byID[*line.ParentLineID]; ok && parent.ParentLineID == nil && !reversed[parent.ID] && parent.FolioID != line.FolioID {
				if target := index[parent.FolioID]; target != nil && target.Status == models.FolioOpen {
					folio.Movable = append(folio.Movable, line.ID)
				}
			}
			if orig, ok := originals[line.ID]; ok {
				if origFolio := index[orig.FolioID]; origFolio != nil && origFolio.Status == models.FolioOpen {
					folio.UndoableTaxLineIDs = append(folio.UndoableTaxLineIDs, line.ID)
				}
			}
		}
	}
	return nil
}

func GroupRoutingRules(ctx context.Context, propertyID, groupID int64) ([]models.FolioRoutingRule, error) {
	return db.Select[models.FolioRoutingRule](ctx, `
		select r.* from folio_routing_rules r join stay_groups g on g.id = r.stay_group_id
		where g.property_id = ? and g.id = ? order by r.source, r.id
	`, propertyID, groupID)
}
