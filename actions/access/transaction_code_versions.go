package access

import (
	"context"
	"errors"
	"regexp"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrTransactionCodeFormat = errors.New("use up to 20 letters, digits or underscores for the code")
	transactionCodePattern   = regexp.MustCompile(`^[A-Z0-9_]{1,20}$`)
)

func lockTransactionCode(ctx context.Context, propertyID, codeID int64) (models.TransactionCode, error) {
	return model.Query[models.TransactionCode]().WhereEq("property_id", propertyID).WhereEq("id", codeID).LockForUpdate().First(ctx)
}

func updateCodeWithVersion(ctx context.Context, actor *models.User, code *models.TransactionCode, newCode, newName string, active bool) error {
	if newCode != code.Code && !transactionCodePattern.MatchString(newCode) {
		return ErrTransactionCodeFormat
	}
	if newCode != code.Code || newName != code.Name {
		if err := recordCodeVersion(ctx, actor, *code, newCode, newName); err != nil {
			return err
		}
		code.Code, code.Name = newCode, newName
	}
	code.Active = active
	if err := model.Save(ctx, code); db.IsUniqueViolation(err) {
		return ErrDuplicateCode
	} else {
		return err
	}
}

func recordCodeVersion(ctx context.Context, actor *models.User, previous models.TransactionCode, code, name string) error {
	prop, err := model.Find[models.Property](ctx, previous.PropertyID)
	if err != nil {
		return err
	}
	loc := core.PropertyLocation(ctx, previous.PropertyID)
	effective := prop.BusinessDate
	if !prop.AllowsGatewaySettlement() || effective.IsZero() {
		effective = date.TodayIn(ctx, loc)
	}
	created := date.Of(previous.CreatedAt.In(loc))
	if !previous.CreatedAt.IsZero() && created.Before(effective) {
		_, err := db.Exec(ctx, `insert into transaction_code_versions (transaction_code_id, code, name, effective_from)
			select ?, ?, ?, ?::date where not exists (select 1 from transaction_code_versions where transaction_code_id = ?)`,
			previous.ID, previous.Code, previous.Name, created, previous.ID)
		if err != nil {
			return err
		}
	}
	var changedBy *int64
	if actor != nil {
		changedBy = &actor.ID
	}
	_, err = db.Exec(ctx, `insert into transaction_code_versions (transaction_code_id, code, name, effective_from, changed_by)
		values (?, ?, ?, ?, ?) on conflict (transaction_code_id, effective_from)
		do update set code = excluded.code, name = excluded.name, changed_by = excluded.changed_by`,
		previous.ID, code, name, effective, changedBy)
	return err
}

type TransactionCodeHistoryRow struct {
	TransactionCodeID int64      `json:"-"`
	Code              string     `json:"code"`
	Name              string     `json:"name"`
	EffectiveFrom     *date.Date `json:"effective_from"`
	RecordedOn        date.Date  `json:"recorded_on"`
	ChangedBy         *string    `json:"changed_by"`
}

func TransactionCodeHistory(ctx context.Context, propertyID int64) (map[int64][]TransactionCodeHistoryRow, error) {
	rows, err := db.Select[TransactionCodeHistoryRow](ctx, `
		select v.transaction_code_id, v.code, v.name, v.effective_from, v.created_at::date recorded_on, u.name changed_by
		from transaction_code_versions v join transaction_codes c on c.id = v.transaction_code_id and c.property_id = ?
		left join users u on u.id = v.changed_by
		order by v.effective_from desc nulls last, v.created_at desc, v.id desc`, propertyID)
	if err != nil {
		return nil, err
	}
	byCode := make(map[int64][]TransactionCodeHistoryRow)
	for _, row := range rows {
		byCode[row.TransactionCodeID] = append(byCode[row.TransactionCodeID], row)
	}
	return byCode, nil
}
