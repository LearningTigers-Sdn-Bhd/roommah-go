package ledger

import (
	"context"
	"database/sql"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// FacilityRow is one facility on a settings list, with its charge item's price and code.
type FacilityRow struct {
	models.Facility
	DefaultAmount *numeric.Decimal `json:"default_amount"`
	Code          string           `json:"code"`
	RateLabel     string           `json:"rate_label" db:"-"`
	TaxIDs        []int64          `json:"tax_ids" db:"-"`
	SessionTimes  []string         `json:"session_times" db:"-"`
}

// FacilityRows lists one kind's facilities (all kinds when kind is ""), available first, by position.
func FacilityRows(ctx context.Context, propertyID int64, kind models.FacilityKind) ([]FacilityRow, error) {
	rows, err := db.Select[FacilityRow](ctx, `
		select f.*, ci.default_amount, tc.code from facilities f
		join charge_items ci on ci.id = f.charge_item_id join transaction_codes tc on tc.id = ci.transaction_code_id
		where f.property_id = ? and f.archived_at is null and (? = '' or f.kind = ?)
		order by f.active desc, f.kind, f.position, f.id`, propertyID, kind, kind)
	if err != nil {
		return nil, err
	}
	sessions, err := model.Query[models.FacilitySession]().WhereEq("property_id", propertyID).OrderBy("starts_at").Get(ctx)
	if err != nil {
		return nil, err
	}
	taxes, err := db.Select[struct {
		CodeID int64 `db:"code_id"`
		TaxID  int64 `db:"tax_id"`
		ItemID int64 `db:"item_id"`
	}](ctx, `select ci.transaction_code_id as code_id, l.tax_id, ci.id as item_id from tax_transaction_codes l
		join charge_items ci on ci.transaction_code_id = l.transaction_code_id where ci.property_id = ? order by l.tax_id`, propertyID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].RateLabel = rows[i].RateBasis.Label(rows[i].BookedBy)
		rows[i].TaxIDs, rows[i].SessionTimes = []int64{}, []string{}
		for _, t := range taxes {
			if t.ItemID == rows[i].ChargeItemID {
				rows[i].TaxIDs = append(rows[i].TaxIDs, t.TaxID)
			}
		}
		for _, s := range sessions {
			if s.FacilityID == rows[i].ID {
				rows[i].SessionTimes = append(rows[i].SessionTimes, s.StartsAt)
			}
		}
	}
	return rows, nil
}

// FindFacilityRow loads one facility of the property and kind.
func FindFacilityRow(ctx context.Context, propertyID, facilityID int64, kind models.FacilityKind) (FacilityRow, error) {
	rows, err := FacilityRows(ctx, propertyID, kind)
	if err != nil {
		return FacilityRow{}, err
	}
	for _, r := range rows {
		if r.ID == facilityID {
			return r, nil
		}
	}
	return FacilityRow{}, sql.ErrNoRows
}

// FacilitySessions lists a facility's sessions by start time.
func FacilitySessions(ctx context.Context, propertyID, facilityID int64) ([]models.FacilitySession, error) {
	return model.Query[models.FacilitySession]().WhereEq("property_id", propertyID).WhereEq("facility_id", facilityID).OrderBy("starts_at").OrderBy("ends_at").Get(ctx)
}

// FacilityOption is one bookable facility in the Book Sheet, with its sessions and list price.
type FacilityOption struct {
	ID           int64                    `json:"id"`
	Name         string                   `json:"name"`
	Kind         models.FacilityKind      `json:"kind"`
	BookedBy     models.FacilityBookedBy  `json:"booked_by"`
	Capacity     int                      `json:"capacity"`
	RateLabel    string                   `json:"rate_label" db:"-"`
	ListPrice    *numeric.Decimal         `json:"list_price"`
	PrivatePrice *numeric.Decimal         `json:"private_price"`
	Sessions     []models.FacilitySession `json:"sessions"`
}

// FacilityOptions lists the available facilities, Activities first, each in settings order.
func FacilityOptions(ctx context.Context, propertyID int64) ([]FacilityOption, error) {
	rows, err := FacilityRows(ctx, propertyID, "")
	if err != nil {
		return nil, err
	}
	sessions, err := model.Query[models.FacilitySession]().WhereEq("property_id", propertyID).OrderBy("starts_at").Get(ctx)
	if err != nil {
		return nil, err
	}
	out := []FacilityOption{}
	for _, r := range rows {
		if !r.Active {
			continue
		}
		opt := FacilityOption{ID: r.ID, Name: r.Name, Kind: r.Kind, BookedBy: r.BookedBy, Capacity: r.Capacity,
			RateLabel: r.RateLabel, ListPrice: r.DefaultAmount, PrivatePrice: r.PrivateAmount, Sessions: []models.FacilitySession{}}
		for _, s := range sessions {
			if s.FacilityID == r.ID {
				opt.Sessions = append(opt.Sessions, s)
			}
		}
		out = append(out, opt)
	}
	return out, nil
}
