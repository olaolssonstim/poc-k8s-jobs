package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"

	"poc-k8s-jobs/models"
	"poc-k8s-jobs/store"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN is required")
	}

	database, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("sql.Open: %v", err)
	}
	defer database.Close()

	if err := database.Ping(); err != nil {
		log.Fatalf("db.Ping: %v", err)
	}

	st := store.New(database)

	usagesBySource, err := st.UnreportedUsagesBySource()
	if err != nil {
		log.Fatalf("UnreportedUsagesBySource: %v", err)
	}

	if len(usagesBySource) == 0 {
		log.Println("no unreported usages, nothing to do")
		return
	}

	var failed int
	for sourceID, usages := range usagesBySource {
		if err := processSource(st, sourceID, usages); err != nil {
			log.Printf("source %d: %v", sourceID, err)
			failed++
		}
	}

	if failed > 0 {
		log.Fatalf("failed to process %d source(s)", failed)
	}
	log.Println("done")
}

func processSource(st *store.Store, sourceID int, usages []models.Usage) error {
	src, err := st.GetSource(sourceID)
	if err != nil {
		return fmt.Errorf("get source: %w", err)
	}

	var (
		minStart   = usages[0].StartedAt
		maxEnd     = usages[0].EndedAt
		totalValue float64
		usageIDs   []int
		values     []float64
	)

	for _, u := range usages {
		if u.StartedAt.Before(minStart) {
			minStart = u.StartedAt
		}
		if u.EndedAt.After(maxEnd) {
			maxEnd = u.EndedAt
		}

		work, err := st.GetWork(u.WorkID)
		if err != nil {
			return fmt.Errorf("get work %d: %w", u.WorkID, err)
		}

		value := (float64(work.DurationSeconds) / 3600.0) * src.ValueMultiplier
		totalValue += value
		usageIDs = append(usageIDs, u.ID)
		values = append(values, value)
	}

	startDate := truncateToDay(minStart)
	endDate := truncateToDay(maxEnd)

	log.Printf("source %q: %d usages, total value %.4f, period %s – %s",
		src.Name, len(usages), totalValue,
		startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))

	return st.CreateReportWithRows(sourceID, startDate, endDate, totalValue, usageIDs, values)
}

func truncateToDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
