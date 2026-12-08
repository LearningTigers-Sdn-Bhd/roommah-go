package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

var (
	ErrUnitsInHouse                  = errors.New("Check out all units first.")
	ErrFolioReceivesScheduledCharges = errors.New("This folio still receives scheduled charges. Move those charges or wait until they post.")
)

func checkFolioCanClose(ctx context.Context, prop *models.Property, folio models.Folio) error {
	if folio.Status != models.FolioOpen {
		return ErrFolioNotOpen
	}
	if err := checkCompanyFolioSchedule(ctx, prop, folio); err != nil {
		return err
	}
	if folio.MasterStayGroupID != nil || folio.ThirdPartyStayGroupID != nil {
		pendingReversal, err := hasUnreversedVoidCityLedgerLine(ctx, prop.ID, folio.ID)
		if err != nil {
			return err
		}
		if pendingReversal {
			return ErrCityLedgerReversalRequired
		}
	}
	pending, err := db.SelectOne[bool](ctx, `select exists(select 1 from gateway_refund_allocations r
		join payments p on p.id = r.payment_id and p.property_id = r.property_id
		where p.property_id = ? and p.folio_id = ? and r.status = 'pending')`, prop.ID, folio.ID)
	if err == nil && pending {
		return ErrOnlineRefundPending
	}
	return err
}

func checkCompanyFolioSchedule(ctx context.Context, prop *models.Property, folio models.Folio) error {
	groupID := folio.ThirdPartyStayGroupID
	if folio.MasterStayGroupID != nil {
		groupID = folio.MasterStayGroupID
		units, err := db.Select[string](ctx, `select coalesce(u.name, s.reference) from stays s
			left join units u on u.property_id = s.property_id and u.id = s.unit_id
			where s.property_id = ? and s.stay_group_id = ? and s.status = 'checked_in' order by u.name, s.id`, prop.ID, *groupID)
		if err != nil {
			return err
		}
		if len(units) == 1 {
			return fmt.Errorf("Unit %s is still in-house. %w", units[0], ErrUnitsInHouse)
		}
		if len(units) > 1 {
			return fmt.Errorf("Units %s are still in-house. %w", strings.Join(units, ", "), ErrUnitsInHouse)
		}
	}
	if groupID == nil {
		return nil
	}
	receives, err := receivesCompanyFolioSchedule(ctx, prop, *groupID, folio.ID)
	if err == nil && receives {
		return ErrFolioReceivesScheduledCharges
	}
	return err
}

func receivesCompanyFolioSchedule(ctx context.Context, prop *models.Property, groupID, folioID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `with live as (
		select id, property_id, stay_group_id from stays
		where property_id = ? and stay_group_id = ? and status in ('confirmed', 'checked_in')
	), scheduled as (
		select distinct s.id, s.stay_group_id, c.id as code_id, 'unit' as category
		from live s join stay_nights n on n.stay_id = s.id
		left join transaction_codes c on c.property_id = s.property_id and c.system_key = 'unit_revenue'
		where not exists (select 1 from folio_lines l where l.idempotency_key = 'night:' || n.id)
		union
		select distinct s.id, s.stay_group_id, c.id, c.category
		from live s join stay_add_ons a on a.stay_id = s.id
		join charge_items i on i.id = a.charge_item_id and i.property_id = s.property_id
		join transaction_codes c on c.id = i.transaction_code_id and c.property_id = s.property_id
		where a.folio_line_id is null
	) select exists (
		select 1 from scheduled s cross join lateral (
			select r.target_folio_id from folio_routing_rules r
			where r.stay_group_id = s.stay_group_id and (r.stay_id is null or r.stay_id = s.id)
				and (r.transaction_code_id is null or r.transaction_code_id = s.code_id)
				and (r.category is null or r.category = s.category)
			order by (r.transaction_code_id is not null) desc, (r.category is not null) desc, (r.stay_id is not null) desc
			limit 1
		) route where route.target_folio_id = ?
	)`, prop.ID, groupID, folioID)
}

func lockFolioByID(ctx context.Context, propertyID, folioID int64) (models.Folio, error) {
	return db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and id = ? for update", propertyID, folioID)
}
