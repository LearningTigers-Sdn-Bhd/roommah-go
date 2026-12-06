package adminproperties

import (
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

var propertyCode = regexp.MustCompile(`^[A-Z]{2}[0-9]{4,}$`)

type directoryFilters struct {
	Search  string `json:"search"`
	Status  string `json:"status"`
	Type    string `json:"type"`
	Partner string `json:"partner"`
	Page    int    `json:"page"`
}

func directory(r *web.Request) ([]models.Property, directoryFilters, bool, error) {
	params := r.URL.Query()
	page, _ := strconv.Atoi(params.Get("page"))
	filters := directoryFilters{
		Search: strings.TrimSpace(params.Get("search")),
		Status: params.Get("status"), Type: params.Get("type"), Partner: params.Get("partner"), Page: max(1, min(page, 100000)),
	}
	query := model.Query[models.Property]().OrderByDesc("id")
	if code := strings.ToUpper(filters.Search); propertyCode.MatchString(code) {
		query = query.WhereEq("code", code)
	} else if filters.Search != "" {
		needle := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(filters.Search) + "%"
		query = query.WhereRaw("(name ilike ? or city ilike ?)", needle, needle)
	}
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.Type != "" {
		query = query.WhereEq("property_type", filters.Type)
	}
	if filters.Partner == "direct" {
		query = query.WhereNull("partner_id")
	} else if filters.Partner != "" {
		id, _ := strconv.ParseInt(filters.Partner, 10, 64)
		query = query.WhereEq("partner_id", id)
	}
	rows, err := query.Limit(26).Offset((filters.Page - 1) * 25).Get(r)
	return rows[:min(25, len(rows))], filters, len(rows) > 25, err
}
