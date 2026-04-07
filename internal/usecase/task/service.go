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

	now := s.now()
	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		ScheduledAt: normalized.ScheduledAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if normalized.Recurrence != nil {
		model.IsTemplate = true
		model.Recurrence = toDomainRecurrence(*normalized.Recurrence)
	}

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	if created.IsTemplate {
		if err := s.generateFutureInstances(ctx, created, 30); err != nil {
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

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:           id,
		Title:        normalized.Title,
		Description:  normalized.Description,
		Status:       normalized.Status,
		ScheduledAt:  normalized.ScheduledAt,
		UpdatedAt:    s.now(),
		CreatedAt:    existing.CreatedAt,
		IsTemplate:   normalized.Recurrence != nil,
		SourceTaskID: existing.SourceTaskID,
	}
	if normalized.Recurrence != nil {
		model.Recurrence = toDomainRecurrence(*normalized.Recurrence)
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	if existing.IsTemplate && !updated.IsTemplate {
		if err := s.repo.DeleteFutureInstancesBySourceID(ctx, updated.ID, truncateDateTime(s.now())); err != nil {
			return nil, err
		}
	}

	if updated.IsTemplate {
		if err := s.repo.DeleteFutureInstancesBySourceID(ctx, updated.ID, truncateDateTime(s.now())); err != nil {
			return nil, err
		}
		if err := s.generateFutureInstances(ctx, updated, 30); err != nil {
			return nil, err
		}
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	found, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if found.IsTemplate {
		if err := s.repo.DeleteBySourceID(ctx, found.ID); err != nil {
			return err
		}
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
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

	normalizedRecurrence, err := validateRecurrenceInput(input.Recurrence)
	if err != nil {
		return CreateInput{}, err
	}
	input.Recurrence = normalizedRecurrence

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

	normalizedRecurrence, err := validateRecurrenceInput(input.Recurrence)
	if err != nil {
		return UpdateInput{}, err
	}
	input.Recurrence = normalizedRecurrence

	return input, nil
}

func validateRecurrenceInput(input *RecurrenceInput) (*RecurrenceInput, error) {
	if input == nil {
		return nil, nil
	}
	if !input.Type.Valid() {
		return nil, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}
	if input.StartDate != nil {
		t := truncateDateTime(input.StartDate.UTC())
		input.StartDate = &t
	}
	if input.EndDate != nil {
		t := truncateDateTime(input.EndDate.UTC())
		input.EndDate = &t
	}
	if input.StartDate != nil && input.EndDate != nil && input.EndDate.Before(*input.StartDate) {
		return nil, fmt.Errorf("%w: end_date must be after start_date", ErrInvalidInput)
	}
	for i := range input.SpecificDates {
		input.SpecificDates[i] = truncateDateTime(input.SpecificDates[i].UTC())
	}

	switch input.Type {
	case taskdomain.RecurrenceDaily:
		if input.StartDate == nil {
			return nil, fmt.Errorf("%w: start_date is required for daily recurrence", ErrInvalidInput)
		}
		if input.EveryNDays == nil || *input.EveryNDays < 1 {
			return nil, fmt.Errorf("%w: every_n_days must be at least 1", ErrInvalidInput)
		}
	case taskdomain.RecurrenceMonthlyDay:
		if input.StartDate == nil {
			return nil, fmt.Errorf("%w: start_date is required for monthly_day recurrence", ErrInvalidInput)
		}
		if input.DayOfMonth == nil || *input.DayOfMonth < 1 || *input.DayOfMonth > 30 {
			return nil, fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidInput)
		}
	case taskdomain.RecurrenceMonthParity:
		if input.StartDate == nil {
			return nil, fmt.Errorf("%w: start_date is required for month_parity recurrence", ErrInvalidInput)
		}
		if input.Parity == nil || !input.Parity.Valid() {
			return nil, fmt.Errorf("%w: parity must be even or odd", ErrInvalidInput)
		}
	case taskdomain.RecurrenceSpecificDates:
		if len(input.SpecificDates) == 0 {
			return nil, fmt.Errorf("%w: specific_dates must not be empty", ErrInvalidInput)
		}
	}

	return input, nil
}

func toDomainRecurrence(input RecurrenceInput) *taskdomain.Recurrence {
	return &taskdomain.Recurrence{
		Type:          input.Type,
		EveryNDays:    input.EveryNDays,
		DayOfMonth:    input.DayOfMonth,
		Parity:        input.Parity,
		StartDate:     input.StartDate,
		EndDate:       input.EndDate,
		SpecificDates: input.SpecificDates,
	}
}

func (s *Service) generateFutureInstances(ctx context.Context, template *taskdomain.Task, horizonDays int) error {
	occurrences := generateOccurrences(s.now(), template, horizonDays)
	for _, occurrence := range occurrences {
		scheduledAt := applyTimeOfDay(template.ScheduledAt, occurrence)
		sourceID := template.ID
		instance := &taskdomain.Task{
			Title:        template.Title,
			Description:  template.Description,
			Status:       taskdomain.StatusNew,
			ScheduledAt:  &scheduledAt,
			CreatedAt:    s.now(),
			UpdatedAt:    s.now(),
			IsTemplate:   false,
			SourceTaskID: &sourceID,
		}
		if _, err := s.repo.Create(ctx, instance); err != nil {
			return err
		}
	}
	return nil
}

func generateOccurrences(now time.Time, template *taskdomain.Task, horizonDays int) []time.Time {
	if template.Recurrence == nil {
		return nil
	}

	today := truncateDateTime(now.UTC())
	until := today.AddDate(0, 0, horizonDays)
	var occurrences []time.Time

	withinBounds := func(d time.Time) bool {
		if d.Before(today) || d.After(until) {
			return false
		}
		if template.Recurrence.StartDate != nil && d.Before(*template.Recurrence.StartDate) {
			return false
		}
		if template.Recurrence.EndDate != nil && d.After(*template.Recurrence.EndDate) {
			return false
		}
		return true
	}

	switch template.Recurrence.Type {
	case taskdomain.RecurrenceDaily:
		current := *template.Recurrence.StartDate
		for !current.After(until) {
			if withinBounds(current) {
				occurrences = append(occurrences, current)
			}
			current = current.AddDate(0, 0, *template.Recurrence.EveryNDays)
		}
	case taskdomain.RecurrenceMonthlyDay:
		start := *template.Recurrence.StartDate
		cursor := time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, time.UTC)
		for !cursor.After(until) {
			candidate := time.Date(cursor.Year(), cursor.Month(), *template.Recurrence.DayOfMonth, 0, 0, 0, 0, time.UTC)
			if candidate.Month() == cursor.Month() && withinBounds(candidate) {
				occurrences = append(occurrences, candidate)
			}
			cursor = cursor.AddDate(0, 1, 0)
		}
	case taskdomain.RecurrenceMonthParity:
		current := *template.Recurrence.StartDate
		for !current.After(until) {
			if withinBounds(current) {
				if *template.Recurrence.Parity == taskdomain.ParityEven && current.Day()%2 == 0 {
					occurrences = append(occurrences, current)
				}
				if *template.Recurrence.Parity == taskdomain.ParityOdd && current.Day()%2 != 0 {
					occurrences = append(occurrences, current)
				}
			}
			current = current.AddDate(0, 0, 1)
		}
	case taskdomain.RecurrenceSpecificDates:
		for _, d := range template.Recurrence.SpecificDates {
			d = truncateDateTime(d.UTC())
			if withinBounds(d) {
				occurrences = append(occurrences, d)
			}
		}
	}

	return occurrences
}

func applyTimeOfDay(scheduledAt *time.Time, day time.Time) time.Time {
	hour, minute := 9, 0
	if scheduledAt != nil {
		t := scheduledAt.UTC()
		hour, minute = t.Hour(), t.Minute()
	}
	return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, time.UTC)
}

func truncateDateTime(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
