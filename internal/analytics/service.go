package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"habittracker/internal/habit"
)

type Service struct {
	habitsURL  string
	httpClient *http.Client
}

func NewService(habitsURL string) *Service {
	return &Service{
		habitsURL:  strings.TrimRight(habitsURL, "/"),
		httpClient: &http.Client{Timeout: 4 * time.Second},
	}
}

func (s *Service) Summary(ctx context.Context, day time.Time) (habit.SummaryResponse, error) {
	habits, err := s.fetchHabits(ctx, day)
	if err != nil {
		return habit.SummaryResponse{}, err
	}
	return BuildSummary(day, habits), nil
}

func (s *Service) fetchHabits(ctx context.Context, day time.Time) ([]habit.HabitResponse, error) {
	target, err := url.Parse(s.habitsURL + "/api/habits")
	if err != nil {
		return nil, fmt.Errorf("invalid habits service URL: %w", err)
	}
	query := target.Query()
	query.Set("date", day.Format(habit.DateLayout))
	target.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create habits request: %w", err)
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call habits service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("habits service returned %s", resp.Status)
	}

	var habits []habit.HabitResponse
	if err := json.NewDecoder(resp.Body).Decode(&habits); err != nil {
		return nil, fmt.Errorf("decode habits response: %w", err)
	}
	return habits, nil
}

func BuildSummary(day time.Time, habits []habit.HabitResponse) habit.SummaryResponse {
	response := habit.SummaryResponse{Date: day.Format(habit.DateLayout), TotalHabits: len(habits)}

	for _, item := range habits {
		if item.TodayDone {
			response.DoneToday++
		}
		if item.CurrentStreak > response.LongestStreak {
			response.LongestStreak = item.CurrentStreak
		}
		if !item.TodayDone && (item.CurrentStreak == 0 || item.DoneThisWeek < item.WeeklyGoal) {
			response.NeedsAttention = append(response.NeedsAttention, item)
		}
	}
	if response.TotalHabits > 0 {
		response.CompletionPercent = int(float64(response.DoneToday) / float64(response.TotalHabits) * 100)
	}
	sort.Slice(response.NeedsAttention, func(i, j int) bool {
		return response.NeedsAttention[i].CurrentStreak < response.NeedsAttention[j].CurrentStreak
	})
	if len(response.NeedsAttention) > 3 {
		response.NeedsAttention = response.NeedsAttention[:3]
	}
	return response
}
