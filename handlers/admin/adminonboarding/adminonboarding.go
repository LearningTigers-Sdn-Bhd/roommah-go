package adminonboarding

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/onboarding"
	"app/models"
)

const pageSize = 25

type BoardQuery struct {
	Stage models.PropertyStatus `json:"stage"`
	Page  int                   `json:"page"`
}

var boardStages = []models.PropertyStatus{
	models.PropertyOnboarding, models.PropertyPendingApproval, models.PropertyRejected, models.PropertyLive, models.PropertySuspended,
}

type boardRow struct {
	Code         string       `json:"code"`
	Name         string       `json:"name"`
	Stage        models.Badge `json:"stage"`
	Step         string       `json:"step"`
	Progress     int          `json:"progress"`
	LastActivity time.Time    `json:"last_activity"`
	TimeZone     string       `json:"time_zone"`
	ReviewURL    string       `json:"review_url,omitempty"`
}

func Index(r *web.Request) *web.Response {
	filter, err := r.Query[BoardQuery]()
	if err != nil {
		return web.Fail(err)
	}
	if filter.Page < 0 || filter.Page > 1000000 {
		return web.Abort(http.StatusNotFound)
	}
	page := max(1, filter.Page)
	query := model.Query[models.Property]()
	if filter.Stage == "" {
		query = query.WhereIn("status", []models.PropertyStatus{models.PropertyOnboarding, models.PropertyPendingApproval, models.PropertyRejected})
	} else if !validBoardStage(filter.Stage) {
		return web.Abort(http.StatusNotFound)
	} else {
		query = query.WhereEq("status", filter.Stage)
		if !filter.Stage.IsSetup() {
			query = query.WhereNotNull("onboarding_started_at")
		}
	}
	properties, err := query.OrderByDesc("id").Limit(pageSize + 1).Offset((page - 1) * pageSize).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := boardRows(r, properties[:min(len(properties), pageSize)])
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Onboarding", inertia.Props{
		"rows": rows, "stages": stageOptions(), "stage": filter.Stage,
		"previousUrl": paginationURL(filter.Stage, page-1, page > 1),
		"nextUrl":     paginationURL(filter.Stage, page+1, len(properties) > pageSize),
	})
}

func boardRows(r *web.Request, properties []models.Property) ([]boardRow, error) {
	rows := make([]boardRow, 0, len(properties))
	for _, prop := range properties {
		location, err := onboarding.OnboardingPropertyLocation(r, prop.ID)
		if err != nil {
			return nil, err
		}
		row := boardRow{
			Code: prop.Code, Name: prop.Name, Stage: prop.Status.Badge(),
			LastActivity: onboarding.OnboardingLastActivity(prop), TimeZone: location.String(),
		}
		switch prop.Status {
		case models.PropertyLive:
			row.Progress, row.Step = 100, "Live"
		case models.PropertySuspended:
			row.Step = "Suspended"
		default:
			progress, err := onboarding.OnboardingProgress(r, &prop)
			if err != nil {
				return nil, err
			}
			row.Progress = progress.Percent
			_, row.Step = progress.FirstRequiredStep()
		}
		if prop.Status == models.PropertyPendingApproval {
			row.ReviewURL = "/admin/properties/" + prop.Code + "/go-live"
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func validBoardStage(stage models.PropertyStatus) bool {
	for _, allowed := range boardStages {
		if allowed == stage {
			return true
		}
	}
	return false
}

func stageOptions() []models.EnumOption {
	options := []models.EnumOption{{Value: "", Label: "In setup"}}
	for _, stage := range boardStages {
		options = append(options, models.EnumOption{Value: string(stage), Label: stage.Label()})
	}
	return options
}

func paginationURL(stage models.PropertyStatus, page int, include bool) string {
	if !include {
		return ""
	}
	return "/admin/onboarding?stage=" + string(stage) + "&page=" + strconv.Itoa(page)
}
