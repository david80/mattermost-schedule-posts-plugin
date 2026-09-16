package main

import "time"

const (
	TargetTypeChannel = "channel"
	TargetTypeDM      = "dm"

	StatusPending   = "pending"
	StatusSent      = "sent"
	StatusCancelled = "cancelled"
)

// ScheduledPost represents a post scheduled to be sent in the future.
type ScheduledPost struct {
	ID              string `json:"id"`
	CreatorID       string `json:"creator_id"`
	CreatorUsername string `json:"creator_username"`
	TargetType      string `json:"target_type"` // "channel" or "dm"
	TargetID        string `json:"target_id"`   // Channel ID or Target User ID
	TargetName      string `json:"target_name"` // Channel name or Target username for display
	Message         string `json:"message"`
	ScheduledAt     int64  `json:"scheduled_at"` // Unix timestamp in seconds
	CreatedAt       int64  `json:"created_at"`   // Unix timestamp in seconds
	Status          string `json:"status"`
}

// ScheduledTimeFormatted returns a human-readable string of scheduled time.
func (p *ScheduledPost) ScheduledTimeFormatted() string {
	t := time.Unix(p.ScheduledAt, 0)
	return t.Format("2006-01-02 15:04:05")
}
