package model

// ExamRules is a value snapshot. No mutable sheets or externally supplied rules
// are used to determine deadlines or marks after an attempt has started.
type ExamRules struct {
	Version      string         `json:"version"`
	Batch        string         `json:"batch"`
	Joint        int            `json:"joint"`
	Earliest     int            `json:"earliest"`
	Lock         int            `json:"lock"`
	CaseSubmit   int            `json:"caseSubmit"`
	Essay        int            `json:"essay"`
	Max          int            `json:"max"`
	Line         int            `json:"line"`
	TimingSource string         `json:"timingSource"`
	ScoreSource  string         `json:"scoreSource"`
	PolicySource string         `json:"policySource"`
	Format       PracticeFormat `json:"format"`
}
type PracticeFormat struct {
	Status       string `json:"status"`
	Source       string `json:"source"`
	Order        string `json:"order"`
	Questions    int    `json:"questions"`
	PerChoice    int    `json:"perChoice"`
	Cases        int    `json:"cases"`
	RequiredCase int    `json:"requiredCase"`
	Choose       int    `json:"choose"`
	PerCase      int    `json:"perCase"`
	Essays       int    `json:"essays"`
	WordsMin     int    `json:"wordsMin"`
	WordsMax     int    `json:"wordsMax"`
}
type MockPreferences struct {
	Version string
	Mode    string
}
