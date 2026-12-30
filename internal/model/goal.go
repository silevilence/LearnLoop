package model

type Goal struct {
	Leave       []string `json:"leave,omitempty"`
	Paused      bool     `json:"paused,omitempty"`
	LongDay     *int     `json:"longDay,omitempty"`
	LongMinutes int      `json:"longMinutes,omitempty"`
	ExamDate    string   `json:"examDate"`
	Weekdays    []int    `json:"weekdays"`
	Minutes     int      `json:"minutes"`
	Priority    string   `json:"priority"`
}

type DayBudget struct {
	Date  string
	Spent int
}
