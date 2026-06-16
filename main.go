package main

import (
	"embed"
	"log"
	"net/http"
	"os"
	"strings"

	"habittracker/internal/server"
	"habittracker/internal/store"
)

//go:embed static/*
var staticFiles embed.FS

func main() {
	dataPath := defaultString(os.Getenv("HABIT_DATA_PATH"), store.DefaultDataPath)
	port := defaultString(os.Getenv("PORT"), "8080")
	analyticsURL := defaultString(os.Getenv("ANALYTICS_URL"), "http://localhost:8081")

	habitStore, err := store.New(dataPath)
	if err != nil {
		log.Fatal(err)
	}

	addr := ":" + port
	log.Printf("Habits Service is running at http://localhost%s", addr)
	log.Printf("Analytics Service URL: %s", analyticsURL)
	if err := http.ListenAndServe(addr, server.New(habitStore, staticFiles, analyticsURL)); err != nil {
		log.Fatal(err)
	}
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
