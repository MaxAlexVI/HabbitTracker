package habit

import (
	"sort"
	"time"
)

func BuildHabitResponse(h Habit, day time.Time) HabitResponse {
	dateKey := day.Format(DateLayout)
	todayCheckin, ok := h.Checkins[dateKey]
	last30 := make([]DayStatus, 0, 30)
	for i := 29; i >= 0; i-- {
		d := day.AddDate(0, 0, -i)
		key := d.Format(DateLayout)
		last30 = append(last30, DayStatus{Date: key, Done: h.Checkins[key].Done})
	}

	response := HabitResponse{
		ID:             h.ID,
		Name:           h.Name,
		Description:    h.Description,
		Category:       h.Category,
		Color:          h.Color,
		WeeklyGoal:     h.WeeklyGoal,
		Active:         h.Active,
		CreatedAt:      h.CreatedAt,
		TodayDone:      ok && todayCheckin.Done,
		CurrentStreak:  CurrentStreak(h, day),
		BestStreak:     BestStreak(h),
		DoneThisWeek:   DoneThisWeek(h, day),
		CompletionRate: CompletionRate(h, day),
		Last30Days:     last30,
	}
	if ok {
		response.TodayCheckin = &todayCheckin
	}
	return response
}

func CurrentStreak(h Habit, day time.Time) int {
	streak := 0
	cursor := day
	if !h.Checkins[cursor.Format(DateLayout)].Done {
		cursor = cursor.AddDate(0, 0, -1)
	}
	for {
		if !h.Checkins[cursor.Format(DateLayout)].Done {
			return streak
		}
		streak++
		cursor = cursor.AddDate(0, 0, -1)
	}
}

func BestStreak(h Habit) int {
	if len(h.Checkins) == 0 {
		return 0
	}
	keys := make([]string, 0, len(h.Checkins))
	for key, checkin := range h.Checkins {
		if checkin.Done {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)

	best, current := 0, 0
	var previous time.Time
	for i, key := range keys {
		day, err := ParseDate(key)
		if err != nil {
			continue
		}
		if i == 0 || day.Equal(previous.AddDate(0, 0, 1)) {
			current++
		} else {
			current = 1
		}
		if current > best {
			best = current
		}
		previous = day
	}
	return best
}

func DoneThisWeek(h Habit, day time.Time) int {
	start := StartOfWeek(day)
	count := 0
	for i := 0; i < 7; i++ {
		if h.Checkins[start.AddDate(0, 0, i).Format(DateLayout)].Done {
			count++
		}
	}
	return count
}

func CompletionRate(h Habit, day time.Time) int {
	if h.CreatedAt.IsZero() {
		return 0
	}
	start := TruncateDate(h.CreatedAt)
	if start.After(day) {
		start = day
	}

	total, done := 0, 0
	for cursor := start; !cursor.After(day); cursor = cursor.AddDate(0, 0, 1) {
		total++
		if h.Checkins[cursor.Format(DateLayout)].Done {
			done++
		}
	}
	if total == 0 {
		return 0
	}
	return int(float64(done) / float64(total) * 100)
}

func StartOfWeek(day time.Time) time.Time {
	weekday := int(day.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	return TruncateDate(day).AddDate(0, 0, -(weekday - 1))
}

func TruncateDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func Today() time.Time {
	return TruncateDate(time.Now())
}

func ParseDate(value string) (time.Time, error) {
	day, err := time.ParseInLocation(DateLayout, value, time.Local)
	if err != nil {
		return time.Time{}, err
	}
	return TruncateDate(day), nil
}
