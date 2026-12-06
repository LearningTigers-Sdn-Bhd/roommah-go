package core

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
	var supportSessionID *int64
	if session := CurrentSupportSession(ctx); session != nil {
		causerID = &session.AdminID
		supportSessionID = &session.ID
		if propertyID == nil {
			propertyID = &session.PropertyID
		}
	}

	var encoded *db.JSON[map[string]any]
	if len(props) > 0 {
		v := db.NewJSON(props)
		encoded = &v
	}

	entry := models.ActivityLog{
		PropertyID:       propertyID,
		CauserID:         causerID,
		SupportSessionID: supportSessionID,
		Event:            event,
		SubjectType:      subjectType,
		SubjectID:        subjectID,
		Properties:       encoded,
	}

	return model.Create(ctx, &entry)
}
