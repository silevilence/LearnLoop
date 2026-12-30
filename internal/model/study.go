package model

import "learnloop/internal/course"

// StudyPlan is private to one task. A revision guards edits made in another tab.
type StudyPlan struct {
	TimerDeadline int64 `gorm:"index"`
	TimerWriting  string
	CheckIn       *CheckIn      `gorm:"-"`
	History       []StudyAnswer `gorm:"-"`
	NewAnswers    []StudyAnswer `gorm:"-"`
	TaskID        string        `gorm:"primaryKey;size:36"`
	Revision      int
	Data          StudyData `gorm:"serializer:json;not null"`
}

type StudyData struct {
	Program  *Program
	Library  []LibraryItem
	Exam     *MockPaper
	Exams    []ExamResult
	Goal     *Goal
	Budget   DayBudget
	Writings []Writing
	Reviews  map[string]Review
	Notes    map[string]string
	Open     *StudyAnswer
	Course   string
	Lessons  []course.Lesson
	Progress map[string]LessonProgress
	Current  string
}

type Program struct {
	Runs       []Sitting
	Run        *Sitting
	SeenPapers map[string]bool
	MockPrefs  MockPreferences
	Exposures  map[string][]string
	Change     string
	Drill      *Drill
	Log        []DailyLog
	DailyLimit int
	Edition    string
	Active     bool
	Unmapped   []string
}

// LibraryItem lives in one task. The answer and rubric never appear in its index.
type LibraryItem struct {
	Entry LibraryEntry
	Text  *Writing
	Key   string
}

type LibraryEntry struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Lesson   string `json:"lesson"`
	Title    string `json:"title"`
	Source   string `json:"source"`
	Family   string `json:"family,omitempty"`
	Replaces string `json:"replaces,omitempty"`
	Retired  string `json:"retired,omitempty"`
}

// Each lesson tests one skill. Changing the wording does not create a new due item.
type Review struct {
	Strengthen   bool     `json:"strengthen,omitempty"`
	Excluded     []string `json:"excluded,omitempty"`
	Due          string   `json:"due"`
	Last         string   `json:"last"`
	Streak       int      `json:"streak"`
	NeedsVariant bool     `json:"needsVariant"`
}

// StudyAnswer freezes both the question and the marking rule at opening time.
type StudyAnswer struct {
	Diagnostic bool            `json:"diagnostic,omitempty"`
	OriginalID string          `json:"originalId,omitempty"`
	Repeat     bool            `json:"repeat"`
	ID         string          `gorm:"primaryKey;size:36" json:"id"`
	TaskID     string          `gorm:"index;not null" json:"-"`
	Lesson     string          `json:"lesson"`
	Kind       string          `json:"kind"`
	Version    int             `json:"version"`
	Question   course.Question `gorm:"serializer:json;not null" json:"question"`
	Mode       string          `json:"mode"`
	Hinted     bool            `json:"hinted"`
	Choice     int             `json:"choice"`
	Correct    bool            `json:"correct"`
	Date       string          `json:"date"`
	Sequence   int             `json:"-"` // Revision that first persisted this answer.
}

type LessonProgress struct {
	ReadOn    string `json:"readOn,omitempty"`
	Skipped   bool   `json:"skipped,omitempty"`
	Practiced bool   `json:"practiced,omitempty"`
	Read      bool   `json:"read"`
	Step      string `json:"step"`
	Params    []int  `json:"params,omitempty"`
}
