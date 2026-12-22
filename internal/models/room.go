package models

import "time"

// Room is one thread about one problem.
type Room struct {
	ID       int
	Name     string
	OpenedBy string
	OpenedAt time.Time
}
