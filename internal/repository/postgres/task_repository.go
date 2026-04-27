package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (
			template_id,
			title,
			description,
			status,
			scheduled_for,
			recurrence_type,
			recurrence_every_n_days,
			recurrence_day_of_month,
			recurrence_dates,
			recurrence_parity,
			recurrence_start_date,
			created_at,
			updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING
			id,
			template_id,
			title,
			description,
			status,
			scheduled_for,
			recurrence_type,
			recurrence_every_n_days,
			recurrence_day_of_month,
			recurrence_dates,
			recurrence_parity,
			recurrence_start_date,
			created_at,
			updated_at
	`

	var (
		recType any
		everyN  any
		dayOfM  any
		dates   any
		parity  any
		start   any
	)
	if task.Recurrence != nil {
		recType = string(task.Recurrence.Type)
		if task.Recurrence.EveryNDays != 0 {
			everyN = task.Recurrence.EveryNDays
		}
		if task.Recurrence.DayOfMonth != 0 {
			dayOfM = task.Recurrence.DayOfMonth
		}
		if len(task.Recurrence.Dates) > 0 {
			dates = task.Recurrence.Dates
		}
		if task.Recurrence.Parity != "" {
			parity = string(task.Recurrence.Parity)
		}
		if !task.Recurrence.StartDate.IsZero() {
			start = task.Recurrence.StartDate
		}
	}

	row := r.pool.QueryRow(
		ctx,
		query,
		task.TemplateID,
		task.Title,
		task.Description,
		task.Status,
		task.ScheduledFor,
		recType,
		everyN,
		dayOfM,
		dates,
		parity,
		start,
		task.CreatedAt,
		task.UpdatedAt,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) CreateOccurrence(ctx context.Context, task *taskdomain.Task) error {
	const query = `
		INSERT INTO tasks (
			template_id,
			title,
			description,
			status,
			scheduled_for,
			created_at,
			updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (template_id, scheduled_for) DO NOTHING
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		task.TemplateID,
		task.Title,
		task.Description,
		task.Status,
		task.ScheduledFor,
		task.CreatedAt,
		task.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT
			id,
			template_id,
			title,
			description,
			status,
			scheduled_for,
			recurrence_type,
			recurrence_every_n_days,
			recurrence_day_of_month,
			recurrence_dates,
			recurrence_parity,
			recurrence_start_date,
			created_at,
			updated_at
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET
			title = $1,
			description = $2,
			status = $3,
			scheduled_for = $4,
			recurrence_type = $5,
			recurrence_every_n_days = $6,
			recurrence_day_of_month = $7,
			recurrence_dates = $8,
			recurrence_parity = $9,
			recurrence_start_date = $10,
			updated_at = $11
		WHERE id = $12
		RETURNING
			id,
			template_id,
			title,
			description,
			status,
			scheduled_for,
			recurrence_type,
			recurrence_every_n_days,
			recurrence_day_of_month,
			recurrence_dates,
			recurrence_parity,
			recurrence_start_date,
			created_at,
			updated_at
	`

	var (
		recType any
		everyN  any
		dayOfM  any
		dates   any
		parity  any
		start   any
	)
	if task.Recurrence != nil {
		recType = string(task.Recurrence.Type)
		if task.Recurrence.EveryNDays != 0 {
			everyN = task.Recurrence.EveryNDays
		}
		if task.Recurrence.DayOfMonth != 0 {
			dayOfM = task.Recurrence.DayOfMonth
		}
		if len(task.Recurrence.Dates) > 0 {
			dates = task.Recurrence.Dates
		}
		if task.Recurrence.Parity != "" {
			parity = string(task.Recurrence.Parity)
		}
		if !task.Recurrence.StartDate.IsZero() {
			start = task.Recurrence.StartDate
		}
	}

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.ScheduledFor,
		recType,
		everyN,
		dayOfM,
		dates,
		parity,
		start,
		task.UpdatedAt,
		task.ID,
	)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) ListTemplates(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT
			id,
			template_id,
			title,
			description,
			status,
			scheduled_for,
			recurrence_type,
			recurrence_every_n_days,
			recurrence_day_of_month,
			recurrence_dates,
			recurrence_parity,
			recurrence_start_date,
			created_at,
			updated_at
		FROM tasks
		WHERE template_id IS NULL AND recurrence_type IS NOT NULL
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *Repository) DeleteOccurrencesFrom(ctx context.Context, templateID int64, from time.Time) error {
	const query = `
		DELETE FROM tasks
		WHERE template_id = $1 AND scheduled_for >= $2
	`
	_, err := r.pool.Exec(ctx, query, templateID, from)
	return err
}

func (r *Repository) List(ctx context.Context, filter taskusecase.ListFilter) ([]taskdomain.Task, error) {
	const query = `
		SELECT
			id,
			template_id,
			title,
			description,
			status,
			scheduled_for,
			recurrence_type,
			recurrence_every_n_days,
			recurrence_day_of_month,
			recurrence_dates,
			recurrence_parity,
			recurrence_start_date,
			created_at,
			updated_at
		FROM tasks
		WHERE
			-- hide templates from the list
			recurrence_type IS NULL
			AND (
				scheduled_for IS NULL
				OR (scheduled_for >= $1 AND scheduled_for <= $2)
			)
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query, filter.From, filter.To)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task            taskdomain.Task
		status          string
		templateID      *int64
		scheduledFor    *time.Time
		recType         *string
		everyN          *int
		dayOfM          *int
		recDates        []time.Time
		recParity       *string
		recStart        *time.Time
	)

	if err := scanner.Scan(
		&task.ID,
		&templateID,
		&task.Title,
		&task.Description,
		&status,
		&scheduledFor,
		&recType,
		&everyN,
		&dayOfM,
		&recDates,
		&recParity,
		&recStart,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.TemplateID = templateID
	task.ScheduledFor = scheduledFor
	if recType != nil {
		r := &taskdomain.Recurrence{
			Type: taskdomain.RecurrenceType(*recType),
		}
		if everyN != nil {
			r.EveryNDays = *everyN
		}
		if dayOfM != nil {
			r.DayOfMonth = *dayOfM
		}
		if len(recDates) > 0 {
			r.Dates = recDates
		}
		if recParity != nil {
			r.Parity = taskdomain.MonthParity(*recParity)
		}
		if recStart != nil {
			r.StartDate = *recStart
		}
		task.Recurrence = r
	}

	return &task, nil
}
