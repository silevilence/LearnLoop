package model

type Observation struct {
	Label string `json:"label"`
	Actor string `json:"actor"`
	Fact  string `json:"fact"`
}

type Writing struct {
	Minutes    int           `json:"minutes,omitempty"`
	Part       int           `json:"part,omitempty"`
	Trace      []Observation `json:"trace,omitempty"`
	Guided     bool          `json:"guided,omitempty"`
	MaterialID string        `json:"materialId,omitempty"`
	Target     string        `json:"target,omitempty"`
	Source     string        `json:"source,omitempty"`
	Deadline   int64         `json:"deadline,omitempty"`
	ID         string        `json:"id"`
	Kind       string        `json:"kind"`
	Title      string        `json:"title"`
	Version    int           `json:"version"`
	Brief      string        `json:"brief"`
	Items      []WrittenItem `json:"items"`
	Submitted  string        `json:"submitted,omitempty"`
	Parent     string        `json:"parent,omitempty"`
	Focus      string        `json:"focus,omitempty"`
}

type WrittenItem struct {
	Prompt string        `json:"prompt"`
	Text   string        `json:"text"`
	Points []RubricPoint `json:"points,omitempty"`
}

type RubricPoint struct {
	Due       string `json:"due,omitempty"`
	Score     int    `json:"score,omitempty"`
	Target    string `json:"target,omitempty"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	Reference string `json:"reference"`
	Mark      string `json:"mark,omitempty"`
}
