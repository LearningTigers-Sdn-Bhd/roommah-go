package models

import "time"

type UnitType struct {
	ID              int64      `json:"id"`
	PropertyID      int64      `json:"property_id"`
	Name            string     `json:"name"`
	SellUnit        SellUnit   `json:"sell_unit" db:",default"`
	Description     *string    `json:"description"`
	MaxAdults       int        `json:"max_adults" db:",default"`
	MaxChildren     int        `json:"max_children" db:",default"`
	BaseOccupancy   int        `json:"base_occupancy" db:",default"`
	SmokingAllowed  bool       `json:"smoking_allowed" db:",default"`
	PetsAllowed     bool       `json:"pets_allowed" db:",default"`
	PrintLabel      *string    `json:"print_label"`
	TermsDocumentID *int64     `json:"terms_document_id"`
	Position        int        `json:"position" db:",default"`
	ArchivedAt      *time.Time `json:"archived_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
	Units    []Unit    `json:"units,omitzero" model:"has_many"`
}

func (u UnitType) IsArchived() bool {
	return u.ArchivedAt != nil
}

func (u UnitType) IsBedType() bool {
	return u.SellUnit == SellUnitBed
}
