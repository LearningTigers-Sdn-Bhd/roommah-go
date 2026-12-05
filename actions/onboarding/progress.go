package onboarding

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

type OnboardingStepView struct {
	Key          models.OnboardingStep `json:"key"`
	Title        string                `json:"title"`
	Description  string                `json:"description"`
	SettingsPath string                `json:"settings_path,omitempty"`
	Required     bool                  `json:"required"`
	Ready        bool                  `json:"ready"`
	Complete     bool                  `json:"complete"`
	Skipped      bool                  `json:"skipped"`
	Locked       bool                  `json:"locked"`
}

type OnboardingProgressView struct {
	Steps   []OnboardingStepView  `json:"steps"`
	Next    models.OnboardingStep `json:"next"`
	Percent int                   `json:"percent"`
}

func (p OnboardingProgressView) Step(key models.OnboardingStep) (OnboardingStepView, bool) {
	for _, step := range p.Steps {
		if step.Key == key {
			return step, true
		}
	}
	return OnboardingStepView{}, false
}

func (p OnboardingProgressView) FirstRequiredStep() (models.OnboardingStep, string) {
	for _, step := range p.Steps {
		if step.Required && !step.Complete {
			return step.Key, step.Title
		}
	}
	return models.OnboardingReview, "Review"
}

func OnboardingProgress(ctx context.Context, prop *models.Property) (OnboardingProgressView, error) {
	checks, err := loadOnboardingReadiness(ctx, prop.ID)
	if err != nil {
		return OnboardingProgressView{}, err
	}
	persisted, err := db.Select[struct {
		Step    models.OnboardingStep
		Skipped bool
	}](ctx, "select step, skipped from property_onboarding_steps where property_id = ?", prop.ID)
	if err != nil {
		return OnboardingProgressView{}, err
	}
	skipped := make(map[models.OnboardingStep]bool, len(persisted))
	for _, row := range persisted {
		skipped[row.Step] = row.Skipped
	}

	progress := OnboardingProgressView{Next: models.OnboardingReview}
	complete := make(map[models.OnboardingStep]bool)
	var required, done int
	for _, step := range onboardingSteps(checks) {
		isSkipped, saved := skipped[step.Key]
		step.Skipped = saved && isSkipped
		step.Locked = onboardingStepLocked(step.Key, complete)
		step.Complete = saved && !isSkipped && step.Ready && !step.Locked
		complete[step.Key] = step.Complete
		progress.Steps = append(progress.Steps, step)
		if step.Required {
			required++
			if step.Complete {
				done++
			}
		}
		if progress.Next == models.OnboardingReview && !step.Locked && !step.Complete && !step.Skipped {
			progress.Next = step.Key
		}
	}
	progress.Percent = done * 100 / required
	return progress, nil
}

var (
	ErrOnboardingClosed         = errors.New("This property is no longer in setup. Open property settings to make changes.")
	ErrOnboardingStepMissing    = errors.New("onboarding step not found")
	ErrOnboardingStepLocked     = errors.New("Finish the earlier steps to unlock this step.")
	ErrOnboardingStepIncomplete = errors.New("Finish the settings for this step and return here to continue.")
	ErrOnboardingStepRequired   = errors.New("This step is required. Complete it before requesting approval.")
)

func SaveOnboardingStep(ctx context.Context, prop *models.Property, actor *models.User, key models.OnboardingStep, skip bool, channels []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", prop.ID)
		if err != nil {
			return err
		}
		if !locked.Status.IsSetup() {
			return ErrOnboardingClosed
		}
		progress, err := OnboardingProgress(ctx, &locked)
		if err != nil {
			return err
		}
		step, found := progress.Step(key)
		switch {
		case !found:
			return ErrOnboardingStepMissing
		case step.Locked:
			return ErrOnboardingStepLocked
		case skip && step.Required:
			return ErrOnboardingStepRequired
		case !skip && !step.Ready:
			return ErrOnboardingStepIncomplete
		}

		if key == models.OnboardingChannels {
			if err := saveOnboardingChannels(ctx, locked.ID, skip, channels); err != nil {
				return err
			}
		}
		_, err = db.Exec(ctx, `
			insert into property_onboarding_steps (property_id, step, skipped) values (?, ?, ?)
			on conflict (property_id, step) do update set skipped = excluded.skipped
		`, locked.ID, key, skip)
		if err != nil {
			return err
		}
		if err := recordOnboardingActivity(ctx, locked.ID); err != nil {
			return err
		}
		event := "onboarding.step_completed"
		if skip {
			event = "onboarding.step_skipped"
		}
		return core.LogActivity(ctx, new(locked.ID), actor, event, "property", locked.ID, map[string]any{"step": key})
	})
}

func recordOnboardingActivity(ctx context.Context, propertyID int64) error {
	_, err := db.Exec(ctx, "update properties set onboarding_last_activity_at = ?, onboarding_reminder_stage = 0 where id = ?",
		date.Now(ctx), propertyID)
	return err
}
