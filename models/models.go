package models

import "time"

type Work struct {
	ID              int
	Title           string
	DurationSeconds int
	IceWorkKey      string
}

type IP struct {
	ID   int
	Name string
	Role string
}

type Source struct {
	ID              int
	Type            string
	Name            string
	ValueMultiplier float64
}

type Usage struct {
	ID        int
	WorkID    int
	SourceID  int
	StartedAt time.Time
	EndedAt   time.Time
}

type Report struct {
	ID         int
	SourceID   int
	StartDate  time.Time
	EndDate    time.Time
	TotalValue float64
}

type ReportRow struct {
	ID       int
	ReportID int
	UsageID  int
	Value    float64
}
