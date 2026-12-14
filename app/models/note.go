package models

import (
	"time"
)

type Note struct {
	ID		int
	Message		string
	Time_Created	time.Time
	Time_Updated	time.Time
	Dash_ID		int
}
