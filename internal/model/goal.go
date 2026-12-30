package model

type Goal struct {
	ExamDate string `json:"examDate"`
	Weekdays []int  `json:"weekdays"`
	Minutes  int    `json:"minutes"`
	Priority string `json:"priority"`
}

type DayBudget struct {
	Date  string
	Spent int
}
