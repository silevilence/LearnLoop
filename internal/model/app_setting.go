package model

import "time"

// AppSetting provides a persisted home for application-level preferences.
// Domain models join this migration list as each feature is introduced.
type AppSetting struct {
	Key       string `gorm:"primaryKey;size:128"`
	Value     string `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
