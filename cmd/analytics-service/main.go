package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"habittracker/internal/analytics"
	"habittracker/internal/analyticsserver"
)

func main() {
	port := defaultString(os.Getenv("PORT"), "8081")
	habitsURL := defaultString(os.Getenv("HABITS_URL"), "http://localhost:8080")

	service := analytics.NewService(habitsURL)
	addr := ":" + port
	log.Printf("Analytics Service is running at http://localhost%s", addr)
	log.Printf("Habits Service URL: %s", habitsURL)
	if err := http.ListenAndServe(addr, analyticsserver.New(service)); err != nil {
		log.Fatal(err)
	}
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
