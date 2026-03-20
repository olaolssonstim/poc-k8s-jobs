package store

import (
	"database/sql"
	"fmt"
	"time"

	"poc-k8s-jobs/models"
)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) UpsertWork(title string, durationSeconds int, iceWorkKey string) (int, error) {
	var id int
	err := s.db.QueryRow(`
		INSERT INTO works (title, duration_seconds, ice_work_key)
		VALUES ($1, $2, $3)
		ON CONFLICT (ice_work_key) DO UPDATE
			SET title = EXCLUDED.title,
			    duration_seconds = EXCLUDED.duration_seconds
		RETURNING id
	`, title, durationSeconds, iceWorkKey).Scan(&id)
	return id, err
}

func (s *Store) UpsertIP(name, role string) (int, error) {
	var id int
	err := s.db.QueryRow(`
		INSERT INTO ips (name, role)
		VALUES ($1, $2)
		ON CONFLICT (name, role) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`, name, role).Scan(&id)
	return id, err
}

func (s *Store) LinkWorkIP(workID, ipID int) error {
	_, err := s.db.Exec(`
		INSERT INTO work_ips (work_id, ip_id) VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, workID, ipID)
	return err
}

func (s *Store) UpsertUsage(workID, sourceID int, startedAt, endedAt time.Time) error {
	_, err := s.db.Exec(`
		INSERT INTO usages (work_id, source_id, started_at, ended_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (work_id, source_id, started_at) DO NOTHING
	`, workID, sourceID, startedAt, endedAt)
	return err
}

func (s *Store) GetSourceByName(name string) (*models.Source, error) {
	src := &models.Source{}
	err := s.db.QueryRow(`
		SELECT id, type, name, value_multiplier FROM sources WHERE name = $1
	`, name).Scan(&src.ID, &src.Type, &src.Name, &src.ValueMultiplier)
	if err != nil {
		return nil, err
	}
	return src, nil
}

func (s *Store) GetSource(id int) (*models.Source, error) {
	src := &models.Source{}
	err := s.db.QueryRow(`
		SELECT id, type, name, value_multiplier FROM sources WHERE id = $1
	`, id).Scan(&src.ID, &src.Type, &src.Name, &src.ValueMultiplier)
	return src, err
}

func (s *Store) GetWork(id int) (*models.Work, error) {
	w := &models.Work{}
	err := s.db.QueryRow(`
		SELECT id, title, duration_seconds, ice_work_key FROM works WHERE id = $1
	`, id).Scan(&w.ID, &w.Title, &w.DurationSeconds, &w.IceWorkKey)
	return w, err
}

// UnreportedUsagesBySource returns all usages not yet linked to a report_row,
// grouped by source_id.
func (s *Store) UnreportedUsagesBySource() (map[int][]models.Usage, error) {
	rows, err := s.db.Query(`
		SELECT u.id, u.work_id, u.source_id, u.started_at, u.ended_at
		FROM usages u
		WHERE NOT EXISTS (
			SELECT 1 FROM report_rows rr WHERE rr.usage_id = u.id
		)
		ORDER BY u.source_id, u.started_at
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int][]models.Usage)
	for rows.Next() {
		var u models.Usage
		if err := rows.Scan(&u.ID, &u.WorkID, &u.SourceID, &u.StartedAt, &u.EndedAt); err != nil {
			return nil, err
		}
		result[u.SourceID] = append(result[u.SourceID], u)
	}
	return result, rows.Err()
}

// CreateReportWithRows creates a report and its rows in a single transaction.
// Uses ON CONFLICT upsert so re-runs are idempotent.
func (s *Store) CreateReportWithRows(
	sourceID int,
	startDate, endDate time.Time,
	totalValue float64,
	usageIDs []int,
	values []float64,
) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var reportID int
	err = tx.QueryRow(`
		INSERT INTO reports (source_id, start_date, end_date, total_value)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (source_id, start_date, end_date) DO UPDATE
			SET total_value = EXCLUDED.total_value
		RETURNING id
	`, sourceID, startDate, endDate, totalValue).Scan(&reportID)
	if err != nil {
		return fmt.Errorf("upsert report: %w", err)
	}

	for i, usageID := range usageIDs {
		_, err = tx.Exec(`
			INSERT INTO report_rows (report_id, usage_id, value)
			VALUES ($1, $2, $3)
			ON CONFLICT (report_id, usage_id) DO NOTHING
		`, reportID, usageID, values[i])
		if err != nil {
			return fmt.Errorf("insert report_row usage %d: %w", usageID, err)
		}
	}

	return tx.Commit()
}
