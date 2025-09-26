package models

import (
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

type LiftModel struct{}

func (liftModel *LiftModel) GetLatest() ([]Lift, error) {

	return []Lift{
		// Today
		{Id: "1", CreatedAt: time.Now().Add(-2 * time.Hour), LiftType: Snatch, Weight: 62.5, Reps: 1},
		{Id: "2", CreatedAt: time.Now().Add(-1 * time.Hour), LiftType: CleanJerk, Weight: 82.5, Reps: 1},
		{Id: "3", CreatedAt: time.Now().Add(-30 * time.Minute), LiftType: FrontSquat, Weight: 95.0, Reps: 3},

		// Yesterday
		{Id: "4", CreatedAt: time.Now().Add(-1*24*time.Hour - 6*time.Hour), LiftType: Snatch, Weight: 60.0, Reps: 1},
		{Id: "5", CreatedAt: time.Now().Add(-1*24*time.Hour - 5*time.Hour), LiftType: Snatch, Weight: 65.0, Reps: 1},
		{Id: "6", CreatedAt: time.Now().Add(-1*24*time.Hour - 4*time.Hour), LiftType: Clean, Weight: 75.0, Reps: 1},
		{Id: "7", CreatedAt: time.Now().Add(-1*24*time.Hour - 3*time.Hour), LiftType: Deadlift, Weight: 125.0, Reps: 5},

		// 2 days ago - single lift
		{Id: "8", CreatedAt: time.Now().Add(-2 * 24 * time.Hour), LiftType: CleanJerk, Weight: 80.0, Reps: 1},

		// 3 days ago
		{Id: "9", CreatedAt: time.Now().Add(-3*24*time.Hour - 2*time.Hour), LiftType: Snatch, Weight: 67.5, Reps: 1},
		{Id: "10", CreatedAt: time.Now().Add(-3*24*time.Hour - 1*time.Hour), LiftType: Clean, Weight: 77.5, Reps: 1},
		{Id: "11", CreatedAt: time.Now().Add(-3*24*time.Hour - 30*time.Minute), LiftType: CleanJerk, Weight: 85.0, Reps: 1},

		// 4 days ago - single lift
		{Id: "12", CreatedAt: time.Now().Add(-4 * 24 * time.Hour), LiftType: Deadlift, Weight: 130.0, Reps: 3},

		// 5 days ago
		{Id: "13", CreatedAt: time.Now().Add(-5*24*time.Hour - 3*time.Hour), LiftType: Snatch, Weight: 65.0, Reps: 1},
		{Id: "14", CreatedAt: time.Now().Add(-5*24*time.Hour - 1*time.Hour), LiftType: FrontSquat, Weight: 85.0, Reps: 5},

		// 6 days ago - single lift
		{Id: "15", CreatedAt: time.Now().Add(-6*24*time.Hour - 2*time.Hour), LiftType: Clean, Weight: 72.5, Reps: 1},

		// 7 days ago - single lift
		{Id: "16", CreatedAt: time.Now().Add(-7 * 24 * time.Hour), LiftType: Snatch, Weight: 70.0, Reps: 1},
	}, nil

}
