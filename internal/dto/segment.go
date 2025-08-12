package dto

import "time"

type SegmentName = string

type Segment struct {
	Name        SegmentName `json:"name"`
	Description string      `json:"description"`
	CreatedAt   time.Time   `json:"created_at,omitempty"`
	UpdatedAt   time.Time   `json:"updated_at,omitempty"`
}
