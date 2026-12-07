package core

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type AgeGroupInput struct {
	ID     *int64 `json:"id"`
	Label  string `json:"label"`
	MaxAge *int   `json:"max_age"`
}

var ErrInvalidAgeGroups = errors.New("use unique names and increasing maximum ages between 0 and 17")

func SeedPropertyAgeGroups(ctx context.Context, propertyID int64) error {
	_, err := db.Exec(ctx, `
		insert into property_age_groups(property_id,label,min_age,max_age)
		select ?,preset.label,preset.min_age,preset.max_age from (values ('Infant',0,3),('Child',4,11)) preset(label,min_age,max_age)
		where not exists (select 1 from property_age_groups where property_id=?)
		on conflict do nothing
	`, propertyID, propertyID)
	return err
}

func PropertyAgeGroups(ctx context.Context, propertyID int64) ([]models.PropertyAgeGroup, error) {
	rows, err := model.Query[models.PropertyAgeGroup]().WhereEq("property_id", propertyID).WhereEq("active", true).OrderBy("min_age").Get(ctx)
	if rows == nil {
		rows = []models.PropertyAgeGroup{}
	}
	return rows, err
}

func SaveAgeGroups(ctx context.Context, propertyID int64, actor *models.User, input []AgeGroupInput) error {
	groups, err := normalizeAgeGroups(propertyID, input)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.SelectOne[int64](ctx, "select id from properties where id=? for update", propertyID); err != nil {
			return err
		}
		current, err := PropertyAgeGroups(ctx, propertyID)
		if err != nil {
			return err
		}
		if !ageGroupsBelongToProperty(groups, current) {
			return &db.NotFoundError{Table: "property_age_groups"}
		}
		if sameAgeGroups(groups, current) {
			return nil
		}
		if _, err := db.Exec(ctx, "update property_age_groups set active=false,updated_at=now() where property_id=? and active", propertyID); err != nil {
			return err
		}
		for i := range groups {
			g := &groups[i]
			if g.ID == 0 {
				if err := model.Create(ctx, g); err != nil {
					return err
				}
				if err := seedNewAgeGroupPrices(ctx, propertyID, g.ID); err != nil {
					return err
				}
				continue
			}
			if _, err := db.Exec(ctx, "update property_age_groups set label=?,min_age=?,max_age=?,active=true,updated_at=now() where id=? and property_id=?",
				g.Label, g.MinAge, g.MaxAge, g.ID, propertyID); err != nil {
				return err
			}
		}
		if err := removeInactiveAgeGroupPrices(ctx, propertyID); err != nil {
			return err
		}
		return LogActivity(ctx, &propertyID, actor, "property.age-groups-updated", "property", propertyID, map[string]any{"before": current, "after": groups})
	})
}

func normalizeAgeGroups(propertyID int64, input []AgeGroupInput) ([]models.PropertyAgeGroup, error) {
	if input == nil || len(input) > 18 {
		return nil, ErrInvalidAgeGroups
	}
	rows := make([]models.PropertyAgeGroup, 0, len(input))
	labels := map[string]bool{}
	ids := map[int64]bool{}
	minimum := 0
	for _, item := range input {
		label := strings.TrimSpace(item.Label)
		key := strings.ToLower(label)
		if label == "" || utf8.RuneCountInString(label) > 60 || labels[key] || item.MaxAge == nil || *item.MaxAge < minimum || *item.MaxAge > 17 {
			return nil, ErrInvalidAgeGroups
		}
		row := models.PropertyAgeGroup{PropertyID: propertyID, Label: label, MinAge: minimum, MaxAge: *item.MaxAge, Active: true}
		if item.ID != nil {
			if *item.ID < 1 || ids[*item.ID] {
				return nil, ErrInvalidAgeGroups
			}
			ids[*item.ID] = true
			row.ID = *item.ID
		}
		rows = append(rows, row)
		labels[key] = true
		minimum = *item.MaxAge + 1
	}
	return rows, nil
}

func ageGroupsBelongToProperty(groups, current []models.PropertyAgeGroup) bool {
	ids := map[int64]bool{0: true}
	for _, g := range current {
		ids[g.ID] = true
	}
	for _, g := range groups {
		if !ids[g.ID] {
			return false
		}
	}
	return true
}

func sameAgeGroups(groups, current []models.PropertyAgeGroup) bool {
	if len(groups) != len(current) {
		return false
	}
	for i, g := range groups {
		if g != current[i] {
			return false
		}
	}
	return true
}
