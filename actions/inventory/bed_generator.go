package inventory

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

const MaxGeneratedBeds = 50

var (
	ErrBedGenerateCountInvalid  = errors.New("enter between 1 and 50 beds")
	ErrBedGeneratePrefixInvalid = errors.New("bed prefix must be 10 characters or fewer")
	ErrBedGenerateUnitsInvalid  = errors.New("select active dorm units from this property without duplicates")
	ErrNoDormUnitsWithoutBeds   = errors.New("no beds added; every active dorm unit already has beds")
)

type GenerateBedsInput struct {
	Count   int
	Prefix  string
	UnitIDs []int64
}

func BedRoomLetter(roomIndex int) string {
	var b strings.Builder
	for n := roomIndex + 1; n > 0; n = (n - 1) / 26 {
		b.WriteByte(byte('A' + (n-1)%26))
	}
	s := b.String()
	out := make([]byte, len(s))
	for i := range s {
		out[i] = s[len(s)-1-i]
	}
	return string(out)
}

func NextBedNumber(prefix string, existingLabels []string) int {
	re := regexp.MustCompile(`(?i)^` + regexp.QuoteMeta(prefix) + `(\d+)$`)
	highest := 0
	for _, label := range existingLabels {
		m := re.FindStringSubmatch(label)
		if len(m) == 2 {
			if n, err := strconv.Atoi(m[1]); err == nil && n > highest {
				highest = n
			}
		}
	}
	return highest + 1
}

func BuildBedLabels(prefix string, count, start int) []string {
	if count < 1 {
		return []string{}
	}
	if start < 1 {
		start = 1
	}
	labels := make([]string, count)
	for i := range count {
		labels[i] = fmt.Sprintf("%s%d", prefix, start+i)
	}
	return labels
}

func PropertyBedPrefixes(ctx context.Context, propertyID int64) (map[int64]string, error) {
	unitIDs, err := db.Select[int64](ctx, `
		select u.id
		from units u
		join unit_types ut on ut.id = u.unit_type_id
		where u.property_id = ?
			and u.status = 'available'
			and u.archived_at is null
			and ut.sell_unit = 'bed'
		order by u.position asc, u.id asc
	`, propertyID)
	if err != nil {
		return nil, err
	}
	prefixes := make(map[int64]string, len(unitIDs))
	for i, id := range unitIDs {
		prefixes[id] = BedRoomLetter(i)
	}
	return prefixes, nil
}

func GenerateBeds(ctx context.Context, prop *models.Property, actor *models.User, input GenerateBedsInput) ([]models.Bed, error) {
	if input.Count < 1 || input.Count > MaxGeneratedBeds {
		return nil, ErrBedGenerateCountInvalid
	}
	prefix := strings.TrimSpace(input.Prefix)
	if len([]rune(prefix)) > 10 {
		return nil, ErrBedGeneratePrefixInvalid
	}
	if hasDuplicateIDs(input.UnitIDs) {
		return nil, ErrBedGenerateUnitsInvalid
	}

	affectedTypes := map[int64]bool{}
	created, err := db.TransactionValue(ctx, func(ctx context.Context) ([]models.Bed, error) {
		prefixes, err := PropertyBedPrefixes(ctx, prop.ID)
		if err != nil {
			return nil, err
		}
		targets, err := resolveGenerateTargets(ctx, prop.ID, input.UnitIDs, prefixes)
		if err != nil {
			return nil, err
		}
		var out []models.Bed
		for _, unit := range targets {
			unitPrefix := prefix
			if unitPrefix == "" {
				unitPrefix = prefixes[unit.ID]
			}
			added, err := insertGeneratedBedsForUnit(ctx, unit, unitPrefix, input.Count)
			if err != nil {
				return nil, err
			}
			out = append(out, added...)
			affectedTypes[unit.UnitTypeID] = true
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "bed.generated", "property", prop.ID, map[string]any{
			"count": len(out), "units": len(targets),
		})
		return out, err
	})
	if err == nil {
		for typeID := range affectedTypes {
			dispatchFullUnitTypeAvailability(ctx, prop.ID, typeID)
		}
	}
	return created, err
}

func resolveGenerateTargets(ctx context.Context, propertyID int64, pickedIDs []int64, prefixes map[int64]string) ([]models.Unit, error) {
	if len(pickedIDs) > 0 {
		units := make([]models.Unit, 0, len(pickedIDs))
		for _, id := range pickedIDs {
			if _, ok := prefixes[id]; !ok {
				return nil, ErrBedGenerateUnitsInvalid
			}
			u, err := db.SelectOne[models.Unit](ctx, "select * from units where id = ? and property_id = ? for update", id, propertyID)
			if err != nil {
				return nil, ErrBedGenerateUnitsInvalid
			}
			units = append(units, u)
		}
		return units, nil
	}
	units, err := db.Select[models.Unit](ctx, `
		select u.*
		from units u
		join unit_types ut on ut.id = u.unit_type_id
		where u.property_id = ?
			and u.status = 'available'
			and u.archived_at is null
			and ut.sell_unit = 'bed'
			and not exists (select 1 from beds b where b.unit_id = u.id and b.archived_at is null)
		order by u.position asc, u.id asc
		for update of u
	`, propertyID)
	if err != nil {
		return nil, err
	}
	if len(units) == 0 {
		return nil, ErrNoDormUnitsWithoutBeds
	}
	return units, nil
}

func insertGeneratedBedsForUnit(ctx context.Context, unit models.Unit, prefix string, count int) ([]models.Bed, error) {
	activeLabels, err := db.Select[string](ctx, "select label from beds where unit_id = ? and archived_at is null", unit.ID)
	if err != nil {
		return nil, err
	}
	maxPos, err := db.SelectOne[int](ctx, "select coalesce(max(position), 0) from beds where unit_id = ?", unit.ID)
	if err != nil {
		return nil, err
	}
	start := NextBedNumber(prefix, activeLabels)
	labels := BuildBedLabels(prefix, count, start)
	created := make([]models.Bed, 0, len(labels))
	for i, lbl := range labels {
		bed := models.Bed{
			UnitID:             unit.ID,
			Label:              lbl,
			Position:           maxPos + i + 1,
			HousekeepingStatus: unit.HousekeepingStatus,
		}
		if err := model.Create(ctx, &bed); err != nil {
			return nil, err
		}
		created = append(created, bed)
	}
	return created, nil
}

func hasDuplicateIDs(ids []int64) bool {
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if id < 1 || seen[id] {
			return true
		}
		seen[id] = true
	}
	return false
}
