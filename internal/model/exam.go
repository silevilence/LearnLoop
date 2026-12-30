package model

// MockPaper stays server-side until the entire paper has been turned in.
type MockPaper struct {
	ID         string
	Deadline   int64
	Objectives []StudyAnswer
	Case       Writing
	Essay      Writing
}

type ExamResult struct {
	ID         string   `json:"id"`
	Date       string   `json:"date"`
	Timeout    bool     `json:"timeout"`
	Objectives []string `json:"objectives"`
	Correct    int      `json:"correct"`
	Unanswered int      `json:"unanswered"`
	CaseID     string   `json:"caseId"`
	EssayID    string   `json:"essayId"`
}
