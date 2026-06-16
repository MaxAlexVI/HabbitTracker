package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"habittracker/internal/apierr"
	"habittracker/internal/habit"
)

const DefaultDataPath = "data/habits.json"

type Store struct {
	mu   sync.RWMutex
	path string
	data habit.AppData
}

func New(path string) (*Store, error) {
	store := &Store{path: path}
	if err := store.load(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *Store) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	file, err := os.Open(s.path)
	if errors.Is(err, os.ErrNotExist) {
		s.data = habit.AppData{Habits: []habit.Habit{}, UpdatedAt: time.Now().UTC()}
		return s.saveLocked()
	}
	if err != nil {
		return fmt.Errorf("open data file: %w", err)
	}

	if err := json.NewDecoder(file).Decode(&s.data); err != nil {
		file.Close()
		return fmt.Errorf("decode data file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close data file: %w", err)
	}
	if s.data.Habits == nil {
		s.data.Habits = []habit.Habit{}
	}

	activeHabits := make([]habit.Habit, 0, len(s.data.Habits))
	removedInactive := false
	for i := range s.data.Habits {
		if s.data.Habits[i].Checkins == nil {
			s.data.Habits[i].Checkins = map[string]habit.Checkin{}
		}
		if s.data.Habits[i].WeeklyGoal == 0 {
			s.data.Habits[i].WeeklyGoal = 7
		}
		if !s.data.Habits[i].Active {
			removedInactive = true
			continue
		}
		activeHabits = append(activeHabits, s.data.Habits[i])
	}
	if removedInactive {
		s.data.Habits = activeHabits
		return s.saveLocked()
	}
	return nil
}

func (s *Store) saveLocked() error {
	s.data.UpdatedAt = time.Now().UTC()

	tempPath := s.path + ".tmp"
	file, err := os.Create(tempPath)
	if err != nil {
		return fmt.Errorf("create temp data file: %w", err)
	}

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(s.data); err != nil {
		file.Close()
		return fmt.Errorf("encode data file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close temp data file: %w", err)
	}
	return replaceFile(tempPath, s.path)
}

func replaceFile(tempPath, targetPath string) error {
	backupPath := targetPath + ".bak"
	_ = os.Remove(backupPath)

	if err := os.Rename(targetPath, backupPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("backup data file: %w", err)
	}
	if err := os.Rename(tempPath, targetPath); err != nil {
		_ = os.Rename(backupPath, targetPath)
		return fmt.Errorf("replace data file: %w", err)
	}
	_ = os.Remove(backupPath)
	return nil
}

func (s *Store) ListHabits(day time.Time) []habit.HabitResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]habit.HabitResponse, 0, len(s.data.Habits))
	for _, item := range s.data.Habits {
		out = append(out, habit.BuildHabitResponse(item, day))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].TodayDone != out[j].TodayDone {
			return !out[i].TodayDone
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

func (s *Store) CreateHabit(input habit.Habit) (habit.HabitResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return habit.HabitResponse{}, apierr.BadRequest("habit name is required")
	}

	item := habit.Habit{
		ID:          newID(),
		Name:        name,
		Description: strings.TrimSpace(input.Description),
		Category:    defaultString(strings.TrimSpace(input.Category), "Personal"),
		Color:       normalizeColor(input.Color),
		WeeklyGoal:  clamp(input.WeeklyGoal, 1, 7, 7),
		Active:      true,
		CreatedAt:   time.Now().UTC(),
		Checkins:    map[string]habit.Checkin{},
	}

	s.data.Habits = append(s.data.Habits, item)
	if err := s.saveLocked(); err != nil {
		return habit.HabitResponse{}, err
	}
	return habit.BuildHabitResponse(item, habit.Today()), nil
}

func (s *Store) UpdateHabit(id string, input habit.Habit) (habit.HabitResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	index := s.findHabitIndex(id)
	if index < 0 {
		return habit.HabitResponse{}, apierr.NotFound("habit not found")
	}
	if strings.TrimSpace(input.Name) == "" {
		return habit.HabitResponse{}, apierr.BadRequest("habit name is required")
	}

	item := &s.data.Habits[index]
	item.Name = strings.TrimSpace(input.Name)
	item.Description = strings.TrimSpace(input.Description)
	item.Category = defaultString(strings.TrimSpace(input.Category), "Personal")
	item.Color = normalizeColor(input.Color)
	item.WeeklyGoal = clamp(input.WeeklyGoal, 1, 7, 7)

	if err := s.saveLocked(); err != nil {
		return habit.HabitResponse{}, err
	}
	return habit.BuildHabitResponse(*item, habit.Today()), nil
}

func (s *Store) DeleteHabit(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	index := s.findHabitIndex(id)
	if index < 0 {
		return apierr.NotFound("habit not found")
	}

	s.data.Habits = append(s.data.Habits[:index], s.data.Habits[index+1:]...)
	return s.saveLocked()
}

func (s *Store) SetCheckin(id string, input habit.Checkin) (habit.HabitResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	index := s.findHabitIndex(id)
	if index < 0 {
		return habit.HabitResponse{}, apierr.NotFound("habit not found")
	}

	day, err := habit.ParseDate(defaultString(input.Date, habit.Today().Format(habit.DateLayout)))
	if err != nil {
		return habit.HabitResponse{}, apierr.BadRequest("invalid date")
	}
	dateKey := day.Format(habit.DateLayout)

	item := &s.data.Habits[index]
	if item.Checkins == nil {
		item.Checkins = map[string]habit.Checkin{}
	}
	if input.Done {
		item.Checkins[dateKey] = habit.Checkin{
			Date: dateKey,
			Done: true,
			Mood: strings.TrimSpace(input.Mood),
			Note: strings.TrimSpace(input.Note),
		}
	} else {
		delete(item.Checkins, dateKey)
	}

	if err := s.saveLocked(); err != nil {
		return habit.HabitResponse{}, err
	}
	return habit.BuildHabitResponse(*item, day), nil
}

func (s *Store) findHabitIndex(id string) int {
	for i := range s.data.Habits {
		if s.data.Habits[i].ID == id {
			return i
		}
	}
	return -1
}

func newID() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(buf)
}

func normalizeColor(color string) string {
	color = strings.TrimSpace(color)
	if color == "" {
		return "#2f7df6"
	}
	if !strings.HasPrefix(color, "#") {
		color = "#" + color
	}
	if len(color) != 7 {
		return "#2f7df6"
	}
	return color
}

func clamp(value, minValue, maxValue, fallback int) int {
	if value == 0 {
		return fallback
	}
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
