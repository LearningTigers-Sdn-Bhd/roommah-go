package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func LogActivity(
	ctx context.Context,
	propertyID *int64,
	actor *models.User,
	event string,
	subjectType string,
	subjectID int64,
	props map[string]any,
) error {
	var causerID *int64
	if actor != nil {
		causerID = new(actor.ID)
	}

	var encoded *db.JSON[map[string]any]
	if len(props) > 0 {
		v := db.NewJSON(props)
		encoded = &v
	}

	entry := models.ActivityLog{
		PropertyID:  propertyID,
		CauserID:    causerID,
		Event:       event,
		SubjectType: subjectType,
		SubjectID:   subjectID,
		Properties:  encoded,
	}

	return model.Create(ctx, &entry)
}
