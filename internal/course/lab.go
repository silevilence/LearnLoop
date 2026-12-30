package course

import "strings"

// A Lab contains teaching examples only, never independent assessment material.
// The frame and optional order permutation use one-based values for bookmarks.
type Lab struct {
	Mode        string   `json:"mode"`
	Instruction string   `json:"instruction"`
	Columns     []string `json:"columns"`
	Frames      []Frame  `json:"frames"`
}

type Frame struct {
	Label  string   `json:"label"`
	Cells  []string `json:"cells"`
	Focus  int      `json:"focus"`
	Result string   `json:"result"`
	Note   string   `json:"note"`
}

func (l Lab) Check() error {
	switch l.Mode {
	case "switch", "map", "order", "evidence":
	default:
		return ContentIssue("未知实验类型")
	}
	if len(l.Columns) < 2 || len(l.Frames) < 2 || l.Instruction == "" {
		return ContentIssue("缺少实验条件或观察项")
	}
	seen := map[string]bool{}
	for _, f := range l.Frames {
		if len(f.Cells) != len(l.Columns) || f.Label == "" || seen[f.Label] || f.Focus < 1 || f.Focus > len(l.Columns) || f.Result == "" || f.Note == "" {
			return ContentIssue("请校对实验条件、焦点与结果")
		}
		for _, value := range f.Cells {
			if strings.TrimSpace(value) == "" {
				return ContentIssue("缺少实验观察值")
			}
		}
		seen[f.Label] = true
	}
	return nil
}

func (l Lab) Accepts(params []int) bool {
	if len(params) == 0 {
		return true
	}
	if params[0] < 1 || params[0] > len(l.Frames) {
		return false
	}
	if l.Mode != "order" {
		return len(params) == 1
	}
	if len(params) != 1+len(l.Columns) {
		return false
	}
	seen := map[int]bool{}
	for _, n := range params[1:] {
		if n < 1 || n > len(l.Columns) || seen[n] {
			return false
		}
		seen[n] = true
	}
	return true
}
