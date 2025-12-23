package events

import (
	"time"
)

type Event struct {
	Timestamp time.Time
	Level     Level
	Message   string
	Fields    map[string]any
	Raw       []byte
	ParseErr  error
}
