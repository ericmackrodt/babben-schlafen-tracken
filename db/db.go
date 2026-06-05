package db

import (
	"database/sql"
	_ "embed"
	"time"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

//go:embed schema.sql
var schema string

type Baby struct {
	ID          string
	Name        string
	DOB         string
	Pic         string
	LastAwoken  sql.NullInt64
}

type Sleep struct {
	ID        int64
	BabyID    string
	StartTime int64
	EndTime   sql.NullInt64
}

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path+"?_foreign_keys=on")
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	// migrate: add last_awoken if missing (no-op if already exists)
	db.Exec(`ALTER TABLE baby ADD COLUMN last_awoken INTEGER`)
	return db, nil
}

func GetBaby(db *sql.DB) (*Baby, error) {
	row := db.QueryRow(`SELECT id, name, dob, COALESCE(pic, ''), last_awoken FROM baby LIMIT 1`)
	var b Baby
	if err := row.Scan(&b.ID, &b.Name, &b.DOB, &b.Pic, &b.LastAwoken); err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &b, nil
}

func CreateBaby(db *sql.DB, name, dob, pic string, lastAwoken sql.NullInt64) error {
	id := uuid.NewString()
	_, err := db.Exec(
		`INSERT INTO baby (id, name, dob, pic, last_awoken) VALUES (?, ?, ?, ?, ?)`,
		id, name, dob, pic, lastAwoken,
	)
	return err
}

func GetSleepsAfter(db *sql.DB, babyID string, since int64) ([]Sleep, error) {
	rows, err := db.Query(
		`SELECT id, baby_id, start_time, end_time FROM sleep
		 WHERE baby_id = ? AND start_time >= ?
		 ORDER BY start_time ASC`,
		babyID, since,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Sleep
	for rows.Next() {
		var s Sleep
		if err := rows.Scan(&s.ID, &s.BabyID, &s.StartTime, &s.EndTime); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// GetSleepsOverlappingDay returns sleeps that overlap [dayStart, dayEnd) (epoch seconds).
func GetSleepsOverlappingDay(db *sql.DB, babyID string, dayStart, dayEnd int64) ([]Sleep, error) {
	rows, err := db.Query(
		`SELECT id, baby_id, start_time, end_time FROM sleep
		 WHERE baby_id = ?
		   AND start_time < ?
		   AND (end_time > ? OR end_time IS NULL)
		 ORDER BY start_time ASC`,
		babyID, dayEnd, dayStart,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Sleep
	for rows.Next() {
		var s Sleep
		if err := rows.Scan(&s.ID, &s.BabyID, &s.StartTime, &s.EndTime); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// GetSleepBefore returns the most recent sleep that ended before the given sleep started.
func GetSleepBefore(db *sql.DB, babyID string, sleepID int64) (*Sleep, error) {
	row := db.QueryRow(
		`SELECT id, baby_id, start_time, end_time FROM sleep
		 WHERE baby_id = ? AND id < ?
		 ORDER BY id DESC LIMIT 1`,
		babyID, sleepID,
	)
	var s Sleep
	if err := row.Scan(&s.ID, &s.BabyID, &s.StartTime, &s.EndTime); err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &s, nil
}

func GetLatestSleep(db *sql.DB, babyID string) (*Sleep, error) {
	row := db.QueryRow(`SELECT id, baby_id, start_time, end_time FROM sleep WHERE baby_id = ? ORDER BY id DESC LIMIT 1`, babyID)
	var s Sleep
	if err := row.Scan(&s.ID, &s.BabyID, &s.StartTime, &s.EndTime); err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &s, nil
}

func StartSleep(db *sql.DB, babyID string) error {
	_, err := db.Exec(`INSERT INTO sleep (baby_id, start_time) VALUES (?, ?)`, babyID, time.Now().Unix())
	return err
}

func StopSleep(db *sql.DB, sleepID int64) error {
	_, err := db.Exec(`UPDATE sleep SET end_time = ? WHERE id = ?`, time.Now().Unix(), sleepID)
	return err
}

func UpdateSleep(db *sql.DB, sleepID, startTime int64, endTime sql.NullInt64) error {
	if endTime.Valid {
		_, err := db.Exec(`UPDATE sleep SET start_time = ?, end_time = ? WHERE id = ?`, startTime, endTime.Int64, sleepID)
		return err
	}
	_, err := db.Exec(`UPDATE sleep SET start_time = ? WHERE id = ?`, startTime, sleepID)
	return err
}

func DeleteSleep(db *sql.DB, sleepID int64) error {
	_, err := db.Exec(`DELETE FROM sleep WHERE id = ?`, sleepID)
	return err
}
