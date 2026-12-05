package models

import "time"

type UnitOwnerKind string

const (
	OwnerKindIndividual UnitOwnerKind = "individual"
	OwnerKindCompany    UnitOwnerKind = "company"
)

func (k UnitOwnerKind) Label() string {
	switch k {
	case OwnerKindIndividual:
		return "Individual"
	case OwnerKindCompany:
		return "Company"
	default:
		return string(k)
	}
}

func IsValidUnitOwnerKind(k UnitOwnerKind) bool {
	return k == OwnerKindIndividual || k == OwnerKindCompany
}

func UnitOwnerKindOptions() []EnumOption {
	return []EnumOption{
		{Value: string(OwnerKindIndividual), Label: OwnerKindIndividual.Label()},
		{Value: string(OwnerKindCompany), Label: OwnerKindCompany.Label()},
	}
}

type UnitOwnerLinkStatus string

const (
	OwnerLinkPending UnitOwnerLinkStatus = "pending"
	OwnerLinkActive  UnitOwnerLinkStatus = "active"
	OwnerLinkRevoked UnitOwnerLinkStatus = "revoked"
)

func (s UnitOwnerLinkStatus) Label() string {
	switch s {
	case OwnerLinkPending:
		return "Waiting to accept"
	case OwnerLinkActive:
		return "Active"
	case OwnerLinkRevoked:
		return "Revoked"
	default:
		return string(s)
	}
}

func (s UnitOwnerLinkStatus) Tone() Tone {
	switch s {
	case OwnerLinkActive:
		return ToneSuccess
	case OwnerLinkPending:
		return ToneWarning
	default:
		return ToneNeutral
	}
}

func (s UnitOwnerLinkStatus) Badge() Badge {
	return Badge{Value: string(s), Label: s.Label(), Tone: s.Tone()}
}

func (s UnitOwnerLinkStatus) IsOpen() bool {
	return s == OwnerLinkPending || s == OwnerLinkActive
}

type OwnerNightState string

const (
	OwnerNightBooked    OwnerNightState = "booked"
	OwnerNightFree      OwnerNightState = "free"
	OwnerNightOwnerStay OwnerNightState = "owner_stay"
	OwnerNightBlocked   OwnerNightState = "blocked"
	OwnerNightNotOwned  OwnerNightState = "not_owned"
)

func (s OwnerNightState) Label() string {
	switch s {
	case OwnerNightBooked:
		return "Booked"
	case OwnerNightFree:
		return "Free"
	case OwnerNightOwnerStay:
		return "Owner stay"
	case OwnerNightBlocked:
		return "Blocked"
	case OwnerNightNotOwned:
		return "Not owned"
	default:
		return string(s)
	}
}

type UnitOwner struct {
	ID                 int64         `json:"id"`
	PropertyID         int64         `json:"property_id"`
	Kind               UnitOwnerKind `json:"kind" db:",default"`
	Name               string        `json:"name"`
	IdentityNumber     *string       `json:"identity_number"`
	Gender             *Gender       `json:"gender"`
	Phone              *string       `json:"phone"`
	Email              *string       `json:"email"`
	Address            *string       `json:"address"`
	RegistrationNumber *string       `json:"registration_number"`
	PICName            *string       `json:"pic_name"`
	PICIdentityNumber  *string       `json:"pic_identity_number"`
	PICGender          *Gender       `json:"pic_gender"`
	PICPhone           *string       `json:"pic_phone"`
	PICEmail           *string       `json:"pic_email"`
	Notes              *string       `json:"notes"`
	ArchivedAt         *time.Time    `json:"archived_at"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
}

func (o UnitOwner) IsArchived() bool {
	return o.ArchivedAt != nil
}

type UnitOwnerUser struct {
	ID          int64               `json:"id"`
	PropertyID  int64               `json:"property_id"`
	UnitOwnerID int64               `json:"unit_owner_id"`
	UserID      int64               `json:"user_id"`
	Status      UnitOwnerLinkStatus `json:"status"`
	InvitedBy   *int64              `json:"invited_by"`
	LastSentAt  *time.Time          `json:"last_sent_at"`
	AcceptedAt  *time.Time          `json:"accepted_at"`
	RevokedAt   *time.Time          `json:"revoked_at"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`

	Property  *Property  `json:"property,omitzero" model:"belongs_to"`
	UnitOwner *UnitOwner `json:"unit_owner,omitzero" model:"belongs_to"`
	User      *User      `json:"user,omitzero" model:"belongs_to"`
}
