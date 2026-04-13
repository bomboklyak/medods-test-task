package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type RecurrenceType string

const (
	RecurrenceNone       RecurrenceType = "none"
	RecurrenceEveryNDays RecurrenceType = "every_n_days"
	RecurrenceMonthly    RecurrenceType = "monthly"
	RecurrenceSpecific   RecurrenceType = "specific_dates"
	RecurrenceEvenDays   RecurrenceType = "even_days"
	RecurrenceOddDays    RecurrenceType = "odd_days"
)

type Recurrence struct {
	Type          RecurrenceType `json:"type"`
	IntervalDays  int            `json:"interval_days,omitempty"`
	DayOfMonth    int            `json:"day_of_month,omitempty"`
	SpecificDates []time.Time    `json:"specific_dates,omitempty"`
	AnchorDate    *time.Time     `json:"anchor_date,omitempty"`
}

type Task struct {
	ID           int64      `json:"id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Status       Status     `json:"status"`
	IsRecurring  bool       `json:"is_recurring"`
	Recurrence   Recurrence `json:"recurrence"`
	TemplateID   *int64     `json:"template_id,omitempty"`
	ScheduledFor *time.Time `json:"scheduled_for,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

func (r RecurrenceType) Valid() bool {
	switch r {
	case RecurrenceNone, RecurrenceEveryNDays, RecurrenceMonthly, RecurrenceSpecific, RecurrenceEvenDays, RecurrenceOddDays:
		return true
	default:
		return false
	}
}
