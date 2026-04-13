package task

import (
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

func TestNormalizeRecurrenceMonthlyOutOfRange(t *testing.T) {
	_, err := normalizeRecurrence(taskdomain.Recurrence{
		Type:       taskdomain.RecurrenceMonthly,
		DayOfMonth: 31,
	}, true)
	if err == nil {
		t.Fatal("expected error for day_of_month > 30")
	}
}

func TestNormalizeRecurrenceSpecificDatesDeduplicate(t *testing.T) {
	rec, err := normalizeRecurrence(taskdomain.Recurrence{
		Type: taskdomain.RecurrenceSpecific,
		SpecificDates: []time.Time{
			time.Date(2026, 4, 10, 14, 0, 0, 0, time.UTC),
			time.Date(2026, 4, 10, 19, 0, 0, 0, time.UTC),
			time.Date(2026, 4, 11, 10, 0, 0, 0, time.UTC),
		},
	}, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(rec.SpecificDates) != 2 {
		t.Fatalf("expected 2 unique dates, got %d", len(rec.SpecificDates))
	}
}

func TestMatchesDateEveryNDays(t *testing.T) {
	anchor := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	rec := taskdomain.Recurrence{
		Type:         taskdomain.RecurrenceEveryNDays,
		IntervalDays: 2,
		AnchorDate:   &anchor,
	}

	if !matchesDate(rec, time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)) {
		t.Fatal("expected date to match")
	}
	if matchesDate(rec, time.Date(2026, 4, 6, 12, 0, 0, 0, time.UTC)) {
		t.Fatal("expected date not to match")
	}
}

func TestMatchesDateEvenOdd(t *testing.T) {
	even := taskdomain.Recurrence{Type: taskdomain.RecurrenceEvenDays}
	odd := taskdomain.Recurrence{Type: taskdomain.RecurrenceOddDays}

	if !matchesDate(even, time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("expected even date to match even recurrence")
	}
	if matchesDate(even, time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("expected odd date not to match even recurrence")
	}
	if !matchesDate(odd, time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("expected odd date to match odd recurrence")
	}
}
