package doorlocks

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

type KeyportJobWire struct {
	ID        string                `json:"id"`
	Type      models.KeyportJobType `json:"type"`
	CreatedAt string                `json:"created_at"`
	ExpiresAt string                `json:"expires_at"`
	Payload   KeyportJobWirePayload `json:"payload"`
}

type KeyportJobWirePayload struct {
	Display        KeyportJobWireDisplay `json:"display"`
	LockNo         string                `json:"lock_no"`
	CheckIn        string                `json:"check_in"`
	CheckOut       *string               `json:"check_out"`
	Flags          int                   `json:"flags"`
	ExpectedSerial *string               `json:"expected_serial"`
}

type KeyportJobWireDisplay struct {
	Room  string `json:"room"`
	Guest string `json:"guest"`
}

type StayKeyCardLockView struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	HasCard  bool   `json:"hasCard"`
	Stale    bool   `json:"stale"`
	Previous bool   `json:"previous"`
}

type StayKeyCardJobView struct {
	ID        int64        `json:"id"`
	PublicID  string       `json:"publicId"`
	Type      string       `json:"type"`
	TypeLabel string       `json:"typeLabel"`
	Status    models.Badge `json:"status"`
	LockName  string       `json:"lockName"`
	Serial    *string      `json:"serial"`
	ErrorCode *string      `json:"errorCode"`
	CreatedAt time.Time    `json:"createdAt"`
}

type StayKeyCardsView struct {
	Locks      []StayKeyCardLockView `json:"locks"`
	DeskOnline bool                  `json:"deskOnline"`
	HasDesk    bool                  `json:"hasDesk"`
	CanMake    bool                  `json:"canMake"`
	Jobs       []StayKeyCardJobView  `json:"jobs"`
	Syncing    bool                  `json:"syncing"`
}

func FormatKeyportJobWire(ctx context.Context, propID int64, job models.KeyportJob) KeyportJobWire {
	loc := core.PropertyLocation(ctx, propID)
	return KeyportJobWire{
		ID:        job.PublicID,
		Type:      job.Type,
		CreatedAt: job.CreatedAt.In(loc).Format(time.DateTime),
		ExpiresAt: job.ExpiresAt.In(loc).Format(time.DateTime),
		Payload: KeyportJobWirePayload{
			Display:        KeyportJobWireDisplay{Room: job.DisplayRoom, Guest: job.DisplayGuest},
			LockNo:         job.LockNo,
			CheckIn:        job.CheckInLocal,
			CheckOut:       job.CheckOutLocal,
			Flags:          job.Flags,
			ExpectedSerial: job.ExpectedSerial,
		},
	}
}

func DeviceReaderNote(device models.KeyportDevice, readers []models.KeyportDeviceReader) string {
	if device.Simulator {
		return "Simulator mode."
	}
	connected := false
	for _, r := range readers {
		if strings.EqualFold(r.Kind, "rfrw") && strings.EqualFold(r.State, "connected") {
			connected = true
			break
		}
	}
	if !connected {
		return "Card reader not connected."
	}
	if !device.ClientCodePresent {
		return "Site code missing on this PC."
	}
	return "Card reader ready."
}

func StayLockProviderLabels(ctx context.Context, prop *models.Property, stay models.Stay) []string {
	if stay.UnitID == nil {
		return nil
	}
	lock, err := model.Query[models.DoorLock]().WhereEq("property_id", prop.ID).WhereEq("unit_id", *stay.UnitID).First(ctx)
	if err != nil {
		return nil
	}
	allowed, err := AllowsProvider(ctx, prop, lock.Provider)
	if err != nil || !allowed {
		return nil
	}
	return []string{lock.Provider.Label()}
}

func BuildStayKeyCardsView(ctx context.Context, prop *models.Property, stay models.Stay) (*StayKeyCardsView, error) {
	allowed, err := AllowsProvider(ctx, prop, models.LockProviderELock)
	if err != nil || !allowed {
		return nil, err
	}
	jobs, err := model.Query[models.KeyportJob]().
		WhereEq("property_id", prop.ID).WhereEq("stay_id", stay.ID).
		With("door_lock").OrderByDesc("id").Limit(10).Get(ctx)
	if err != nil {
		return nil, err
	}
	current, err := currentStayELocks(ctx, prop.ID, stay)
	if err != nil {
		return nil, err
	}
	if len(jobs) == 0 && len(current) == 0 {
		return nil, nil
	}
	previous, err := previousCardedELocks(ctx, prop.ID, stay.ID, current)
	if err != nil {
		return nil, err
	}
	devices, err := model.Query[models.KeyportDevice]().WhereEq("property_id", prop.ID).WhereNull("revoked_at").Get(ctx)
	if err != nil {
		return nil, err
	}
	now := date.Now(ctx)
	online := false
	for _, d := range devices {
		if d.Status(now) == models.KeyportDeviceOnline {
			online = true
			break
		}
	}
	return assembleStayKeyCardsView(ctx, prop, stay, current, previous, jobs, len(devices) > 0, online), nil
}

func assembleStayKeyCardsView(
	ctx context.Context,
	prop *models.Property,
	stay models.Stay,
	current, previous []models.DoorLock,
	jobs []models.KeyportJob,
	hasDesk, deskOnline bool,
) *StayKeyCardsView {
	checkOut, loc := stayCheckOutLocal(ctx, prop, stay)
	expectedOut := checkOut.In(loc).Format(time.DateTime)

	lockViews := make([]StayKeyCardLockView, 0, len(current)+len(previous))
	for _, l := range current {
		hasCard, stale := stayLockCardState(ctx, prop.ID, stay.ID, l.ID, expectedOut)
		lockViews = append(lockViews, StayKeyCardLockView{ID: l.ID, Name: l.Name, HasCard: hasCard, Stale: stale})
	}
	for _, l := range previous {
		lockViews = append(lockViews, StayKeyCardLockView{ID: l.ID, Name: l.Name, HasCard: true, Previous: true})
	}

	jobViews := make([]StayKeyCardJobView, len(jobs))
	syncing := false
	for i, j := range jobs {
		if !j.Status.IsFinished() {
			syncing = true
		}
		lockName := j.LockNo
		if j.DoorLock != nil {
			lockName = j.DoorLock.Name
		}
		jobViews[i] = StayKeyCardJobView{
			ID: j.ID, PublicID: j.PublicID, Type: string(j.Type), TypeLabel: j.Type.Label(),
			Status: j.Status.Badge(), LockName: lockName, Serial: j.Serial, ErrorCode: j.ErrorCode, CreatedAt: j.CreatedAt,
		}
	}
	return &StayKeyCardsView{
		Locks:      lockViews,
		DeskOnline: deskOnline,
		HasDesk:    hasDesk,
		CanMake:    stay.Status == models.StayCheckedIn && hasDesk && len(current) > 0,
		Jobs:       jobViews,
		Syncing:    syncing,
	}
}

func currentStayELocks(ctx context.Context, propertyID int64, stay models.Stay) ([]models.DoorLock, error) {
	if stay.UnitID == nil {
		return nil, nil
	}
	return model.Query[models.DoorLock]().
		WhereEq("property_id", propertyID).WhereEq("unit_id", *stay.UnitID).
		WhereEq("provider", models.LockProviderELock).OrderBy("id").Get(ctx)
}

func previousCardedELocks(ctx context.Context, propertyID, stayID int64, current []models.DoorLock) ([]models.DoorLock, error) {
	exclude := make(map[int64]bool, len(current))
	for _, l := range current {
		exclude[l.ID] = true
	}
	rows, err := db.Select[models.DoorLock](ctx, `
		select l.* from door_locks l
		join (
			select distinct on (door_lock_id) door_lock_id, type
			from keyport_jobs
			where property_id = ? and stay_id = ? and door_lock_id is not null
			  and status = 'succeeded'
			  and type in ('guest_card.issue', 'guest_card.rewrite', 'guest_card.erase')
			order by door_lock_id, id desc
		) latest on latest.door_lock_id = l.id
		where l.property_id = ? and latest.type <> 'guest_card.erase'
		order by l.id asc
	`, propertyID, stayID, propertyID)
	if err != nil {
		return nil, err
	}
	out := make([]models.DoorLock, 0, len(rows))
	for _, l := range rows {
		if !exclude[l.ID] {
			out = append(out, l)
		}
	}
	return out, nil
}

func stayLockCardState(ctx context.Context, propertyID, stayID, lockID int64, expectedOut string) (bool, bool) {
	last, err := db.SelectOne[models.KeyportJob](ctx, `
		select * from keyport_jobs
		where property_id = ? and stay_id = ? and door_lock_id = ?
		  and type in ('guest_card.issue', 'guest_card.rewrite')
		  and status = 'succeeded' and serial is not null
		order by id desc limit 1
	`, propertyID, stayID, lockID)
	if err != nil {
		return false, false
	}
	stale := last.CheckOutLocal == nil || *last.CheckOutLocal != expectedOut
	return true, stale
}
