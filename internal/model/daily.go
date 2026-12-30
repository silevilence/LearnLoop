package model

// DailyItem contains only what is safe to display before an exercise opens.
type DailyItem struct {
	Parent  string `json:"parent,omitempty"`
	Point   string `json:"point,omitempty"`
	Key     string `json:"key"`
	Kind    string `json:"kind"`
	Target  string `json:"target"`
	Part    int    `json:"part,omitempty"`
	Title   string `json:"title"`
	Reason  string `json:"reason"`
	Minutes int    `json:"minutes"`
	Attempt string `json:"attempt,omitempty"`
	Version int    `json:"version,omitempty"`
	Repeat  bool   `json:"repeat,omitempty"`
	Done    bool   `json:"done,omitempty"`
}

// A drill keeps private immutable snapshots. The response copies only Item.
type Drill struct {
	ID    string
	Day   string
	Slots []DrillSlot
}
type DrillSlot struct {
	Item      DailyItem
	Objective *StudyAnswer
	Subject   *Writing
}

type DailyLog struct {
	ID    string
	Day   string
	Items []DailyItem
}
