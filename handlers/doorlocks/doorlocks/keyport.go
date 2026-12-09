package doorlocks

import (
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/models"
)

const keyportPageSize = 10

func buildKeyportProp(r *web.Request, prop *models.Property, base string) (map[string]any, error) {
	if enc, ok := r.Session().Pull[string]("keyport.pairing.code." + prop.Code); ok {
		plain, err := crypt.DecryptString(r, enc)
		if err != nil {
			return nil, err
		}
		expires, _ := r.Session().Pull[string]("keyport.pairing.expires." + prop.Code)
		inertia.Flash(r, "pairing", map[string]any{"code": plain, "expiresAt": expires})
	}
	devices, err := loadKeyportDevices(r, prop.ID, base)
	if err != nil {
		return nil, err
	}
	lockSearch := strings.TrimSpace(r.URL.Query().Get("lock_search"))
	locksPage, lockTotal, err := loadKeyportLocksPage(r, prop.ID, base, lockSearch, queryPage(r, "locks_page"))
	if err != nil {
		return nil, err
	}
	jobsPage, err := loadKeyportJobsPage(r, prop.ID, base, queryPage(r, "jobs_page"))
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"devices":        devices,
		"locks":          locksPage,
		"lockTotal":      lockTotal,
		"lockSearch":     lockSearch,
		"jobs":           jobsPage,
		"pairingCodeUrl": base + "/keyport/pairing-codes",
		"addLockUrl":     base + "/elocks",
	}, nil
}

func loadKeyportDevices(r *web.Request, propertyID int64, base string) ([]map[string]any, error) {
	rows, err := model.Query[models.KeyportDevice]().WhereEq("property_id", propertyID).OrderByDesc("id").Get(r)
	if err != nil {
		return nil, err
	}
	readersByDevice, err := loadReadersByDevice(r, propertyID)
	if err != nil {
		return nil, err
	}
	now := date.Now(r)
	out := make([]map[string]any, len(rows))
	for i, d := range rows {
		readers := readersByDevice[d.ID]
		out[i] = map[string]any{
			"id":                d.ID,
			"publicId":          d.PublicID,
			"name":              d.Name,
			"platform":          d.Platform,
			"agentVersion":      d.AgentVersion,
			"simulator":         d.Simulator,
			"clientCodePresent": d.ClientCodePresent,
			"lastSeenAt":        d.LastSeenAt,
			"revokedAt":         d.RevokedAt,
			"status":            d.Status(now).Badge(),
			"readerNote":        doorlocks.DeviceReaderNote(d, readers),
			"revokeUrl":         fmt.Sprintf("%s/keyport/devices/%d/revoke", base, d.ID),
			"deleteUrl":         fmt.Sprintf("%s/keyport/devices/%d", base, d.ID),
		}
	}
	return out, nil
}

func loadReadersByDevice(r *web.Request, propertyID int64) (map[int64][]models.KeyportDeviceReader, error) {
	rows, err := model.Query[models.KeyportDeviceReader]().WhereEq("property_id", propertyID).OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	out := make(map[int64][]models.KeyportDeviceReader)
	for _, rd := range rows {
		out[rd.KeyportDeviceID] = append(out[rd.KeyportDeviceID], rd)
	}
	return out, nil
}

func loadKeyportLocksPage(r *web.Request, propertyID int64, base, search string, page int) (map[string]any, int64, error) {
	totalAll, err := db.SelectOne[int64](r, "select count(*) from door_locks where property_id = ? and provider = 'elock'", propertyID)
	if err != nil {
		return nil, 0, err
	}
	matchedCount, rows, err := queryKeyportLocks(r, propertyID, search, page)
	if err != nil {
		return nil, 0, err
	}
	items := make([]map[string]any, len(rows))
	for i, l := range rows {
		unitName := ""
		if l.Unit != nil {
			unitName = l.Unit.Name
		}
		items[i] = map[string]any{
			"id":        l.ID,
			"name":      l.Name,
			"lockNo":    l.LockNo,
			"unitId":    l.UnitID,
			"unitName":  unitName,
			"updateUrl": fmt.Sprintf("%s/elocks/%d", base, l.ID),
			"deleteUrl": fmt.Sprintf("%s/elocks/%d", base, l.ID),
		}
	}
	return paginatedPayload(items, page, matchedCount), totalAll, nil
}

func queryKeyportLocks(r *web.Request, propertyID int64, search string, page int) (int64, []models.DoorLock, error) {
	offset := (page - 1) * keyportPageSize
	if search == "" {
		total, err := db.SelectOne[int64](r, "select count(*) from door_locks where property_id = ? and provider = 'elock'", propertyID)
		if err != nil {
			return 0, nil, err
		}
		rows, err := model.Query[models.DoorLock]().
			WhereEq("property_id", propertyID).WhereEq("provider", models.LockProviderELock).
			With("unit").OrderBy("id").Limit(keyportPageSize).Offset(offset).Get(r)
		return total, rows, err
	}
	like := "%" + strings.ToLower(search) + "%"
	total, err := db.SelectOne[int64](r, `
		select count(*) from door_locks
		where property_id = ? and provider = 'elock' and (lower(name) like ? or lower(coalesce(lock_no, '')) like ?)
	`, propertyID, like, like)
	if err != nil {
		return 0, nil, err
	}
	ids, err := db.Select[int64](r, `
		select id from door_locks
		where property_id = ? and provider = 'elock' and (lower(name) like ? or lower(coalesce(lock_no, '')) like ?)
		order by id asc limit ? offset ?
	`, propertyID, like, like, keyportPageSize, offset)
	if err != nil || len(ids) == 0 {
		return total, nil, err
	}
	rows, err := model.Query[models.DoorLock]().WhereIn("id", ids).With("unit").OrderBy("id").Get(r)
	return total, rows, err
}

func loadKeyportJobsPage(r *web.Request, propertyID int64, base string, page int) (map[string]any, error) {
	total, err := db.SelectOne[int64](r, "select count(*) from keyport_jobs where property_id = ?", propertyID)
	if err != nil {
		return nil, err
	}
	offset := (page - 1) * keyportPageSize
	rows, err := model.Query[models.KeyportJob]().
		WhereEq("property_id", propertyID).With("door_lock", "stay").
		OrderByDesc("id").Limit(keyportPageSize).Offset(offset).Get(r)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, len(rows))
	for i, j := range rows {
		lockName, stayRef := j.LockNo, ""
		if j.DoorLock != nil {
			lockName = j.DoorLock.Name
		}
		if j.Stay != nil {
			stayRef = j.Stay.Reference
		}
		items[i] = map[string]any{
			"id":        j.ID,
			"publicId":  j.PublicID,
			"type":      j.Type,
			"typeLabel": j.Type.Label(),
			"status":    j.Status.Badge(),
			"lockName":  lockName,
			"stayRef":   stayRef,
			"serial":    j.Serial,
			"errorCode": j.ErrorCode,
			"createdAt": j.CreatedAt,
			"cancelUrl": fmt.Sprintf("%s/keyport/jobs/%d/cancel", base, j.ID),
		}
	}
	return paginatedPayload(items, page, total), nil
}

func paginatedPayload(items []map[string]any, page int, total int64) map[string]any {
	lastPage := max(1, int((total+keyportPageSize-1)/keyportPageSize))
	return map[string]any{
		"data": items,
		"meta": map[string]any{"current_page": page, "per_page": keyportPageSize, "last_page": lastPage, "total": total},
	}
}

func queryPage(r *web.Request, key string) int {
	p, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil || p < 1 {
		return 1
	}
	return p
}
