package ingest

import "time"

// SetClock replaces the clock s warns by.
func SetClock(s *Service, now func() time.Time) { s.now = now }
