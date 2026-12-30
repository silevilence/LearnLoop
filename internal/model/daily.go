package model

// DailyItem contains only what is safe to display before an exercise opens.
type DailyItem struct {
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
