package ledger

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type GroupCheckOutChoice string

const (
	GroupChoiceNone    GroupCheckOutChoice = ""
	GroupChoiceCollect GroupCheckOutChoice = "collect"
	GroupChoiceRefund  GroupCheckOutChoice = "refund"
	GroupChoiceMove    GroupCheckOutChoice = "move"
)

type GroupCheckOutRowKind string

const (
	GroupRowReady          GroupCheckOutRowKind = "ready"
	GroupRowMoneyToSettle  GroupCheckOutRowKind = "money_to_settle"
	GroupRowDepartingLater GroupCheckOutRowKind = "departing_later"
	GroupRowCannotCheckOut GroupCheckOutRowKind = "cannot_check_out"
	GroupRowAlreadySettled GroupCheckOutRowKind = "already_settled"
)

func (k GroupCheckOutRowKind) Selectable() bool {
	return k == GroupRowReady || k == GroupRowMoneyToSettle
}

type GroupCheckOutRowPreview struct {
	StayID        int64                `json:"stay_id"`
	Reference     string               `json:"reference"`
	UnitName      string               `json:"unit_name"`
	GuestName     string               `json:"guest_name"`
	Status        models.StayStatus    `json:"status"`
	Kind          GroupCheckOutRowKind `json:"kind"`
	DepartureDate string               `json:"departure_date"`
	Balance       string               `json:"balance"`
	HeldPayments  string               `json:"held_payments"`
	HasOpenFolio  bool                 `json:"has_open_folio"`
}

type GroupCheckOutPreviewData struct {
	GroupID          int64                         `json:"group_id"`
	Reference        string                        `json:"reference"`
	GroupName        string                        `json:"group_name"`
	MasterFolioID    *int64                        `json:"master_folio_id"`
	MasterBalance    string                        `json:"master_balance"`
	MasterSettlement *GroupMasterSettlementPreview `json:"master_settlement"`
	Rows             []GroupCheckOutRowPreview     `json:"rows"`
	PaymentMethods   []models.PaymentMethodConfig  `json:"payment_methods"`
}

type GroupCheckOutRowInput struct {
	StayID          int64               `json:"stay_id"`
	Choice          GroupCheckOutChoice `json:"choice"`
	PaymentMethodID *int64              `json:"payment_method_id"`
	Reference       string              `json:"reference"`
	Amount          string              `json:"amount"`
}

type GroupOnePaymentInput struct {
	PayerStayID     int64  `json:"payer_stay_id"`
	PaymentMethodID *int64 `json:"payment_method_id"`
	Reference       string `json:"reference"`
	Amount          string `json:"amount"`
}

type GroupCheckOutInput struct {
	IdempotencyKey  string                  `json:"idempotency_key"`
	Rows            []GroupCheckOutRowInput `json:"rows"`
	OnePayment      *GroupOnePaymentInput   `json:"one_payment"`
	SettleMaster    bool                    `json:"settle_master"`
	CanCollect      bool                    `json:"-"`
	CanRefund       bool                    `json:"-"`
	CanTransfer     bool                    `json:"-"`
	CanSettleMaster bool                    `json:"-"`
}

type GroupCheckOutResult struct {
	CheckedOutStayIDs []int64
	SettledStayIDs    []int64
	Collected         numeric.Decimal
	Refunded          numeric.Decimal
	MovedToMaster     numeric.Decimal
	InvoiceNumber     string
}

var (
	ErrGroupCheckOutEmpty      = errors.New("Select at least one stay to check out or settle.")
	ErrGroupRowDuplicate       = errors.New("Each stay may appear at most once in a group check-out.")
	ErrGroupRowNotAvailable    = errors.New("This stay is not ready to check out or settle.")
	ErrGroupChoiceInvalid      = errors.New("Select a valid settlement choice for this stay.")
	ErrGroupPermissionRequired = errors.New("You do not have permission for the chosen settlement action.")
	ErrGroupNoMasterFolio      = errors.New("This group does not have an open Master folio.")
	ErrGroupCannotSettleMaster = errors.New("You do not have permission to send the Master folio to the City ledger.")
	ErrGroupInvalidPayer       = errors.New("Select an in-house or checked-out stay with an open folio as the paying stay.")
	ErrOnePaymentAmountChanged = errors.New("The combined payment total changed. Review the balances and try again.")
)

// GroupCheckOutPreview summarizes every stay of the group for the group check-out page.
func GroupCheckOutPreview(ctx context.Context, prop *models.Property, groupID int64, canSettleMaster bool) (GroupCheckOutPreviewData, error) {
	group, err := FindStayGroup(ctx, prop.ID, groupID)
	if err != nil {
		return GroupCheckOutPreviewData{}, err
	}
	stays, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("stay_group_id", group.ID).
		With("guest", "unit", "unit_type").OrderBy("id").Get(ctx)
	if err != nil {
		return GroupCheckOutPreviewData{}, err
	}
	methods, err := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", prop.ID).WhereEq("active", true).OrderBy("position").Get(ctx)
	if err != nil {
		return GroupCheckOutPreviewData{}, err
	}
	master, err := db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and master_stay_group_id = ? and status = 'open'", prop.ID, group.ID)
	var masterID *int64
	masterBal := "0.00"
	if err == nil {
		masterID = &master.ID
		bal, bErr := FolioBalance(ctx, master.ID)
		if bErr != nil {
			return GroupCheckOutPreviewData{}, bErr
		}
		masterBal = bal.Round(2).String()
	} else if !db.IsNotFound(err) {
		return GroupCheckOutPreviewData{}, err
	}
	settlement, err := groupMasterSettlementPreview(ctx, prop, master, canSettleMaster)
	if err != nil {
		return GroupCheckOutPreviewData{}, err
	}
	rows := make([]GroupCheckOutRowPreview, 0, len(stays))
	for _, s := range stays {
		row, err := buildGroupCheckOutRowPreview(ctx, prop, group.ID, s)
		if err != nil {
			return GroupCheckOutPreviewData{}, err
		}
		rows = append(rows, row)
	}
	name := group.Reference
	if group.Name != nil && strings.TrimSpace(*group.Name) != "" {
		name = *group.Name
	}
	return GroupCheckOutPreviewData{
		GroupID: group.ID, Reference: group.Reference, GroupName: name,
		MasterFolioID: masterID, MasterBalance: masterBal, MasterSettlement: settlement, Rows: rows, PaymentMethods: methods,
	}, nil
}

func buildGroupCheckOutRowPreview(ctx context.Context, prop *models.Property, groupID int64, stay models.Stay) (GroupCheckOutRowPreview, error) {
	folio, err := db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and stay_id = ? and status <> 'voided'", prop.ID, stay.ID)
	if err != nil && !db.IsNotFound(err) {
		return GroupCheckOutRowPreview{}, err
	}
	bal := numeric.FromInt(0).Round(2)
	held := numeric.FromInt(0).Round(2)
	if folio.ID != 0 {
		if bal, err = FolioBalance(ctx, folio.ID); err != nil {
			return GroupCheckOutRowPreview{}, err
		}
		if held, err = totalRefundableHeldTx(ctx, prop.ID, folio.ID); err != nil {
			return GroupCheckOutRowPreview{}, err
		}
	}
	kind, err := classifyGroupCheckOutRow(ctx, prop, groupID, stay, folio, bal)
	if err != nil {
		return GroupCheckOutRowPreview{}, err
	}
	unitName := ""
	if stay.Unit != nil {
		unitName = stay.Unit.Name
	} else if stay.UnitType != nil {
		unitName = stay.UnitType.Name
	}
	guestName := ""
	if stay.Guest != nil {
		guestName = stay.Guest.Name
	}
	return GroupCheckOutRowPreview{
		StayID: stay.ID, Reference: stay.Reference, UnitName: unitName, GuestName: guestName,
		Status: stay.Status, Kind: kind, DepartureDate: stay.DepartureDate.String(),
		Balance: bal.Round(2).String(), HeldPayments: held.Round(2).String(),
		HasOpenFolio: folio.ID != 0 && folio.Status == models.FolioOpen,
	}, nil
}

func classifyGroupCheckOutRow(ctx context.Context, prop *models.Property, groupID int64, stay models.Stay, folio models.Folio, bal numeric.Decimal) (GroupCheckOutRowKind, error) {
	switch stay.Status {
	case models.StayConfirmed:
		return GroupRowCannotCheckOut, nil
	case models.StayCheckedOut, models.StayCancelled, models.StayNoShow:
		if !bal.IsZero() {
			return GroupRowMoneyToSettle, nil
		}
		return GroupRowAlreadySettled, nil
	case models.StayCheckedIn:
		if stay.DepartureDate.After(prop.BusinessDate) {
			return GroupRowDepartingLater, nil
		}
		if folio.ID != 0 {
			receives, err := folioReceivesOtherStayScheduledCharges(ctx, prop, groupID, stay.ID, folio.ID)
			if err != nil {
				return "", err
			}
			if receives {
				return GroupRowCannotCheckOut, nil
			}
		}
		return GroupRowReady, nil
	default:
		return GroupRowCannotCheckOut, nil
	}
}

func folioReceivesOtherStayScheduledCharges(ctx context.Context, prop *models.Property, groupID, stayID, folioID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(
			select 1 from folio_routing_rules r
			join stays s on s.stay_group_id = r.stay_group_id and s.property_id = ?
			join stay_nights sn on sn.stay_id = s.id
			where r.stay_group_id = ? and r.target_folio_id = ?
				and s.id <> ? and s.status in ('confirmed', 'checked_in')
				and (r.stay_id is null or r.stay_id = s.id)
				and sn.date >= ?
				and not exists (select 1 from folio_lines fl where fl.idempotency_key = 'night:' || sn.id)
		)
	`, prop.ID, groupID, folioID, stayID, prop.BusinessDate)
}

func validateGroupCheckOutRowsTx(ctx context.Context, prop *models.Property, groupID int64, input GroupCheckOutInput) (map[int64]models.Stay, error) {
	if len(input.Rows) == 0 {
		return nil, ErrGroupCheckOutEmpty
	}
	seen := make(map[int64]bool, len(input.Rows))
	ids := make([]int64, 0, len(input.Rows))
	for _, r := range input.Rows {
		if seen[r.StayID] {
			return nil, ErrGroupRowDuplicate
		}
		seen[r.StayID] = true
		ids = append(ids, r.StayID)
	}
	stays, err := db.Select[models.Stay](ctx, `
		select * from stays where property_id = ? and stay_group_id = ? and id = any(?) order by id for update
	`, prop.ID, groupID, ids)
	if err != nil {
		return nil, err
	}
	if len(stays) != len(ids) {
		return nil, sql.ErrNoRows
	}
	if input.SettleMaster && !input.CanSettleMaster {
		return nil, ErrGroupCannotSettleMaster
	}
	byID := make(map[int64]models.Stay, len(stays))
	for _, s := range stays {
		byID[s.ID] = s
	}
	for _, r := range input.Rows {
		if err := validateGroupRowChoice(r, input); err != nil {
			return nil, err
		}
		folio, err := db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and stay_id = ? and status <> 'voided'", prop.ID, r.StayID)
		if err != nil && !db.IsNotFound(err) {
			return nil, err
		}
		bal := numeric.FromInt(0).Round(2)
		if folio.ID != 0 {
			if bal, err = FolioBalance(ctx, folio.ID); err != nil {
				return nil, err
			}
		}
		kind, err := classifyGroupCheckOutRow(ctx, prop, groupID, byID[r.StayID], folio, bal)
		if err != nil {
			return nil, err
		}
		if !kind.Selectable() {
			return nil, ErrGroupRowNotAvailable
		}
	}
	return byID, nil
}

func validateGroupRowChoice(r GroupCheckOutRowInput, input GroupCheckOutInput) error {
	switch r.Choice {
	case GroupChoiceNone:
		return nil
	case GroupChoiceCollect:
		if !input.CanCollect {
			return ErrGroupPermissionRequired
		}
		if input.OnePayment != nil && r.StayID != input.OnePayment.PayerStayID && !input.CanTransfer {
			return ErrGroupPermissionRequired
		}
		return nil
	case GroupChoiceRefund:
		if !input.CanRefund {
			return ErrGroupPermissionRequired
		}
		return nil
	case GroupChoiceMove:
		if !input.CanTransfer {
			return ErrGroupPermissionRequired
		}
		return nil
	default:
		return ErrGroupChoiceInvalid
	}
}
