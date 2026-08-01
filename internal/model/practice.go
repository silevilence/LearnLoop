package model

import "time"

const (
	PracticeTypeTable   = "table"
	PracticeTypeOffline = "offline"

	FrequencyDaily      = "daily"
	FrequencyWeekly     = "weekly"
	FrequencyMonthly    = "monthly"
	FrequencyCron       = "cron"
	FrequencyEbbinghaus = "ebbinghaus"

	PracticeInstancePending   = "pending"
	PracticeInstanceCompleted = "completed"
	PracticeInstanceIgnored   = "ignored"

	TimerRunning = "running"
	TimerPaused  = "paused"
	TimerEnded   = "ended"

	PassingAccuracy     = "accuracy"
	PassingCorrectCount = "correct_count"
	PassingErrorCount   = "error_count"

	PracticeFileDocument    = "document"
	PracticeFileResultImage = "result_image"
	PracticeFileQuestion    = "question"
	PracticeFileAnswer      = "answer"
)

// Practice is the type-extensible definition attached to one study task.
// Type-specific settings are stored as JSON so a new kind does not require
// changing the scheduling, timer, history, or resource-association framework.
type Practice struct {
	ID                   string    `gorm:"primaryKey;size:36" json:"id"`
	TaskID               string    `gorm:"not null;size:36;index" json:"taskId"`
	Title                string    `gorm:"not null;size:200" json:"title"`
	Type                 string    `gorm:"not null;size:24;index" json:"type"`
	FrequencyJSON        string    `gorm:"not null;default:'{}'" json:"frequencyJson"`
	PendingFrequencyJSON string    `gorm:"not null;default:''" json:"pendingFrequencyJson,omitempty"`
	PendingFrequencyDate string    `gorm:"not null;size:10;default:''" json:"pendingFrequencyDate,omitempty"`
	PendingFrequencyNote string    `gorm:"not null;size:500;default:''" json:"pendingFrequencyNote,omitempty"`
	TableJSON            string    `gorm:"not null;default:'{}'" json:"tableJson"`
	PassingMode          string    `gorm:"not null;size:24;default:'accuracy'" json:"passingMode"`
	PassingValue         int       `gorm:"not null;default:80" json:"passingValue"`
	ReviewStep           int       `gorm:"not null;default:0" json:"reviewStep"`
	NextDueDate          string    `gorm:"not null;size:10;default:'';index" json:"nextDueDate"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
}

// PracticeAssociation allows a practice to be linked with zero or more
// materials or notes without making either resource own the relationship.
type PracticeAssociation struct {
	ID           string    `gorm:"primaryKey;size:36" json:"id"`
	PracticeID   string    `gorm:"not null;size:36;index" json:"practiceId"`
	ResourceType string    `gorm:"not null;size:24" json:"resourceType"`
	ResourceID   string    `gorm:"not null;size:36;index" json:"resourceId"`
	CreatedAt    time.Time `json:"createdAt"`
}

type PracticeFrequencyChange struct {
	ID            string    `gorm:"primaryKey;size:36" json:"id"`
	PracticeID    string    `gorm:"not null;size:36;index" json:"practiceId"`
	FrequencyJSON string    `gorm:"not null" json:"frequencyJson"`
	Note          string    `gorm:"not null;size:500" json:"note"`
	EffectiveDate string    `gorm:"not null;size:10" json:"effectiveDate"`
	CreatedAt     time.Time `json:"createdAt"`
}

// PracticeInstance is one scheduled (or manually rearranged) attempt.
type PracticeInstance struct {
	ID             string     `gorm:"primaryKey;size:36" json:"id"`
	PracticeID     string     `gorm:"not null;size:36;uniqueIndex:idx_practice_scheduled_date" json:"practiceId"`
	ScheduledDate  string     `gorm:"not null;size:10;uniqueIndex:idx_practice_scheduled_date;index" json:"scheduledDate"`
	Status         string     `gorm:"not null;size:24;index" json:"status"`
	StartedAt      *time.Time `json:"startedAt,omitempty"`
	EndedAt        *time.Time `json:"endedAt,omitempty"`
	TimerStatus    string     `gorm:"not null;size:24;default:''" json:"timerStatus,omitempty"`
	TimerStartedAt *time.Time `json:"timerStartedAt,omitempty"`
	ActiveSeconds  int64      `gorm:"not null;default:0" json:"activeSeconds"`
	ResultJSON     string     `gorm:"not null;default:''" json:"resultJson,omitempty"`
	QuestionJSON   string     `gorm:"not null;default:''" json:"questionJson,omitempty"`
	CorrectCount   int        `gorm:"not null;default:0" json:"correctCount"`
	TotalCount     int        `gorm:"not null;default:0" json:"totalCount"`
	Passed         *bool      `json:"passed,omitempty"`
	CompletionNote string     `gorm:"not null;default:''" json:"completionNote"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

type PracticeFile struct {
	ID          string    `gorm:"primaryKey;size:36" json:"id"`
	PracticeID  string    `gorm:"not null;size:36;index" json:"practiceId"`
	InstanceID  string    `gorm:"not null;size:36;index;default:''" json:"instanceId,omitempty"`
	Kind        string    `gorm:"not null;size:24" json:"kind"`
	Role        string    `gorm:"not null;size:24;default:''" json:"role,omitempty"`
	Name        string    `gorm:"not null;size:255" json:"name"`
	ContentType string    `gorm:"not null;size:120" json:"contentType"`
	StoragePath string    `gorm:"not null;size:1024" json:"-"`
	CreatedAt   time.Time `json:"createdAt"`
}
