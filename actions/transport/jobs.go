package transport

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

type JobInput struct {
	Date      date.Date         `json:"date"`
	JobType   models.RunJobType `json:"job_type"`
	LeavesAt  string            `json:"leaves_at"`
	VehicleID *int64            `json:"vehicle_id"`
	Crew      CrewPick          `json:"crew"`
	Note      *string           `json:"note"`
}

// SaveJob adds (id 0) or changes a boat or van job: a vehicle and crew out without guests.
func SaveJob(ctx context.Context, prop *models.Property, actor *models.User, mode models.TransportMode, id int64, input JobInput) (models.TransportRun, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.TransportRun, error) {
		job := models.TransportRun{PropertyID: prop.ID, Mode: mode, Kind: models.RunJob}
		var current []int64
		if id > 0 {
			found, err := lockJob(ctx, prop, id)
			if err != nil {
				return job, err
			}
			if mode.Valid() && mode != found.Mode {
				return job, ErrNotFound
			}
			if found.DoneAt != nil {
				return job, refuse("job_done", "job_type", "This job is done. Untick it first.")
			}
			job, current = found, crewOf(ctx, found.ID)
		} else if err := requireMode(ctx, prop, mode); err != nil {
			return job, err
		}
		if err := lockDispatch(ctx, prop.ID, job.Mode); err != nil {
			return job, err
		}
		if err := checkJobInput(ctx, prop, job, input, current); err != nil {
			return job, err
		}
		note, _ := trimmed(input.Note, 500)
		leaves, _ := clock(&input.LeavesAt)
		job.Date, job.JobType, job.LeavesAt, job.VehicleID, job.Note = input.Date, &input.JobType, leaves, input.VehicleID, note
		if err := saveUnique(ctx, &job, id == 0, "job_type", "This job already exists."); err != nil {
			return job, err
		}
		if err := syncCrew(ctx, prop.ID, "transport_run_crew", "run_id", job.ID, input.Crew); err != nil {
			return job, err
		}
		return job, core.LogActivity(ctx, &prop.ID, actor, jobSubject(job.Mode)+".saved", jobSubject(job.Mode), job.ID, map[string]any{
			"date": job.Date.String(), "job_type": input.JobType, "leaves_at": input.LeavesAt,
		})
	})
}

func checkJobInput(ctx context.Context, prop *models.Property, job models.TransportRun, input JobInput, current []int64) error {
	if err := openDate(prop, job.Date); job.ID != 0 && err != nil {
		return err
	}
	if err := openDate(prop, input.Date); err != nil {
		return err
	}
	if !input.JobType.Valid() {
		return refuse("job_type", "job_type", "Pick a job.")
	}
	if note, ok := trimmed(input.Note, 500); !ok || (input.JobType.NeedsNote() && note == nil) {
		return refuse("note_required", "note", "Say what the job is, in at most 500 characters.")
	}
	if at, ok := clock(&input.LeavesAt); at == nil || !ok {
		return refuse("leaves_at", "leaves_at", "Enter Leaves as HH:MM.")
	}
	if ok, err := vehicleFits(ctx, prop.ID, job.Mode, input.VehicleID, job.VehicleID); err != nil || !ok {
		return orRefuse(err, "boat_unavailable", "vehicle_id", "Pick an available vehicle.")
	}
	if job.Mode == models.TransportRoad && len(input.Crew.AssistantIDs) > 0 {
		return refuse("driver", "in_charge_id", "A van job uses one driver.")
	}
	return checkCrew(ctx, prop.ID, input.Crew, current)
}

func lockJob(ctx context.Context, prop *models.Property, id int64) (models.TransportRun, error) {
	job, err := db.SelectOne[models.TransportRun](ctx, "select * from transport_runs where property_id = ? and id = ? and kind = 'job' for update", prop.ID, id)
	if db.IsNotFound(err) {
		return job, ErrNotFound
	}
	if err != nil {
		return job, err
	}
	return job, requireMode(ctx, prop, job.Mode)
}

func crewOf(ctx context.Context, runID int64) []int64 {
	ids, _ := db.Select[int64](ctx, "select crew_id from transport_run_crew where run_id = ?", runID)
	return ids
}

func jobSubject(mode models.TransportMode) string {
	if mode == models.TransportBoat {
		return "boat_job"
	}
	return "van_job"
}

// DeleteJob deletes a job that is not done.
func DeleteJob(ctx context.Context, prop *models.Property, actor *models.User, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		job, err := lockJob(ctx, prop, id)
		if err != nil {
			return err
		}
		if job.DoneAt != nil {
			return refuse("job_done", "job", "This job is done. Untick it first.")
		}
		if job.Date.Before(prop.BusinessDate) {
			return refuse("date_closed", "job", "Past dates are read only.")
		}
		if _, err := db.Exec(ctx, "delete from transport_runs where id = ?", job.ID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, jobSubject(job.Mode)+".deleted", jobSubject(job.Mode), job.ID, map[string]any{"date": job.Date.String()})
	})
}

// SetJobDone ticks or unticks a job. It works on past dates too.
func SetJobDone(ctx context.Context, prop *models.Property, actor *models.User, id int64, done bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		job, err := lockJob(ctx, prop, id)
		if err != nil || (job.DoneAt != nil) == done {
			return err
		}
		event := ".undone"
		job.DoneAt, job.DoneBy = nil, nil
		if done {
			now := date.Now(ctx)
			job.DoneAt, job.DoneBy, event = &now, actorID(actor), ".done"
		}
		if err := model.Save(ctx, &job); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, jobSubject(job.Mode)+event, jobSubject(job.Mode), job.ID, nil)
	})
}

func actorID(actor *models.User) *int64 {
	if actor == nil {
		return nil
	}
	return &actor.ID
}
