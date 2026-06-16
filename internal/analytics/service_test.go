package analytics

import (
	"testing"
	"time"

	"habittracker/internal/habit"
)

func TestBuildSummary(t *testing.T) {
	day := time.Date(2026, 5, 24, 0, 0, 0, 0, time.Local)
	habits := []habit.HabitResponse{
		{Name: "Read", TodayDone: true, CurrentStreak: 5, DoneThisWeek: 3, WeeklyGoal: 5},
		{Name: "Run", TodayDone: false, CurrentStreak: 0, DoneThisWeek: 1, WeeklyGoal: 3},
	}

	summary := BuildSummary(day, habits)

	if summary.TotalHabits != 2 {
		t.Fatalf("TotalHabits = %d, want 2", summary.TotalHabits)
	}
	if summary.DoneToday != 1 {
		t.Fatalf("DoneToday = %d, want 1", summary.DoneToday)
	}
	if summary.CompletionPercent != 50 {
		t.Fatalf("CompletionPercent = %d, want 50", summary.CompletionPercent)
	}
	if summary.LongestStreak != 5 {
		t.Fatalf("LongestStreak = %d, want 5", summary.LongestStreak)
	}
	if len(summary.NeedsAttention) != 1 || summary.NeedsAttention[0].Name != "Run" {
		t.Fatalf("NeedsAttention = %#v, want Run only", summary.NeedsAttention)
	}
}
