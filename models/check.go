package models

import "time"

type Check struct {
	ID			int
	URL			string
	StatusCode	int
	ResponseMs	int64
	CheckedAt	time.Time
}
