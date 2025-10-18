package domain

import (
	"errors"
	"time"
)

// QueryParams represents the parameters for querying measurements
type QueryParams struct {
	ControllerID *string    `json:"id_controller,omitempty"`
	StartTime    *time.Time `json:"start_time,omitempty"`
	EndTime      *time.Time `json:"end_time,omitempty"`
	Limit        *int       `json:"limit,omitempty"`
	Interval     *string    `json:"interval,omitempty"`
}

// NewQueryParams creates a new QueryParams instance with validation
func NewQueryParams(controllerID *string, startTime, endTime *time.Time, limit *int, interval *string) (*QueryParams, error) {
	params := &QueryParams{
		ControllerID: controllerID,
		StartTime:    startTime,
		EndTime:      endTime,
		Limit:        limit,
		Interval:     interval,
	}

	if err := params.Validate(); err != nil {
		return nil, err
	}

	return params, nil
}

// Validate performs validation on query parameters
func (q *QueryParams) Validate() error {
	// Validate time range
	if q.StartTime != nil && q.EndTime != nil {
		if q.StartTime.After(*q.EndTime) {
			return errors.New("start time cannot be after end time")
		}
	}

	// Validate limit
	if q.Limit != nil && *q.Limit <= 0 {
		return errors.New("limit must be greater than 0")
	}

	// Validate interval format
	if q.Interval != nil {
		validIntervals := map[string]bool{
			"1m": true, "5m": true, "10m": true, "15m": true, "30m": true,
			"1h": true, "2h": true, "6h": true, "12h": true,
			"1d": true, "7d": true, "30d": true,
		}
		if !validIntervals[*q.Interval] {
			return errors.New("invalid interval format. Valid intervals: 1m, 5m, 10m, 15m, 30m, 1h, 2h, 6h, 12h, 1d, 7d, 30d")
		}
	}

	return nil
}
