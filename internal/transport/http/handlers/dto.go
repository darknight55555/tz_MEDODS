package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Status       taskdomain.Status `json:"status"`
	ScheduledFor *string           `json:"scheduled_for,omitempty"` // YYYY-MM-DD
	Recurrence   *recurrenceDTO    `json:"recurrence,omitempty"`
}

type taskDTO struct {
	ID           int64             `json:"id"`
	TemplateID   *int64            `json:"template_id,omitempty"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Status       taskdomain.Status `json:"status"`
	ScheduledFor *string           `json:"scheduled_for,omitempty"` // YYYY-MM-DD
	Recurrence   *recurrenceDTO    `json:"recurrence,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	var scheduledFor *string
	if task.ScheduledFor != nil {
		s := task.ScheduledFor.UTC().Format("2006-01-02")
		scheduledFor = &s
	}

	return taskDTO{
		ID:           task.ID,
		TemplateID:   task.TemplateID,
		Title:        task.Title,
		Description:  task.Description,
		Status:       task.Status,
		ScheduledFor: scheduledFor,
		Recurrence:   newRecurrenceDTO(task.Recurrence),
		CreatedAt:    task.CreatedAt,
		UpdatedAt:    task.UpdatedAt,
	}
}

type recurrenceDTO struct {
	Type         taskdomain.RecurrenceType `json:"type"`
	EveryNDays   int                       `json:"every_n_days,omitempty"`
	DayOfMonth   int                       `json:"day_of_month,omitempty"`
	Dates        []string                  `json:"dates,omitempty"`      // YYYY-MM-DD
	Parity       taskdomain.MonthParity    `json:"parity,omitempty"`     // even|odd
	StartDate    *string                   `json:"start_date,omitempty"` // YYYY-MM-DD
}

func newRecurrenceDTO(r *taskdomain.Recurrence) *recurrenceDTO {
	if r == nil {
		return nil
	}
	dto := &recurrenceDTO{
		Type:       r.Type,
		EveryNDays: r.EveryNDays,
		DayOfMonth: r.DayOfMonth,
		Parity:     r.Parity,
	}
	if len(r.Dates) > 0 {
		dto.Dates = make([]string, 0, len(r.Dates))
		for _, d := range r.Dates {
			dto.Dates = append(dto.Dates, d.UTC().Format("2006-01-02"))
		}
	}
	if !r.StartDate.IsZero() {
		s := r.StartDate.UTC().Format("2006-01-02")
		dto.StartDate = &s
	}
	return dto
}
