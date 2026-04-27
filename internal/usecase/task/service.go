package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		ScheduledFor: normalized.ScheduledFor,
		Recurrence:  normalized.Recurrence,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	if created.Recurrence != nil && created.Recurrence.Type != taskdomain.RecurrenceNone {
		// Generate occurrences for default window: today..today+30d.
		from := taskdomain.NormalizeDateUTC(now)
		to := from.AddDate(0, 0, 30)
		if err := s.generateOccurrences(ctx, created, from, to); err != nil {
			return nil, err
		}
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		ScheduledFor: normalized.ScheduledFor,
		Recurrence:  normalized.Recurrence,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	// If it's a template, regenerate future occurrences.
	if updated.Recurrence != nil && updated.Recurrence.Type != taskdomain.RecurrenceNone {
		from := taskdomain.NormalizeDateUTC(s.now())
		if err := s.repo.DeleteOccurrencesFrom(ctx, updated.ID, from); err != nil {
			return nil, err
		}
		to := from.AddDate(0, 0, 30)
		if err := s.generateOccurrences(ctx, updated, from, to); err != nil {
			return nil, err
		}
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context, filter ListFilter) ([]taskdomain.Task, error) {
	// Ensure occurrences exist for the requested window.
	templates, err := s.repo.ListTemplates(ctx)
	if err != nil {
		return nil, err
	}

	for i := range templates {
		tpl := templates[i]
		if tpl.Recurrence == nil || tpl.Recurrence.Type == taskdomain.RecurrenceNone {
			continue
		}
		if err := s.generateOccurrences(ctx, &tpl, filter.From, filter.To); err != nil {
			return nil, err
		}
	}

	return s.repo.List(ctx, filter)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.ScheduledFor != nil {
		normalized := taskdomain.NormalizeDateUTC(*input.ScheduledFor)
		input.ScheduledFor = &normalized
	}

	if input.Recurrence != nil {
		if err := input.Recurrence.Validate(); err != nil {
			return CreateInput{}, fmt.Errorf("%w: %s", ErrInvalidInput, err.Error())
		}
		if input.Recurrence.Type == taskdomain.RecurrenceNone {
			input.Recurrence = nil
		}
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.ScheduledFor != nil {
		normalized := taskdomain.NormalizeDateUTC(*input.ScheduledFor)
		input.ScheduledFor = &normalized
	}

	if input.Recurrence != nil {
		if err := input.Recurrence.Validate(); err != nil {
			return UpdateInput{}, fmt.Errorf("%w: %s", ErrInvalidInput, err.Error())
		}
		if input.Recurrence.Type == taskdomain.RecurrenceNone {
			input.Recurrence = nil
		}
	}

	return input, nil
}

func (s *Service) generateOccurrences(ctx context.Context, template *taskdomain.Task, from, to time.Time) error {
	if template == nil || template.ID == 0 || template.Recurrence == nil {
		return nil
	}
	dates := taskdomain.OccurrenceDates(*template.Recurrence, from, to)
	for _, d := range dates {
		tid := template.ID
		occ := &taskdomain.Task{
			TemplateID:  &tid,
			Title:       template.Title,
			Description: template.Description,
			Status:      taskdomain.StatusNew,
			ScheduledFor: &d,
			CreatedAt:   s.now(),
			UpdatedAt:   s.now(),
		}
		if err := s.repo.CreateOccurrence(ctx, occ); err != nil {
			return err
		}
	}
	return nil
}
