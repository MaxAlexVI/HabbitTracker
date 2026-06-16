package store

import (
	"path/filepath"
	"testing"

	"habittracker/internal/habit"
)

func TestCreateHabitDefaults(t *testing.T) {
	store, err := New(filepath.Join(t.TempDir(), "habits.json"))
	if err != nil {
		t.Fatal(err)
	}

	item, err := store.CreateHabit(habit.Habit{Name: "  Read  "})
	if err != nil {
		t.Fatal(err)
	}

	if item.Name != "Read" {
		t.Fatalf("Name = %q, want Read", item.Name)
	}
	if item.WeeklyGoal != 7 {
		t.Fatalf("WeeklyGoal = %d, want 7", item.WeeklyGoal)
	}
	if item.Color == "" || item.Category == "" {
		t.Fatalf("expected default color and category, got color=%q category=%q", item.Color, item.Category)
	}
}

func TestDeleteHabitRemovesItFromStore(t *testing.T) {
	store, err := New(filepath.Join(t.TempDir(), "habits.json"))
	if err != nil {
		t.Fatal(err)
	}

	item, err := store.CreateHabit(habit.Habit{Name: "Temporary"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteHabit(item.ID); err != nil {
		t.Fatal(err)
	}

	habits := store.ListHabits(habit.Today())
	if len(habits) != 0 {
		t.Fatalf("len(ListHabits()) = %d, want 0", len(habits))
	}
}
