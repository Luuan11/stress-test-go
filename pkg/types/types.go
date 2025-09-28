package types

import "time"

type RequestResult struct {
	StatusCode int
	Duration   time.Duration
	Error      error
}
