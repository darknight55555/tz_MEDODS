package task

import "time"

type Status string

type RecurrenceType string

const (
	RecurrenceNone         RecurrenceType = ""
	RecurrenceDaily        RecurrenceType = "daily"
	RecurrenceMonthlyDay   RecurrenceType = "monthly_day"
	RecurrenceSpecificDates RecurrenceType = "dates"
	RecurrenceMonthParity  RecurrenceType = "month_parity"
)

type MonthParity string

const (
	ParityEven MonthParity = "even"
	ParityOdd  MonthParity = "odd"
)

type Recurrence struct {
	Type RecurrenceType `json:"type"`

	// Daily: every N days, starting from StartDate (inclusive).
	EveryNDays int `json:"every_n_days,omitempty"`

	// Monthly day: day of month [1..30].
	DayOfMonth int `json:"day_of_month,omitempty"`

	// Specific dates: list of YYYY-MM-DD dates.
	Dates []time.Time `json:"dates,omitempty"`

	// Month parity: only even/odd days of month.
	Parity MonthParity `json:"parity,omitempty"`

	// StartDate: YYYY-MM-DD, default is current date (UTC) if omitted.
	StartDate time.Time `json:"start_date,omitempty"`
}

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID          int64     `json:"id"`
	TemplateID  *int64    `json:"template_id,omitempty"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	ScheduledFor *time.Time `json:"scheduled_for,omitempty"`
	Recurrence  *Recurrence `json:"recurrence,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}
