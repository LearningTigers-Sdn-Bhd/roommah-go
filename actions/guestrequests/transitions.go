package guestrequests

import (
	"context"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

func Transition(ctx context.Context, p *models.Property, actor *models.User, id int64, next models.GuestRequestStatus, note *string) error {
	note = core.TrimOptional(note)
	if note != nil && utf8.RuneCountInString(*note) > 500 {
		return ErrNoteTooLong
	}
	if next == models.GuestRequestCancelled && note == nil {
		return ErrReason
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		g, err := lockRequest(ctx, p.ID, id)
		if err != nil {
			return err
		}
		if g.Status == next {
			return nil
		}
		if !g.Status.CanTransitionTo(next) {
			return ErrTransition
		}
		previous := g.Status
		action, err := applyTransition(ctx, p, actor, &g, next, note)
		if err != nil {
			return err
		}
		if err := model.Save(ctx, &g); err != nil {
			return err
		}
		return log(ctx, p, actor, g, action, map[string]any{"from": previous, "to": next, "note": note})
	})
}

func applyTransition(ctx context.Context, p *models.Property, actor *models.User, g *models.GuestRequest, next models.GuestRequestStatus, note *string) (string, error) {
	previous := g.Status
	g.Status = next
	switch next {
	case models.GuestRequestInProgress:
		return "started", nil
	case models.GuestRequestResolved:
		if err := ledger.EnsureBusinessDateOpen(ctx, p.ID, p.BusinessDate); err != nil {
			return "", err
		}
		g.ResolvedAt = new(date.Now(ctx))
		g.ResolvedBusinessDate = new(p.BusinessDate)
		g.ResolvedBy = new(actor.ID)
		g.ResolutionNote = note
		return "resolved", nil
	case models.GuestRequestCancelled:
		g.ResolutionNote = note
		return "cancelled", nil
	case models.GuestRequestOpen:
		if previous == models.GuestRequestResolved {
			if g.ResolvedBusinessDate == nil || *g.ResolvedBusinessDate != p.BusinessDate {
				return "", ErrResolutionClosed
			}
			if err := ledger.EnsureBusinessDateOpen(ctx, p.ID, p.BusinessDate); err != nil {
				return "", err
			}
		}
		g.ResolvedAt, g.ResolvedBusinessDate, g.ResolvedBy, g.ResolutionNote = nil, nil, nil, nil
		return "reopened", nil
	}
	return "", ErrTransition
}

func Assign(ctx context.Context, p *models.Property, actor *models.User, id int64, assignee *int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		g, err := lockRequest(ctx, p.ID, id)
		if err != nil {
			return err
		}
		if !g.Status.Active() {
			return ErrTransition
		}
		if assignee == nil && g.AssignedTo == nil || assignee != nil && g.AssignedTo != nil && *assignee == *g.AssignedTo {
			return nil
		}
		recipients, err := assignmentRecipient(ctx, p.ID, assignee)
		if err != nil {
			return err
		}
		old := g.AssignedTo
		g.AssignedTo = assignee
		if err := model.Save(ctx, &g); err != nil {
			return err
		}
		if err := log(ctx, p, actor, g, "assigned", map[string]any{"previous_assignee": old, "assigned_to": assignee}); err != nil {
			return err
		}
		if assignee == nil || actor.ID == *assignee {
			return nil
		}
		return db.AfterCommit(ctx, func(ctx context.Context) error {
			return notify(ctx, p, actor, g, recipients, models.NotifGuestRequestAssigned)
		})
	})
}

func assignmentRecipient(ctx context.Context, propertyID int64, id *int64) ([]models.User, error) {
	if id == nil {
		return nil, nil
	}
	staff, err := core.ActiveStaffWithPermission(ctx, propertyID, models.PermGuestRequestsResolve, nil)
	if err != nil {
		return nil, err
	}
	for _, u := range staff {
		if u.ID == *id {
			return []models.User{u}, nil
		}
	}
	return nil, ErrAssignee
}

func lockRequest(ctx context.Context, propertyID, id int64) (models.GuestRequest, error) {
	return db.SelectOne[models.GuestRequest](ctx, "select * from guest_requests where property_id=? and id=? for update", propertyID, id)
}
