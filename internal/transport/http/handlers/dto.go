package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type recurrenceMutationDTO struct {
	Type          taskdomain.RecurrenceType `json:"type"`
	EveryNDays    *int                      `json:"every_n_days,omitempty"`
	DayOfMonth    *int                      `json:"day_of_month,omitempty"`
	Parity        *taskdomain.Parity        `json:"parity,omitempty"`
	StartDate     *string                   `json:"start_date,omitempty"`
	EndDate       *string                   `json:"end_date,omitempty"`
	SpecificDates []string                  `json:"specific_dates,omitempty"`
}

type recurrenceDTO struct {
	Type          taskdomain.RecurrenceType `json:"type"`
	EveryNDays    *int                      `json:"every_n_days,omitempty"`
	DayOfMonth    *int                      `json:"day_of_month,omitempty"`
	Parity        *taskdomain.Parity        `json:"parity,omitempty"`
	StartDate     *time.Time                `json:"start_date,omitempty"`
	EndDate       *time.Time                `json:"end_date,omitempty"`
	SpecificDates []time.Time               `json:"specific_dates,omitempty"`
}

type taskMutationDTO struct {
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Status      taskdomain.Status      `json:"status"`
	ScheduledAt *time.Time             `json:"scheduled_at"`
	Recurrence  *recurrenceMutationDTO `json:"recurrence,omitempty"`
}

type taskDTO struct {
	ID           int64             `json:"id"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Status       taskdomain.Status `json:"status"`
	ScheduledAt  *time.Time        `json:"scheduled_at,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
	IsTemplate   bool              `json:"is_template"`
	SourceTaskID *int64            `json:"source_task_id,omitempty"`
	Recurrence   *recurrenceDTO    `json:"recurrence,omitempty"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	var recurrence *recurrenceDTO
	if task.Recurrence != nil {
		recurrence = &recurrenceDTO{
			Type:          task.Recurrence.Type,
			EveryNDays:    task.Recurrence.EveryNDays,
			DayOfMonth:    task.Recurrence.DayOfMonth,
			Parity:        task.Recurrence.Parity,
			StartDate:     task.Recurrence.StartDate,
			EndDate:       task.Recurrence.EndDate,
			SpecificDates: task.Recurrence.SpecificDates,
		}
	}
	return taskDTO{
		ID:           task.ID,
		Title:        task.Title,
		Description:  task.Description,
		Status:       task.Status,
		ScheduledAt:  task.ScheduledAt,
		CreatedAt:    task.CreatedAt,
		UpdatedAt:    task.UpdatedAt,
		IsTemplate:   task.IsTemplate,
		SourceTaskID: task.SourceTaskID,
		Recurrence:   recurrence,
	}
}
