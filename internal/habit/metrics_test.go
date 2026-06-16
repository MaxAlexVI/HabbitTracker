package habit

import (
	"testing"
	"time"
)

func TestStreaksAndWeeklyProgress(t *testing.T) {
	day := time.Date(2026, 5, 24, 0, 0, 0, 0, time.Local)
	item := Habit{
		CreatedAt:  day.AddDate(0, 0, -7),
		WeeklyGoal: 4,
		Checkins: map[string]Checkin{
			"2026-05-18": {Date: "2026-05-18", Done: true},
			"2026-05-19": {Date: "2026-05-19", Done: true},
			"2026-05-21": {Date: "2026-05-21", Done: true},
			"2026-05-22": {Date: "2026-05-22", Done: true},
			"2026-05-23": {Date: "2026-05-23", Done: true},
		},
	}

	if got := CurrentStreak(item, day); got != 3 {
		t.Fatalf("CurrentStreak() = %d, want 3", got)
	}
	if got := BestStreak(item); got != 3 {
		t.Fatalf("BestStreak() = %d, want 3", got)
	}
	if got := DoneThisWeek(item, day); got != 5 {
		t.Fatalf("DoneThisWeek() = %d, want 5", got)
	}
}
