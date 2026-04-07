package postgres

import (
	"context"
	"encoding/json"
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
			title, description, status, scheduled_at, created_at, updated_at,
			is_template, source_task_id, recurrence_type, every_n_days, day_of_month, parity, start_date, end_date, specific_dates
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id, title, description, status, scheduled_at, created_at, updated_at,
			is_template, source_task_id, recurrence_type, every_n_days, day_of_month, parity, start_date, end_date, specific_dates
	`

	row := r.pool.QueryRow(ctx, query,
		task.Title,
		task.Description,
		task.Status,
		task.ScheduledAt,
		task.CreatedAt,
		task.UpdatedAt,
		task.IsTemplate,
		task.SourceTaskID,
		recurrenceTypeValue(task),
		recurrenceEveryNDays(task),
		recurrenceDayOfMonth(task),
		recurrenceParity(task),
		recurrenceStartDate(task),
		recurrenceEndDate(task),
		recurrenceSpecificDates(task),
	)
	return scanTask(row)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_at, created_at, updated_at,
			is_template, source_task_id, recurrence_type, every_n_days, day_of_month, parity, start_date, end_date, specific_dates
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
			scheduled_at = $4,
			updated_at = $5,
			is_template = $6,
			recurrence_type = $7,
			every_n_days = $8,
			day_of_month = $9,
			parity = $10,
			start_date = $11,
			end_date = $12,
			specific_dates = $13
		WHERE id = $14
		RETURNING id, title, description, status, scheduled_at, created_at, updated_at,
			is_template, source_task_id, recurrence_type, every_n_days, day_of_month, parity, start_date, end_date, specific_dates
	`

	row := r.pool.QueryRow(ctx, query,
		task.Title,
		task.Description,
		task.Status,
		task.ScheduledAt,
		task.UpdatedAt,
		task.IsTemplate,
		recurrenceTypeValue(task),
		recurrenceEveryNDays(task),
		recurrenceDayOfMonth(task),
		recurrenceParity(task),
		recurrenceStartDate(task),
		recurrenceEndDate(task),
		recurrenceSpecificDates(task),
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

func (r *Repository) DeleteFutureInstancesBySourceID(ctx context.Context, sourceTaskID int64, from time.Time) error {
	const query = `DELETE FROM tasks WHERE source_task_id = $1 AND scheduled_at >= $2`
	_, err := r.pool.Exec(ctx, query, sourceTaskID, from)
	return err
}

func (r *Repository) DeleteBySourceID(ctx context.Context, sourceTaskID int64) error {
	const query = `DELETE FROM tasks WHERE source_task_id = $1`
	_, err := r.pool.Exec(ctx, query, sourceTaskID)
	return err
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_at, created_at, updated_at,
			is_template, source_task_id, recurrence_type, every_n_days, day_of_month, parity, start_date, end_date, specific_dates
		FROM tasks
		ORDER BY is_template DESC, COALESCE(scheduled_at, created_at) DESC, id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []taskdomain.Task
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

type taskScanner interface{ Scan(dest ...any) error }

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task             taskdomain.Task
		status           string
		scheduledAt      *time.Time
		sourceTaskID     *int64
		recurrenceType   *string
		everyNDays       *int
		dayOfMonth       *int
		parity           *string
		startDate        *time.Time
		endDate          *time.Time
		specificDatesRaw []byte
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&scheduledAt,
		&task.CreatedAt,
		&task.UpdatedAt,
		&task.IsTemplate,
		&sourceTaskID,
		&recurrenceType,
		&everyNDays,
		&dayOfMonth,
		&parity,
		&startDate,
		&endDate,
		&specificDatesRaw,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.ScheduledAt = scheduledAt
	task.SourceTaskID = sourceTaskID

	if recurrenceType != nil {
		rec := &taskdomain.Recurrence{Type: taskdomain.RecurrenceType(*recurrenceType)}
		rec.EveryNDays = everyNDays
		rec.DayOfMonth = dayOfMonth
		if parity != nil {
			p := taskdomain.Parity(*parity)
			rec.Parity = &p
		}
		rec.StartDate = startDate
		rec.EndDate = endDate
		if len(specificDatesRaw) > 0 {
			_ = json.Unmarshal(specificDatesRaw, &rec.SpecificDates)
		}
		task.Recurrence = rec
	}

	return &task, nil
}

func recurrenceTypeValue(task *taskdomain.Task) any {
	if task.Recurrence == nil {
		return nil
	}
	return string(task.Recurrence.Type)
}
func recurrenceEveryNDays(task *taskdomain.Task) any {
	if task.Recurrence == nil {
		return nil
	}
	return task.Recurrence.EveryNDays
}
func recurrenceDayOfMonth(task *taskdomain.Task) any {
	if task.Recurrence == nil {
		return nil
	}
	return task.Recurrence.DayOfMonth
}
func recurrenceParity(task *taskdomain.Task) any {
	if task.Recurrence == nil || task.Recurrence.Parity == nil {
		return nil
	}
	p := string(*task.Recurrence.Parity)
	return p
}
func recurrenceStartDate(task *taskdomain.Task) any {
	if task.Recurrence == nil {
		return nil
	}
	return task.Recurrence.StartDate
}
func recurrenceEndDate(task *taskdomain.Task) any {
	if task.Recurrence == nil {
		return nil
	}
	return task.Recurrence.EndDate
}
func recurrenceSpecificDates(task *taskdomain.Task) any {
	if task.Recurrence == nil || len(task.Recurrence.SpecificDates) == 0 {
		return nil
	}
	b, _ := json.Marshal(task.Recurrence.SpecificDates)
	return b
}
