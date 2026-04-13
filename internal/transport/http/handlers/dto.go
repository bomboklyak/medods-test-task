package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type recurrenceDTO struct {
	Type          taskdomain.RecurrenceType `json:"type"`
	IntervalDays  int                       `json:"interval_days,omitempty"`
	DayOfMonth    int                       `json:"day_of_month,omitempty"`
	SpecificDates []string                  `json:"specific_dates,omitempty"`
	AnchorDate    string                    `json:"anchor_date,omitempty"`
}

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	IsRecurring bool              `json:"is_recurring"`
	Recurrence  recurrenceDTO     `json:"recurrence"`
}

type generateTasksRequestDTO struct {
	Date string `json:"date"`
}

type taskDTO struct {
	ID           int64             `json:"id"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Status       taskdomain.Status `json:"status"`
	IsRecurring  bool              `json:"is_recurring"`
	Recurrence   recurrenceDTO     `json:"recurrence"`
	TemplateID   *int64            `json:"template_id,omitempty"`
	ScheduledFor *time.Time        `json:"scheduled_for,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:           task.ID,
		Title:        task.Title,
		Description:  task.Description,
		Status:       task.Status,
		IsRecurring:  task.IsRecurring,
		Recurrence:   recurrenceFromDomain(task.Recurrence),
		TemplateID:   task.TemplateID,
		ScheduledFor: task.ScheduledFor,
		CreatedAt:    task.CreatedAt,
		UpdatedAt:    task.UpdatedAt,
	}
}

func recurrenceFromDomain(rec taskdomain.Recurrence) recurrenceDTO {
	dto := recurrenceDTO{
		Type:         rec.Type,
		IntervalDays: rec.IntervalDays,
		DayOfMonth:   rec.DayOfMonth,
	}

	if rec.AnchorDate != nil {
		dto.AnchorDate = rec.AnchorDate.UTC().Format("2006-01-02")
	}

	if len(rec.SpecificDates) > 0 {
		dto.SpecificDates = make([]string, 0, len(rec.SpecificDates))
		for _, d := range rec.SpecificDates {
			dto.SpecificDates = append(dto.SpecificDates, d.UTC().Format("2006-01-02"))
		}
	}

	return dto
}
