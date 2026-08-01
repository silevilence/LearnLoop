package model

import "time"

const (
	TaskStatusInProgress = "in_progress"
	TaskStatusCompleted  = "completed"

	MaterialTypeBook    = "book"
	MaterialTypeVideo   = "video"
	MaterialTypeArticle = "article"

	CheckInSourceManual   = "manual"
	CheckInSourceNote     = "note"
	CheckInSourcePractice = "practice"
)

// StudyTask is a self-contained learning goal. Its related materials and
// check-ins are deleted together with the task by the repository.
type StudyTask struct {
	ID          string    `gorm:"primaryKey;size:36" json:"id"`
	Title       string    `gorm:"not null;size:200" json:"title"`
	Description string    `gorm:"not null;default:''" json:"description"`
	Status      string    `gorm:"not null;size:24;index" json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// Material represents a reference to a book, video, or article. Content stays
// at its original location; only the metadata and named links are stored.
type Material struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	TaskID    string    `gorm:"not null;size:36;index" json:"taskId"`
	Title     string    `gorm:"not null;size:200" json:"title"`
	Type      string    `gorm:"not null;size:24" json:"type"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type MaterialLink struct {
	ID         string    `gorm:"primaryKey;size:36" json:"id"`
	MaterialID string    `gorm:"not null;size:36;index" json:"materialId"`
	Name       string    `gorm:"not null;size:120" json:"name"`
	URL        string    `gorm:"not null;size:2048" json:"url"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type StudyNote struct {
	ID         string    `gorm:"primaryKey;size:36" json:"id"`
	MaterialID string    `gorm:"not null;size:36;index" json:"materialId"`
	Title      string    `gorm:"not null;size:200" json:"title"`
	Content    string    `gorm:"not null;default:''" json:"content"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// CheckIn records that a task received deliberate attention on a calendar day.
// CheckInDate is stored as YYYY-MM-DD in the server's local timezone.
type CheckIn struct {
	ID          string    `gorm:"primaryKey;size:36" json:"id"`
	TaskID      string    `gorm:"not null;size:36;uniqueIndex:idx_task_check_in_date" json:"taskId"`
	CheckInDate string    `gorm:"not null;size:10;uniqueIndex:idx_task_check_in_date" json:"checkInDate"`
	Source      string    `gorm:"not null;size:24" json:"source"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
