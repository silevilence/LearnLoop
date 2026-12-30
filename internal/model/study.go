package model

import "learnloop/internal/course"

// StudyPlan is private to one task. A revision guards edits made in another tab.
type StudyPlan struct {
	TaskID   string `gorm:"primaryKey;size:36"`
	Revision int
	Data     StudyData `gorm:"serializer:json;not null"`
}

type StudyData struct {
	Course   string
	Lessons  []course.Lesson
	Progress map[string]LessonProgress
	Current  string
}

type LessonProgress struct {
	Read   bool   `json:"read"`
	Step   string `json:"step"`
	Params []int  `json:"params,omitempty"`
}
