package models

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
	"time"
)

type Lift struct {
	Id        string
	CreatedAt time.Time
	LiftType  string
	Weight    float64
	Reps      int
}

const (
	Snatch     = "Snatch"
	Clean      = "Clean"
	CleanJerk  = "Clean & Jerk"
	Deadlift   = "Deadlift"
	FrontSquat = "Front Squat"
)

type LiftModel struct {
	DB *sql.DB
}

func (liftModel *LiftModel) GetLatest(size int) ([]Lift, error) {
	stmt := `SELECT id, created_at, lift_type, weight, reps
			FROM lifts 
			ORDER BY created_at DESC 
			LIMIT ?;`

	rows, err := liftModel.DB.Query(stmt, size)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var lifts []Lift

	for rows.Next() {
		var l Lift

		err = rows.Scan(&l.Id, &l.CreatedAt, &l.LiftType, &l.Weight, &l.Reps)
		if err != nil {
			return nil, err
		}

		lifts = append(lifts, l)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return lifts, nil
}
