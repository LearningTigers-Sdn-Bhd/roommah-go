package adminproperties

import (
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const pageSize = 25

var propertyCode = regexp.MustCompile(`^[A-Z]{2}[0-9]{4,}$`)

// sortColumns lists the only ORDER BY expressions a request can pick.
var sortColumns = map[string]string{"code": "code", "name": "lower(name)", "created": "created_at"}

type directoryFilters struct {
	Search  string `json:"search"`
	Status  string `json:"status"`
	Type    string `json:"type"`
	Partner string `json:"partner"`
	Sort    string `json:"sort"`
	Dir     string `json:"dir"`
	Page    int    `json:"page"`
}

func parseFilters(r *web.Request) directoryFilters {
	params := r.URL.Query()
	page, _ := strconv.Atoi(params.Get("page"))
	f := directoryFilters{
		Search: strings.TrimSpace(params.Get("search")),
		Status: params.Get("status"), Type: params.Get("type"), Partner: params.Get("partner"),
		Sort: params.Get("sort"), Dir: params.Get("dir"), Page: max(1, min(page, 100000)),
	}
	if _, ok := sortColumns[f.Sort]; !ok {
		f.Sort = "created"
	}
	if f.Dir != "asc" {
		f.Dir = "desc"
	}
	return f
}

func (f directoryFilters) query() *model.Builder[models.Property] {
	query := model.Query[models.Property]()
	if code := strings.ToUpper(f.Search); propertyCode.MatchString(code) {
		query = query.WhereEq("code", code)
	} else if f.Search != "" {
		needle := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(f.Search) + "%"
		query = query.WhereRaw("(name ilike ? or city ilike ?)", needle, needle)
	}
	if f.Status != "" {
		query = query.WhereEq("status", f.Status)
	}
	if f.Type != "" {
		query = query.WhereEq("property_type", f.Type)
	}
	if f.Partner == "direct" {
		query = query.WhereNull("partner_id")
	} else if f.Partner != "" {
		id, _ := strconv.ParseInt(f.Partner, 10, 64)
		query = query.WhereEq("partner_id", id)
	}
	return query
}

// directory returns one page of properties and how many match all the filters.
func directory(r *web.Request) ([]models.Property, directoryFilters, int, error) {
	filters := parseFilters(r)
	total, err := filters.query().Count(r)
	if err != nil {
		return nil, filters, 0, err
	}
	rows, err := filters.query().
		OrderByRaw(sortColumns[filters.Sort] + " " + filters.Dir + ", id " + filters.Dir).
		Limit(pageSize).Offset((filters.Page - 1) * pageSize).Get(r)
	return rows, filters, total, err
}
