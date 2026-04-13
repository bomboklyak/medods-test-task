package task

import (
	"context"
	"fmt"
	"sort"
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
		IsRecurring: normalized.IsRecurring,
		Recurrence:  normalized.Recurrence,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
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
		IsRecurring: normalized.IsRecurring,
		Recurrence:  normalized.Recurrence,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func (s *Service) GenerateForDate(ctx context.Context, date time.Time) ([]taskdomain.Task, error) {
	day := beginningOfDayUTC(date)
	templates, err := s.repo.ListRecurringTemplates(ctx)
	if err != nil {
		return nil, err
	}

	created := make([]taskdomain.Task, 0)
	for i := range templates {
		tpl := templates[i]
		if !matchesDate(tpl.Recurrence, day) {
			continue
		}

		generated, err := s.repo.CreateGeneratedFromTemplate(ctx, &tpl, day)
		if err != nil {
			return nil, err
		}
		if generated != nil {
			created = append(created, *generated)
		}
	}

	return created, nil
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}
	normalized, err := validateBaseInput(input.Title, input.Description, input.Status, input.IsRecurring, input.Recurrence)
	if err != nil {
		return CreateInput{}, err
	}

	input.Title = normalized.Title
	input.Description = normalized.Description
	input.Status = normalized.Status
	input.IsRecurring = normalized.IsRecurring
	input.Recurrence = normalized.Recurrence

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	if input.Status == "" {
		return UpdateInput{}, fmt.Errorf("%w: status is required", ErrInvalidInput)
	}

	normalized, err := validateBaseInput(input.Title, input.Description, input.Status, input.IsRecurring, input.Recurrence)
	if err != nil {
		return UpdateInput{}, err
	}

	input.Title = normalized.Title
	input.Description = normalized.Description
	input.Status = normalized.Status
	input.IsRecurring = normalized.IsRecurring
	input.Recurrence = normalized.Recurrence

	return input, nil
}

type normalizedInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	IsRecurring bool
	Recurrence  taskdomain.Recurrence
}

func validateBaseInput(title, description string, status taskdomain.Status, isRecurring bool, recurrence taskdomain.Recurrence) (normalizedInput, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)

	if title == "" {
		return normalizedInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !status.Valid() {
		return normalizedInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	normalizedRecurrence, err := normalizeRecurrence(recurrence, isRecurring)
	if err != nil {
		return normalizedInput{}, err
	}

	return normalizedInput{
		Title:       title,
		Description: description,
		Status:      status,
		IsRecurring: isRecurring,
		Recurrence:  normalizedRecurrence,
	}, nil
}

func normalizeRecurrence(rec taskdomain.Recurrence, enabled bool) (taskdomain.Recurrence, error) {
	if !enabled {
		return taskdomain.Recurrence{Type: taskdomain.RecurrenceNone}, nil
	}

	if rec.Type == "" {
		return taskdomain.Recurrence{}, fmt.Errorf("%w: recurrence type is required", ErrInvalidInput)
	}
	if !rec.Type.Valid() || rec.Type == taskdomain.RecurrenceNone {
		return taskdomain.Recurrence{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	switch rec.Type {
	case taskdomain.RecurrenceEveryNDays:
		if rec.IntervalDays <= 0 {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: interval_days must be positive", ErrInvalidInput)
		}
		if rec.AnchorDate == nil {
			now := beginningOfDayUTC(time.Now())
			rec.AnchorDate = &now
		} else {
			anchor := beginningOfDayUTC(*rec.AnchorDate)
			rec.AnchorDate = &anchor
		}
		rec.DayOfMonth = 0
		rec.SpecificDates = nil
	case taskdomain.RecurrenceMonthly:
		if rec.DayOfMonth < 1 || rec.DayOfMonth > 30 {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: day_of_month must be in range 1..30", ErrInvalidInput)
		}
		rec.IntervalDays = 0
		rec.SpecificDates = nil
		rec.AnchorDate = nil
	case taskdomain.RecurrenceSpecific:
		if len(rec.SpecificDates) == 0 {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: specific_dates must not be empty", ErrInvalidInput)
		}
		normalizedDates := make([]time.Time, 0, len(rec.SpecificDates))
		seen := make(map[string]struct{}, len(rec.SpecificDates))
		for _, d := range rec.SpecificDates {
			nd := beginningOfDayUTC(d)
			key := nd.Format("2006-01-02")
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			normalizedDates = append(normalizedDates, nd)
		}
		sort.Slice(normalizedDates, func(i, j int) bool {
			return normalizedDates[i].Before(normalizedDates[j])
		})
		rec.SpecificDates = normalizedDates
		rec.IntervalDays = 0
		rec.DayOfMonth = 0
		rec.AnchorDate = nil
	case taskdomain.RecurrenceEvenDays, taskdomain.RecurrenceOddDays:
		rec.IntervalDays = 0
		rec.DayOfMonth = 0
		rec.SpecificDates = nil
		rec.AnchorDate = nil
	default:
		return taskdomain.Recurrence{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	return rec, nil
}

func matchesDate(rec taskdomain.Recurrence, date time.Time) bool {
	date = beginningOfDayUTC(date)

	switch rec.Type {
	case taskdomain.RecurrenceEveryNDays:
		if rec.AnchorDate == nil || rec.IntervalDays <= 0 {
			return false
		}
		anchor := beginningOfDayUTC(*rec.AnchorDate)
		if date.Before(anchor) {
			return false
		}
		days := int(date.Sub(anchor).Hours() / 24)
		return days%rec.IntervalDays == 0
	case taskdomain.RecurrenceMonthly:
		return rec.DayOfMonth >= 1 && rec.DayOfMonth <= 30 && date.Day() == rec.DayOfMonth
	case taskdomain.RecurrenceSpecific:
		for _, d := range rec.SpecificDates {
			if beginningOfDayUTC(d).Equal(date) {
				return true
			}
		}
		return false
	case taskdomain.RecurrenceEvenDays:
		return date.Day()%2 == 0
	case taskdomain.RecurrenceOddDays:
		return date.Day()%2 == 1
	default:
		return false
	}
}

func beginningOfDayUTC(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}
