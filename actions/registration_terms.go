package actions

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var ErrTermsEmpty = errors.New("terms title, body, and at least one checklist item are required")

type ActiveTermsView struct {
	Terms models.RegistrationCardTerms      `json:"terms"`
	Items []models.RegistrationCardTermItem `json:"items"`
}

var defaultTermChecklist = []string{
	"I confirm my guest and identity details are accurate.",
	"I agree to follow the house rules and quiet hours.",
	"I accept responsibility for the unit during my stay.",
}

func SeedDefaultRegistrationTerms(ctx context.Context, prop *models.Property) error {
	exists, err := db.SelectOne[bool](ctx, "select exists(select 1 from registration_card_terms where property_id = ? and is_active = true)", prop.ID)
	if err != nil || exists {
		return err
	}

	terms := models.RegistrationCardTerms{
		PropertyID: prop.ID,
		Locale:     "en",
		Version:    1,
		Title:      "House rules and stay terms",
		Body:       "Please respect quiet hours after 10:00 PM, keep the unit smoke-free, and report any damage promptly.",
		IsActive:   true,
	}
	if err := model.Create(ctx, &terms); err != nil {
		return err
	}
	for i, label := range defaultTermChecklist {
		item := models.RegistrationCardTermItem{TermsID: terms.ID, Position: i + 1, Label: label}
		if err := model.Create(ctx, &item); err != nil {
			return err
		}
	}
	return nil
}

func ActiveRegistrationTerms(ctx context.Context, prop *models.Property) (ActiveTermsView, error) {
	terms, err := model.Query[models.RegistrationCardTerms]().
		WhereEq("property_id", prop.ID).WhereEq("is_active", true).OrderByDesc("version").First(ctx)
	if db.IsNotFound(err) {
		if seedErr := SeedDefaultRegistrationTerms(ctx, prop); seedErr != nil {
			return ActiveTermsView{}, seedErr
		}
		terms, err = model.Query[models.RegistrationCardTerms]().
			WhereEq("property_id", prop.ID).WhereEq("is_active", true).OrderByDesc("version").First(ctx)
	}
	if err != nil {
		return ActiveTermsView{}, err
	}

	items, err := model.Query[models.RegistrationCardTermItem]().
		WhereEq("terms_id", terms.ID).OrderBy("position").OrderBy("id").Get(ctx)
	if err != nil {
		return ActiveTermsView{}, err
	}
	return ActiveTermsView{Terms: terms, Items: items}, nil
}

func SaveRegistrationTerms(ctx context.Context, prop *models.Property, actor *models.User, title, body string, itemLabels []string) (ActiveTermsView, error) {
	cleanTitle := strings.TrimSpace(title)
	cleanBody := strings.TrimSpace(body)
	var cleanItems []string
	for _, raw := range itemLabels {
		if trimmed := strings.TrimSpace(raw); trimmed != "" {
			cleanItems = append(cleanItems, trimmed)
		}
	}
	if cleanTitle == "" || cleanBody == "" || len(cleanItems) == 0 {
		return ActiveTermsView{}, ErrTermsEmpty
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (ActiveTermsView, error) {
		maxVersion, err := db.SelectOne[int](ctx, "select coalesce(max(version), 0)::int from registration_card_terms where property_id = ?", prop.ID)
		if err != nil {
			return ActiveTermsView{}, err
		}
		if _, err := db.Exec(ctx, "update registration_card_terms set is_active = false, updated_at = now() where property_id = ? and is_active = true", prop.ID); err != nil {
			return ActiveTermsView{}, err
		}

		terms := models.RegistrationCardTerms{
			PropertyID: prop.ID, Locale: "en", Version: maxVersion + 1,
			Title: cleanTitle, Body: cleanBody, IsActive: true,
		}
		if err := model.Create(ctx, &terms); err != nil {
			return ActiveTermsView{}, err
		}

		items := make([]models.RegistrationCardTermItem, 0, len(cleanItems))
		for i, label := range cleanItems {
			item := models.RegistrationCardTermItem{TermsID: terms.ID, Position: i + 1, Label: label}
			if err := model.Create(ctx, &item); err != nil {
				return ActiveTermsView{}, err
			}
			items = append(items, item)
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "registration_terms.updated", "property", prop.ID, map[string]any{
			"version": terms.Version, "item_count": len(items),
		})
		return ActiveTermsView{Terms: terms, Items: items}, err
	})
}
