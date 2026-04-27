package task

import (
	"testing"
	"time"
)

func mustDate(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := ParseDate(s)
	if err != nil {
		t.Fatalf("parse date: %v", err)
	}
	return d
}

func TestRecurrenceValidate_Daily(t *testing.T) {
	r := &Recurrence{Type: RecurrenceDaily, EveryNDays: 0}
	if err := r.Validate(); err == nil {
		t.Fatal("expected error")
	}

	r.EveryNDays = 2
	if err := r.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRecurrenceValidate_MonthlyDayBounds(t *testing.T) {
	r := &Recurrence{Type: RecurrenceMonthlyDay, DayOfMonth: 31}
	if err := r.Validate(); err == nil {
		t.Fatal("expected error")
	}
	r.DayOfMonth = 30
	if err := r.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOccurrenceDates_DailyEvery2(t *testing.T) {
	r := Recurrence{
		Type:       RecurrenceDaily,
		EveryNDays: 2,
		StartDate:  mustDate(t, "2026-04-27"),
	}
	from := mustDate(t, "2026-04-27")
	to := mustDate(t, "2026-05-03")

	got := OccurrenceDates(r, from, to)
	want := []time.Time{
		mustDate(t, "2026-04-27"),
		mustDate(t, "2026-04-29"),
		mustDate(t, "2026-05-01"),
		mustDate(t, "2026-05-03"),
	}
	if len(got) != len(want) {
		t.Fatalf("len mismatch: got %d want %d", len(got), len(want))
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Fatalf("idx %d mismatch: got %s want %s", i, got[i].Format("2006-01-02"), want[i].Format("2006-01-02"))
		}
	}
}

func TestOccurrenceDates_SpecificDates_DedupAndSort(t *testing.T) {
	r := &Recurrence{
		Type:  RecurrenceSpecificDates,
		Dates: []time.Time{mustDate(t, "2026-05-09"), mustDate(t, "2026-05-01"), mustDate(t, "2026-05-01")},
	}
	if err := r.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}

	got := OccurrenceDates(*r, mustDate(t, "2026-05-01"), mustDate(t, "2026-05-31"))
	want := []time.Time{mustDate(t, "2026-05-01"), mustDate(t, "2026-05-09")}
	if len(got) != len(want) {
		t.Fatalf("len mismatch: got %d want %d", len(got), len(want))
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Fatalf("idx %d mismatch: got %s want %s", i, got[i].Format("2006-01-02"), want[i].Format("2006-01-02"))
		}
	}
}

func TestOccurrenceDates_MonthParityEven(t *testing.T) {
	r := Recurrence{
		Type:      RecurrenceMonthParity,
		Parity:    ParityEven,
		StartDate: mustDate(t, "2026-04-27"),
	}
	got := OccurrenceDates(r, mustDate(t, "2026-04-27"), mustDate(t, "2026-05-03"))
	// 2026-04-28, 2026-04-30, 2026-05-02
	want := []time.Time{mustDate(t, "2026-04-28"), mustDate(t, "2026-04-30"), mustDate(t, "2026-05-02")}
	if len(got) != len(want) {
		t.Fatalf("len mismatch: got %d want %d", len(got), len(want))
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Fatalf("idx %d mismatch: got %s want %s", i, got[i].Format("2006-01-02"), want[i].Format("2006-01-02"))
		}
	}
}

