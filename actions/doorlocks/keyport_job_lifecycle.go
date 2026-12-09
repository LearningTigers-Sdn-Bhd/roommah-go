package doorlocks

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
	"app/services"
)

type KeyportJobResultInput struct {
	Status       models.KeyportJobStatus
	Serial       *string
	ErrorCode    *string
	ErrorMessage *string
	CardLockNo   *string
	CardCheckOut *string
	CardFlags    *int
}

func ClaimKeyportJob(ctx context.Context, device *models.KeyportDevice) (*models.KeyportJob, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.KeyportJob, error) {
		now := date.Now(ctx)
		job, err := db.SelectOne[models.KeyportJob](ctx, `
			select * from keyport_jobs
			where property_id = ? and status = 'pending' and expires_at > ?
			  and (device_id is null or device_id = ?)
			order by id asc
			limit 1
			for update skip locked
		`, device.PropertyID, now, device.ID)
		if db.IsNotFound(err) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		lease := now.Add(time.Duration(services.From(ctx).KeyportLeaseSeconds) * time.Second)
		job.Status = models.KeyportJobClaimed
		job.DeviceID = new(device.ID)
		job.ClaimedAt = &now
		job.LeaseUntil = &lease
		if err := model.Save(ctx, &job); err != nil {
			return nil, err
		}
		return &job, nil
	})
}

func ReportKeyportJobResult(ctx context.Context, device *models.KeyportDevice, publicID string, input KeyportJobResultInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		job, err := model.Query[models.KeyportJob]().
			WhereEq("property_id", device.PropertyID).WhereEq("device_id", device.ID).
			WhereEq("public_id", publicID).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return KeyportAPIErrorValue{Code: models.KeyportErrJobNotFound}
		}
		if err != nil {
			return err
		}
		serial := core.TrimOptional(input.Serial)
		errCode := core.TrimOptional(input.ErrorCode)
		if job.Status.IsFinished() {
			if job.Status == input.Status && ptrEqual(job.Serial, serial) && ptrEqual(job.ErrorCode, errCode) {
				return nil
			}
			return KeyportAPIErrorValue{Code: models.KeyportErrJobAlreadyFinished}
		}
		if !job.Status.CanTransitionTo(input.Status) {
			return KeyportAPIErrorValue{Code: models.KeyportErrJobAlreadyFinished}
		}
		now := date.Now(ctx)
		job.Status = input.Status
		job.Serial = serial
		job.ErrorCode = errCode
		job.ErrorMessage = core.TrimOptional(input.ErrorMessage)
		job.ResultCardLockNo = core.TrimOptional(input.CardLockNo)
		job.ResultCardCheckOut = core.TrimOptional(input.CardCheckOut)
		job.ResultCardFlags = input.CardFlags
		job.FinishedAt = &now
		return model.Save(ctx, &job)
	})
}

func CancelKeyportJob(ctx context.Context, prop *models.Property, actor *models.User, jobID int64, stayID *int64) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		q := model.Query[models.KeyportJob]().WhereEq("id", jobID).WhereEq("property_id", prop.ID).LockForUpdate()
		if stayID != nil {
			q = q.WhereEq("stay_id", *stayID)
		}
		job, err := q.First(ctx)
		if err != nil {
			return false, err
		}
		if job.Status != models.KeyportJobPending {
			return false, nil
		}
		now := date.Now(ctx)
		job.Status = models.KeyportJobCancelled
		job.FinishedAt = &now
		if err := model.Save(ctx, &job); err != nil {
			return false, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "door-locks.keyport-job-cancelled", "keyport_job", job.ID, nil)
		return err == nil, err
	})
}

func SweepKeyportJobs(ctx context.Context, propertyID int64) error {
	now := date.Now(ctx)
	if _, err := db.Exec(ctx, `
		update keyport_jobs set status = 'expired', error_code = 'job_expired', finished_at = ?, updated_at = ?
		where property_id = ? and status = 'pending' and expires_at <= ?
	`, now, now, propertyID, now); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `
		update keyport_jobs set status = 'uncertain', error_code = 'lease_expired', finished_at = ?, updated_at = ?
		where property_id = ? and status = 'claimed' and lease_until <= ? and type <> 'guest_card.read'
	`, now, now, propertyID, now); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `
		update keyport_jobs set status = 'failed', error_code = 'lease_expired', finished_at = ?, updated_at = ?
		where property_id = ? and status = 'claimed' and lease_until <= ? and type = 'guest_card.read'
	`, now, now, propertyID, now)
	return err
}

func SweepAllKeyportJobs(ctx context.Context) (int64, error) {
	now := date.Now(ctx)
	var total int64
	for _, stmt := range []string{
		`update keyport_jobs set status = 'expired', error_code = 'job_expired', finished_at = ?, updated_at = ? where status = 'pending' and expires_at <= ?`,
		`update keyport_jobs set status = 'uncertain', error_code = 'lease_expired', finished_at = ?, updated_at = ? where status = 'claimed' and lease_until <= ? and type <> 'guest_card.read'`,
		`update keyport_jobs set status = 'failed', error_code = 'lease_expired', finished_at = ?, updated_at = ? where status = 'claimed' and lease_until <= ? and type = 'guest_card.read'`,
	} {
		res, err := db.Exec(ctx, stmt, now, now, now)
		if err != nil {
			return total, err
		}
		if n, rErr := res.RowsAffected(); rErr == nil {
			total += n
		}
	}
	return total, nil
}

func ptrEqual(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
