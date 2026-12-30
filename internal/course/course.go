// Package course contains versioned learning material. Never send answer keys with a lesson.
package course

import (
	"fmt"
	"strings"
)

type Lesson struct {
	Lab       *Lab       `json:"lab,omitempty"`
	Image     string     `json:"image,omitempty"`
	Alt       string     `json:"alt,omitempty"`
	Link      string     `json:"link,omitempty"`
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Chapter   string     `json:"chapter"`
	Goal      string     `json:"goal"`
	Body      string     `json:"body"`
	Source    string     `json:"source"`
	Version   int        `json:"version"`
	Kind      string     `json:"kind"`
	Warmup    Question   `json:"warmup"`
	Questions []Question `json:"questions,omitempty"`
}
type Question struct {
	NextBlank   string    `json:"nextBlank,omitempty"`
	Material    string    `json:"material,omitempty"`
	Family      string    `json:"family,omitempty"`
	Source      string    `json:"source,omitempty"`
	Location    string    `json:"location,omitempty"`
	DFD         *DataFlow `json:"dfd,omitempty"`
	Correction  bool      `json:"correction,omitempty"`
	ID          string    `json:"id"`
	Prompt      string    `json:"prompt"`
	Params      []int     `json:"params,omitempty"`
	Options     []string  `json:"options"`
	Answer      int       `json:"answer"`
	Hint        string    `json:"hint"`
	Feedback    []string  `json:"feedback"`
	Explanation string    `json:"explanation"`
	Focus       []string  `json:"focus"`
}

func Analyst() []Lesson {
	return []Lesson{flowLesson(), routeLesson(), treeLesson(), dataFlowLesson(), databaseLesson(), designLesson()}
}
func Validate(l Lesson) error {
	if l.Lab != nil {
		if err := l.Lab.Check(); err != nil {
			return err
		}
	}
	if l.ID == "" || l.Title == "" || l.Version < 1 || l.Source == "" || len(l.Questions) == 0 {
		return fmt.Errorf("课程信息不完整")
	}
	seen := map[string]bool{}
	for _, q := range append([]Question{l.Warmup}, l.Questions...) {
		if seen[q.ID] || q.ID == "" || strings.TrimSpace(q.Prompt) == "" || len(q.Options) < 2 || q.Answer < 0 || q.Answer >= len(q.Options) || len(q.Options) != len(q.Feedback) || len(q.Options) != len(q.Focus) || q.Explanation == "" || q.Hint == "" {
			return fmt.Errorf("题目 %s 的编号、选项或解析有误", q.ID)
		}
		seen[q.ID] = true
		if l.Kind == "dfd" {
			d := q.DFD
			if d == nil || d.Process == "" || d.From == "" || d.To == "" || d.Input == "" || d.Output == "" || d.Blank != "in" && d.Blank != "out" || d.Blank == "in" && q.Options[q.Answer] != d.Input || d.Blank == "out" && q.Options[q.Answer] != d.Output {
				return fmt.Errorf("题目 %s 的数据流与原文不符", q.ID)
			}
		}
		choices := map[string]bool{}
		for i, opt := range q.Options {
			opt = strings.TrimSpace(opt)
			if opt == "" || choices[opt] || q.Feedback[i] == "" || q.Focus[i] == "" {
				return fmt.Errorf("题目 %s 的选项重复或缺少提示和定位", q.ID)
			}
			choices[opt] = true
		}
		if count := map[string]int{"flow": 5, "route": 6, "tree": 6}[l.Kind]; count > 0 {
			if len(q.Params) != count {
				return fmt.Errorf("题目 %s 需要 %d 个参数", q.ID, count)
			}
			for _, n := range q.Params {
				if n < 1 || n > 12 {
					return fmt.Errorf("线路数值应在 1 至 12 之间")
				}
			}
		}
	}
	return nil
}
