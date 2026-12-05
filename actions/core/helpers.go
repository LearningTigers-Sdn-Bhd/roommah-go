package core

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

func TrimOptional(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func DerefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func RandomHexToken(numBytes int) string {
	buf := make([]byte, numBytes)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func PropertyToday(ctx context.Context, propertyID int64) date.Date {
	if prop, err := model.Find[models.Property](ctx, propertyID); err == nil && !prop.BusinessDate.IsZero() {
		return prop.BusinessDate
	}
	now := date.Now(ctx)
	tz := "Asia/Kuala_Lumpur"
	if setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", propertyID).First(ctx); err == nil && setting.TimeZone != "" {
		tz = setting.TimeZone
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	local := now.In(loc)
	return date.Date{Year: local.Year(), Month: local.Month(), Day: local.Day()}
}

func MonthStart(d date.Date) date.Date {
	return date.Date{Year: d.Year, Month: d.Month, Day: 1}
}

func MaxDate(a, b date.Date) date.Date {
	if a.After(b) {
		return a
	}
	return b
}

func DedupePositiveIDs(ids []int64) []int64 {
	seen := map[int64]bool{}
	var out []int64
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
