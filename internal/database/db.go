package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/Rtran04/metropulse/internal/wmata"
)

type DB struct {
	conn *sql.DB
}

// Prediction represents a stored train prediction
type Prediction struct {
	ID              int64
	CarCount        int
	Destination     string
	DestinationCode string
	DestinationName string
	TrainGroup      string
	Line            string
	LocationCode    string
	LocationName    string
	MinutesAway     string
	FetchedAt       time.Time
	CreatedAt       time.Time
}

// NewDB creates a new database connection
func NewDB(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// test connection
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{conn: conn}

	// Initialize schema
	if err := db.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return db, nil
}

// initSchema creates tables if they do not exist
func (db *DB) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS predictions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		car_count INTEGER,
		destination VARCHAR(50),
		destination_code VARCHAR(10),
		destination_name VARCHAR(100),
		train_group VARCHAR(10),
		line VARCHAR(10),
		location_code VARCHAR(10),
		location_name VARCHAR(100),
		minutes_away VARCHAR(10),
		fetched_at TIMESTAMP NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_line ON predictions(line);
	CREATE INDEX IF NOT EXISTS idx_location ON predictions(location_code);
	CREATE INDEX IF NOT EXISTS idx_fetched_at ON predictions(fetched_at);
	CREATE INDEX IF NOT EXISTS idx_line_location ON predictions(line, location_code);
	`

	_, err := db.conn.Exec(schema)
	return err
}

// SavePredictions saves train predictions to the database
func (db *DB) SavePredictions(predictions *wmata.PredictionsResponse) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO predictions (
			car_count, destination, destination_code, destination_name,
			train_group, line, location_code, location_name,
			minutes_away, fetched_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, train := range predictions.Trains {
		// parse car count (handle empty string)
		var carCount int
		if train.Car != "" {
			fmt.Sscanf(train.Car, "%d", &carCount)
		}

		_, err := stmt.Exec(
			carCount,
			train.Destination,
			train.DestinationCode,
			train.DestinationName,
			train.Group,
			train.Line,
			train.LocationCode,
			train.LocationName,
			train.Min,
			predictions.FetchedAt,
		)
		if err != nil {
			return fmt.Errorf("failed to execute statement: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// QueryOptions defines filters for querying predictions
type QueryOptions struct {
	Line         string
	LocationCode string
	StartTime    time.Time
	EndTime      time.Time
	Limit        int
}

// GetPredictions retrieves predictions with optional filters
func (db *DB) GetPredictions(opts QueryOptions) ([]*Prediction, error) {
	query := `
		SELECT id, car_count, destination, destination_code, destination_name,
		       train_group, line, location_code, location_name,
		       minutes_away, fetched_at, created_at
		FROM predictions
		WHERE 1=1
	`
	args := []interface{}{}

	if opts.Line != "" {
		query += " AND line = ?"
		args = append(args, opts.Line)
	}

	if opts.LocationCode != "" {
		query += " AND location_code = ?"
		args = append(args, opts.LocationCode)
	}

	if !opts.StartTime.IsZero() {
		query += " AND fetched_at >= ?"
		args = append(args, opts.StartTime)
	}

	if !opts.EndTime.IsZero() {
		query += " AND fetched_at <= ?"
		args = append(args, opts.EndTime)
	}

	query += " ORDER BY fetched_at DESC"

	if opts.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, opts.Limit)
	}

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query predictions: %w", err)
	}
	defer rows.Close()

	var predictions []*Prediction
	for rows.Next() {
		p := &Prediction{}
		err := rows.Scan(
			&p.ID, &p.CarCount, &p.Destination, &p.DestinationCode,
			&p.DestinationName, &p.TrainGroup, &p.Line,
			&p.LocationCode, &p.LocationName, &p.MinutesAway,
			&p.FetchedAt, &p.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan prediction: %w", err)
		}
		predictions = append(predictions, p)
	}

	return predictions, nil
}

// GetAverageWaitTime calculates average wait time for a line/station
func (db *DB) GetAverageWaitTime(line, locationCode string, since time.Time) (float64, error) {
	query := `
		SELECT AVG(CAST(minutes_away AS REAL))
		FROM predictions
		WHERE line = ? 
		  AND location_code = ?
		  AND fetched_at >= ?
		  AND minutes_away NOT IN ('ARR', 'BRD', '')
		  AND CAST(minutes_away AS REAL) > 0
	`

	var avg sql.NullFloat64
	err := db.conn.QueryRow(query, line, locationCode, since).Scan(&avg)
	if err != nil {
		return 0, fmt.Errorf("failed to calculate average: %w", err)
	}

	if !avg.Valid {
		return 0, nil
	}

	return avg.Float64, nil
}

// GetTrainCount returns count of trains for a line in time range
func (db *DB) GetTrainCount(line string, start, end time.Time) (int, error) {
	query := `
		SELECT COUNT(DISTINCT id)
		FROM predictions
		WHERE line = ?
		  AND fetched_at >= ?
		  AND fetched_at <= ?
	`

	var count int
	err := db.conn.QueryRow(query, line, start, end).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count trains: %w", err)
	}

	return count, nil
}

// GetLineStats returns statistics for a specific line
func (db *DB) GetLineStats(line string, since time.Time) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total predictions
	var total int
	err := db.conn.QueryRow(`
		SELECT COUNT(*) FROM predictions 
		WHERE line = ? AND fetched_at >= ?
	`, line, since).Scan(&total)
	if err != nil {
		return nil, err
	}
	stats["total_predictions"] = total

	// Average wait time
	avgWait, err := db.GetAverageWaitTime(line, "", since)
	if err != nil {
		return nil, err
	}
	stats["avg_wait_minutes"] = avgWait

	// Unique stations
	var stationCount int
	err = db.conn.QueryRow(`
		SELECT COUNT(DISTINCT location_code) 
		FROM predictions 
		WHERE line = ? AND fetched_at >= ?
	`, line, since).Scan(&stationCount)
	if err != nil {
		return nil, err
	}
	stats["unique_stations"] = stationCount

	return stats, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.conn.Close()
}