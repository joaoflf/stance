package services

import (
	"time"
)

type Lift struct {
	id       string
	date     time.Time
	liftType string
	weight   float32
	reps     int
}
