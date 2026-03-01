package types

import "time"

type Duty struct {
	DutyName  string    `json:"dutyName"`
	StartTime time.Time `json:"starTime"`
	EndTime   time.Time `json:"endTime"`
}
