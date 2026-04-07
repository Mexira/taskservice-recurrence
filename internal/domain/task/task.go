package task

import "time"

type Status string

type RecurrenceType string

type Parity string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
	StatusCancelled  Status = "cancelled"
)

const (
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthlyDay    RecurrenceType = "monthly_day"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceMonthParity   RecurrenceType = "month_parity"
)

const (
	ParityEven Parity = "even"
	ParityOdd  Parity = "odd"
)

type Recurrence struct {
	Type          RecurrenceType `json:"type"`
	EveryNDays    *int           `json:"every_n_days,omitempty"`
	DayOfMonth    *int           `json:"day_of_month,omitempty"`
	Parity        *Parity        `json:"parity,omitempty"`
	StartDate     *time.Time     `json:"start_date,omitempty"`
	EndDate       *time.Time     `json:"end_date,omitempty"`
	SpecificDates []time.Time    `json:"specific_dates,omitempty"`
}

type Task struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      Status     `json:"status"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	IsTemplate   bool        `json:"is_template"`
	SourceTaskID *int64      `json:"source_task_id,omitempty"`
	Recurrence   *Recurrence `json:"recurrence,omitempty"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone, StatusCancelled:
		return true
	default:
		return false
	}
}

func (t RecurrenceType) Valid() bool {
	switch t {
	case RecurrenceDaily, RecurrenceMonthlyDay, RecurrenceSpecificDates, RecurrenceMonthParity:
		return true
	default:
		return false
	}
}

func (p Parity) Valid() bool {
	switch p {
	case ParityEven, ParityOdd:
		return true
	default:
		return false
	}
}
