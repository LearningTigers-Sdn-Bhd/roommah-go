package onboarding

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrGoLiveNotReady        = errors.New("This property has unfinished setup. Complete the required steps before requesting or approving go-live.")
	ErrGoLiveNotPending      = errors.New("This request is no longer waiting for approval. Reload the review to see its current status.")
	ErrGoLiveUnavailable     = errors.New("A go-live request is only available during setup. Open Review to see the current status.")
	ErrGoLiveReviewForbidden = errors.New("A platform admin outside this property's owner team must review the request.")
	ErrGoLiveReasonRequired  = errors.New("Explain what the owner needs to change before resubmitting.")
	ErrGoLiveDateConflict    = errors.New("This property already has business activity. Resolve the existing business date before approving go-live.")
)

func RequestGoLive(ctx context.Context, prop *models.Property, actor *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", prop.ID)
		if err != nil {
			return err
		}
		if locked.Status != models.PropertyOnboarding && locked.Status != models.PropertyRejected {
			return ErrGoLiveUnavailable
		}
		if err := ensureGoLiveReadiness(ctx, &locked); err != nil {
			return err
		}

		review := models.GoLiveReview{PropertyID: locked.ID, SubmittedBy: actor.ID, SubmittedAt: date.Now(ctx)}
		if err := model.Create(ctx, &review); err != nil {
			return err
		}
		if err := changeGoLiveStatus(ctx, &locked, actor, &review, models.PropertyPendingApproval, "go_live.requested"); err != nil {
			return err
		}
		return queueGoLiveRequestMail(ctx, &locked)
	})
}

func WithdrawGoLive(ctx context.Context, prop *models.Property, actor *models.User, reviewID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", prop.ID)
		if err != nil {
			return err
		}
		review, err := pendingGoLiveReview(ctx, &locked, reviewID)
		if err != nil {
			return err
		}
		if err := finishGoLiveReview(ctx, &review, actor, models.GoLiveWithdrawn); err != nil {
			return err
		}
		return changeGoLiveStatus(ctx, &locked, actor, &review, models.PropertyOnboarding, "go_live.withdrawn")
	})
}

func ReviewGoLive(ctx context.Context, code string, actor *models.User, reviewID int64, decision models.GoLiveDecision, reason string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		prop, err := db.SelectOne[models.Property](ctx, "select * from properties where code = ? for update", code)
		if err != nil {
			return err
		}
		review, err := pendingGoLiveReview(ctx, &prop, reviewID)
		if err != nil {
			return err
		}
		if err := authorizeGoLiveReview(ctx, &prop, &review, actor); err != nil {
			return err
		}

		target, event := models.PropertyRejected, "go_live.rejected"
		switch decision {
		case models.GoLiveApproved:
			if err := approveGoLive(ctx, &prop, &review); err != nil {
				return err
			}
			target, event = models.PropertyLive, "go_live.approved"
		case models.GoLiveRejected:
			if strings.TrimSpace(reason) == "" {
				return ErrGoLiveReasonRequired
			}
			review.Reason = new(strings.TrimSpace(reason))
		default:
			return ErrGoLiveUnavailable
		}
		if err := finishGoLiveReview(ctx, &review, actor, decision); err != nil {
			return err
		}
		if err := changeGoLiveStatus(ctx, &prop, actor, &review, target, event); err != nil {
			return err
		}
		return queueGoLiveDecisionMail(ctx, &prop, &review)
	})
}

func LatestGoLiveReview(ctx context.Context, propertyID int64) (*models.GoLiveReview, error) {
	review, err := model.Query[models.GoLiveReview]().WhereEq("property_id", propertyID).OrderByDesc("id").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &review, err
}

func pendingGoLiveReview(ctx context.Context, prop *models.Property, reviewID int64) (models.GoLiveReview, error) {
	review, err := model.Query[models.GoLiveReview]().WhereEq("id", reviewID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return models.GoLiveReview{}, err
	}
	if prop.Status != models.PropertyPendingApproval || review.Decision != nil {
		return models.GoLiveReview{}, ErrGoLiveNotPending
	}
	return review, nil
}

func ensureGoLiveReadiness(ctx context.Context, prop *models.Property) error {
	progress, err := OnboardingProgress(ctx, prop)
	if err == nil && progress.Percent != 100 {
		return ErrGoLiveNotReady
	}
	return err
}

func authorizeGoLiveReview(ctx context.Context, prop *models.Property, review *models.GoLiveReview, actor *models.User) error {
	if actor == nil || !actor.IsAdmin || !actor.IsActive() || actor.ID == review.SubmittedBy {
		return ErrGoLiveReviewForbidden
	}
	isOwner, err := db.SelectOne[bool](ctx, `select exists(
		select 1 from property_memberships m join roles r on r.id = m.role_id and r.property_id = m.property_id
		where m.user_id = ? and m.property_id = ? and m.deactivated_at is null and r.default_role = 'owner'
	)`, actor.ID, prop.ID)
	if isOwner {
		return ErrGoLiveReviewForbidden
	}
	return err
}

func finishGoLiveReview(ctx context.Context, review *models.GoLiveReview, actor *models.User, decision models.GoLiveDecision) error {
	review.Decision = &decision
	review.DecidedAt = new(date.Now(ctx))
	review.DecidedBy = new(actor.ID)
	return model.Save(ctx, review)
}

func changeGoLiveStatus(ctx context.Context, prop *models.Property, actor *models.User, review *models.GoLiveReview, target models.PropertyStatus, event string) error {
	previous := prop.Status
	prop.Status = target
	if err := model.Save(ctx, prop); err != nil {
		return err
	}
	if err := recordOnboardingActivity(ctx, prop.ID); err != nil {
		return err
	}
	return core.LogActivity(ctx, new(prop.ID), actor, event, "go_live_review", review.ID, map[string]any{
		"from": previous, "to": target, "opening_date": review.OpeningDate,
	})
}
