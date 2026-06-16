package habit

import "time"

const DateLayout = "2006-01-02"

type AppData struct {
	Habits    []Habit   `json:"habits"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Habit struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Category    string             `json:"category"`
	Color       string             `json:"color"`
	WeeklyGoal  int                `json:"weekly_goal"`
	Active      bool               `json:"active"`
	CreatedAt   time.Time          `json:"created_at"`
	Checkins    map[string]Checkin `json:"checkins"`
}

type Checkin struct {
	Date string `json:"date"`
	Done bool   `json:"done"`
	Mood string `json:"mood,omitempty"`
	Note string `json:"note,omitempty"`
}

type HabitResponse struct {
	ID             string      `json:"id"`
	Name           string      `json:"name"`
	Description    string      `json:"description"`
	Category       string      `json:"category"`
	Color          string      `json:"color"`
	WeeklyGoal     int         `json:"weekly_goal"`
	Active         bool        `json:"active"`
	CreatedAt      time.Time   `json:"created_at"`
	TodayDone      bool        `json:"today_done"`
	CurrentStreak  int         `json:"current_streak"`
	BestStreak     int         `json:"best_streak"`
	DoneThisWeek   int         `json:"done_this_week"`
	CompletionRate int         `json:"completion_rate"`
	Last30Days     []DayStatus `json:"last_30_days"`
	TodayCheckin   *Checkin    `json:"today_checkin,omitempty"`
}

type DayStatus struct {
	Date string `json:"date"`
	Done bool   `json:"done"`
}

type SummaryResponse struct {
	Date              string          `json:"date"`
	TotalHabits       int             `json:"total_habits"`
	DoneToday         int             `json:"done_today"`
	CompletionPercent int             `json:"completion_percent"`
	LongestStreak     int             `json:"longest_streak"`
	NeedsAttention    []HabitResponse `json:"needs_attention"`
}
