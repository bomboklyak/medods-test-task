package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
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
			title, description, status, is_recurring, recurrence_type, recurrence_interval_days,
			recurrence_day_of_month, recurrence_specific_dates, recurrence_anchor_date,
			template_id, scheduled_for, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULL, NULL, $10, $11)
		RETURNING id, title, description, status, is_recurring, recurrence_type, recurrence_interval_days,
			recurrence_day_of_month, recurrence_specific_dates, recurrence_anchor_date,
			template_id, scheduled_for, created_at, updated_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.IsRecurring,
		task.Recurrence.Type,
		nullableInt(task.Recurrence.IntervalDays),
		nullableInt(task.Recurrence.DayOfMonth),
		normalizeDateArray(task.Recurrence.SpecificDates),
		nullableDate(task.Recurrence.AnchorDate),
		task.CreatedAt,
		task.UpdatedAt,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) CreateGeneratedFromTemplate(ctx context.Context, template *taskdomain.Task, date time.Time) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (
			title, description, status, is_recurring, recurrence_type, recurrence_interval_days,
			recurrence_day_of_month, recurrence_specific_dates, recurrence_anchor_date,
			template_id, scheduled_for, created_at, updated_at
		)
		VALUES ($1, $2, 'new', false, 'none', NULL, NULL, NULL, NULL, $3, $4, $5, $5)
		ON CONFLICT (template_id, scheduled_for) DO NOTHING
		RETURNING id, title, description, status, is_recurring, recurrence_type, recurrence_interval_days,
			recurrence_day_of_month, recurrence_specific_dates, recurrence_anchor_date,
			template_id, scheduled_for, created_at, updated_at
	`

	now := time.Now().UTC()
	day := beginningOfDayUTC(date)
	row := r.pool.QueryRow(ctx, query, template.Title, template.Description, template.ID, day, now)
	generated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return generated, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, is_recurring, recurrence_type, recurrence_interval_days,
			recurrence_day_of_month, recurrence_specific_dates, recurrence_anchor_date,
			template_id, scheduled_for, created_at, updated_at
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
		SET title = $1,
			description = $2,
			status = $3,
			is_recurring = $4,
			recurrence_type = $5,
			recurrence_interval_days = $6,
			recurrence_day_of_month = $7,
			recurrence_specific_dates = $8,
			recurrence_anchor_date = $9,
			updated_at = $10
		WHERE id = $11
		RETURNING id, title, description, status, is_recurring, recurrence_type, recurrence_interval_days,
			recurrence_day_of_month, recurrence_specific_dates, recurrence_anchor_date,
			template_id, scheduled_for, created_at, updated_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.IsRecurring,
		task.Recurrence.Type,
		nullableInt(task.Recurrence.IntervalDays),
		nullableInt(task.Recurrence.DayOfMonth),
		normalizeDateArray(task.Recurrence.SpecificDates),
		nullableDate(task.Recurrence.AnchorDate),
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

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, is_recurring, recurrence_type, recurrence_interval_days,
			recurrence_day_of_month, recurrence_specific_dates, recurrence_anchor_date,
			template_id, scheduled_for, created_at, updated_at
		FROM tasks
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

func (r *Repository) ListRecurringTemplates(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, is_recurring, recurrence_type, recurrence_interval_days,
			recurrence_day_of_month, recurrence_specific_dates, recurrence_anchor_date,
			template_id, scheduled_for, created_at, updated_at
		FROM tasks
		WHERE is_recurring = true AND template_id IS NULL
		ORDER BY id ASC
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

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task              taskdomain.Task
		status            string
		recurrenceType    string
		recurrenceIntDays *int
		recurrenceDay     *int
		specificDates     []time.Time
		recurrenceAnchor  *time.Time
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&task.IsRecurring,
		&recurrenceType,
		&recurrenceIntDays,
		&recurrenceDay,
		&specificDates,
		&recurrenceAnchor,
		&task.TemplateID,
		&task.ScheduledFor,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.Recurrence.Type = taskdomain.RecurrenceType(recurrenceType)
	if recurrenceIntDays != nil {
		task.Recurrence.IntervalDays = *recurrenceIntDays
	}
	if recurrenceDay != nil {
		task.Recurrence.DayOfMonth = *recurrenceDay
	}
	if recurrenceAnchor != nil {
		anchor := beginningOfDayUTC(*recurrenceAnchor)
		task.Recurrence.AnchorDate = &anchor
	}
	if len(specificDates) > 0 {
		task.Recurrence.SpecificDates = normalizeDateArray(specificDates)
	}

	return &task, nil
}

func nullableInt(value int) any {
	if value <= 0 {
		return nil
	}
	return value
}

func nullableDate(value *time.Time) any {
	if value == nil {
		return nil
	}
	day := beginningOfDayUTC(*value)
	return day
}

func normalizeDateArray(values []time.Time) []time.Time {
	if len(values) == 0 {
		return nil
	}

	normalized := make([]time.Time, 0, len(values))
	for _, v := range values {
		normalized = append(normalized, beginningOfDayUTC(v))
	}

	return normalized
}

func beginningOfDayUTC(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}
