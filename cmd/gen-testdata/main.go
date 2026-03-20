// gen-testdata generates a large ingest JSON payload for testing.
// Usage: go run ./cmd/gen-testdata > testdata/ingest_1000.json
package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"time"
)

var sources = []string{
	"Netflix",
	"Spotify",
	"Apple Music",
	"BBC Radio 1",
	"BBC Radio 2",
}

var roles = []string{"composer", "lyricist", "artist", "publisher"}

var adjectives = []string{
	"Blue", "Silent", "Golden", "Broken", "Electric", "Fading", "Lost",
	"Burning", "Frozen", "Hollow", "Crimson", "Distant", "Endless", "Falling",
	"Hidden", "Lonely", "Midnight", "Neon", "Open", "Quiet", "Rising",
	"Shining", "Tender", "Violet", "Wandering",
}

var nouns = []string{
	"Sky", "Road", "Heart", "Dream", "Fire", "Rain", "Light", "Storm",
	"Wave", "Star", "Moon", "River", "Shadow", "Wind", "Voice", "Song",
	"Night", "Dawn", "Shore", "Mountain", "Ocean", "Desert", "Forest",
	"Garden", "City",
}

var firstNames = []string{
	"Alice", "Bob", "Clara", "David", "Elena", "Frank", "Grace", "Henry",
	"Iris", "James", "Karen", "Liam", "Maya", "Noah", "Olivia", "Paul",
	"Quinn", "Rosa", "Sam", "Tara",
}

var lastNames = []string{
	"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller",
	"Davis", "Wilson", "Taylor", "Anderson", "Thomas", "Jackson", "White",
	"Harris", "Martin", "Thompson", "Young", "Allen", "King",
}

var publishers = []string{
	"Universal Music", "Sony Music", "Warner Music", "BMG Rights",
	"Kobalt Music", "SESAC", "ASCAP Publishing", "Chrysalis Music",
}

type ip struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

type usage struct {
	SourceName string `json:"source_name"`
	StartedAt  string `json:"started_at"`
	EndedAt    string `json:"ended_at"`
}

type work struct {
	Title           string  `json:"title"`
	DurationSeconds int     `json:"duration_seconds"`
	IceWorkKey      string  `json:"ice_work_key"`
	IPs             []ip    `json:"ips"`
	Usages          []usage `json:"usages"`
}

type payload struct {
	Works []work `json:"works"`
}

func main() {
	rng := rand.New(rand.NewSource(42))

	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	works := make([]work, 1000)
	for i := range works {
		title := fmt.Sprintf("%s %s",
			adjectives[rng.Intn(len(adjectives))],
			nouns[rng.Intn(len(nouns))],
		)
		// Append index to guarantee uniqueness for titles that collide.
		if i > 0 {
			title = fmt.Sprintf("%s %d", title, i+1)
		}

		durationSecs := 120 + rng.Intn(240) // 2–6 minutes

		ips := []ip{
			{
				Name: fmt.Sprintf("%s %s", firstNames[rng.Intn(len(firstNames))], lastNames[rng.Intn(len(lastNames))]),
				Role: "composer",
			},
			{
				Name: fmt.Sprintf("%s %s", firstNames[rng.Intn(len(firstNames))], lastNames[rng.Intn(len(lastNames))]),
				Role: "artist",
			},
			{
				Name: publishers[rng.Intn(len(publishers))],
				Role: "publisher",
			},
		}

		usages := make([]usage, len(sources))
		for j, src := range sources {
			// Spread plays across 2025, one per source per work.
			dayOffset := rng.Intn(365)
			hourOffset := rng.Intn(20)
			startedAt := base.Add(time.Duration(dayOffset)*24*time.Hour + time.Duration(hourOffset)*time.Hour)
			endedAt := startedAt.Add(time.Duration(durationSecs) * time.Second)
			usages[j] = usage{
				SourceName: src,
				StartedAt:  startedAt.Format(time.RFC3339),
				EndedAt:    endedAt.Format(time.RFC3339),
			}
		}

		works[i] = work{
			Title:           title,
			DurationSeconds: durationSecs,
			IceWorkKey:      fmt.Sprintf("ICE-%05d", i+1),
			IPs:             ips,
			Usages:          usages,
		}
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(payload{Works: works}); err != nil {
		fmt.Fprintf(os.Stderr, "encode: %v\n", err)
		os.Exit(1)
	}
}
