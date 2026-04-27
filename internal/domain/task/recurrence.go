package task

import (
	"fmt"
	"sort"
	"time"
)

const dateLayout = "2006-01-02"

func NormalizeDateUTC(t time.Time) time.Time {
	return time.Date(t.UTC().Year(), t.UTC().Month(), t.UTC().Day(), 0, 0, 0, 0, time.UTC)
}

func ParseDate(s string) (time.Time, error) {
	parsed, err := time.Parse(dateLayout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q (expected %s)", s, dateLayout)
	}
	return NormalizeDateUTC(parsed), nil
}

func (r *Recurrence) Validate() error {
	if r == nil {
		return nil
	}

	switch r.Type {
	case RecurrenceNone:
		return nil
	case RecurrenceDaily:
		if r.EveryNDays <= 0 {
			return fmt.Errorf("every_n_days must be positive")
		}
	case RecurrenceMonthlyDay:
		if r.DayOfMonth < 1 || r.DayOfMonth > 30 {
			return fmt.Errorf("day_of_month must be between 1 and 30")
		}
	case RecurrenceSpecificDates:
		if len(r.Dates) == 0 {
			return fmt.Errorf("dates must not be empty")
		}
		normalized := make([]time.Time, 0, len(r.Dates))
		seen := make(map[string]struct{}, len(r.Dates))
		for _, d := range r.Dates {
			nd := NormalizeDateUTC(d)
			key := nd.Format(dateLayout)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			normalized = append(normalized, nd)
		}
		sort.Slice(normalized, func(i, j int) bool { return normalized[i].Before(normalized[j]) })
		r.Dates = normalized
	case RecurrenceMonthParity:
		if r.Parity != ParityEven && r.Parity != ParityOdd {
			return fmt.Errorf("parity must be %q or %q", ParityEven, ParityOdd)
		}
	default:
		return fmt.Errorf("unknown recurrence type")
	}

	if !r.StartDate.IsZero() {
		r.StartDate = NormalizeDateUTC(r.StartDate)
	}

	return nil
}

func OccurrenceDates(r Recurrence, from, to time.Time) []time.Time {
	from = NormalizeDateUTC(from)
	to = NormalizeDateUTC(to)
	if to.Before(from) {
		return nil
	}

	start := r.StartDate
	if start.IsZero() {
		start = from
	} else if start.Before(from) {
		// keep start as-is
	}

	switch r.Type {
	case RecurrenceDaily:
		return dailyDates(start, r.EveryNDays, from, to)
	case RecurrenceMonthlyDay:
		return monthlyDayDates(start, r.DayOfMonth, from, to)
	case RecurrenceSpecificDates:
		return specificDates(r.Dates, from, to)
	case RecurrenceMonthParity:
		return monthParityDates(start, r.Parity, from, to)
	default:
		return nil
	}
}

func dailyDates(start time.Time, everyN int, from, to time.Time) []time.Time {
	if everyN <= 0 {
		return nil
	}
	start = NormalizeDateUTC(start)
	if start.After(to) {
		return nil
	}

	// Align to the first occurrence >= from.
	if from.After(start) {
		diffDays := int(from.Sub(start).Hours() / 24)
		shift := diffDays % everyN
		if shift != 0 {
			diffDays += everyN - shift
		}
		start = start.AddDate(0, 0, diffDays)
	}

	out := make([]time.Time, 0)
	for d := start; !d.After(to); d = d.AddDate(0, 0, everyN) {
		if !d.Before(from) {
			out = append(out, d)
		}
	}
	return out
}

func monthlyDayDates(start time.Time, dayOfMonth int, from, to time.Time) []time.Time {
	if dayOfMonth < 1 || dayOfMonth > 30 {
		return nil
	}
	start = NormalizeDateUTC(start)

	// Iterate months within [from..to], but respect start date (no occurrences before it).
	cur := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC)
	endMonth := time.Date(to.Year(), to.Month(), 1, 0, 0, 0, 0, time.UTC)

	out := make([]time.Time, 0)
	for !cur.After(endMonth) {
		d := time.Date(cur.Year(), cur.Month(), dayOfMonth, 0, 0, 0, 0, time.UTC)
		if !d.Before(from) && !d.After(to) && !d.Before(start) {
			out = append(out, d)
		}
		cur = cur.AddDate(0, 1, 0)
	}
	return out
}

func specificDates(dates []time.Time, from, to time.Time) []time.Time {
	out := make([]time.Time, 0)
	for _, d := range dates {
		nd := NormalizeDateUTC(d)
		if !nd.Before(from) && !nd.After(to) {
			out = append(out, nd)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}

func monthParityDates(start time.Time, parity MonthParity, from, to time.Time) []time.Time {
	start = NormalizeDateUTC(start)
	if parity != ParityEven && parity != ParityOdd {
		return nil
	}

	out := make([]time.Time, 0)
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		if d.Before(start) {
			continue
		}
		day := d.Day()
		if parity == ParityEven && day%2 == 0 {
			out = append(out, d)
		}
		if parity == ParityOdd && day%2 == 1 {
			out = append(out, d)
		}
	}
	return out
}

