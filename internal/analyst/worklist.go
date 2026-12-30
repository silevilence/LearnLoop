package analyst

import (
	"slices"
	"strings"

	"learnloop/internal/course"
)

type Batch struct {
	Supply
	Target    Target   `json:"target"`
	Assignee  string   `json:"assignee"`
	Use       string   `json:"use"`
	Accept    string   `json:"accept"`
	Tasks     []string `json:"tasks"`
	Remaining int      `json:"remaining"`
}

type AreaTotals struct {
	Name      string `json:"name"`
	Targets   int    `json:"targets"`
	Ready     int    `json:"ready"`
	Remaining int    `json:"remaining"`
}

type ContentPlan struct {
	MaterialIssues  map[string]string     `json:"materialIssues,omitempty"`
	Edition         string                `json:"edition"`
	Areas           map[string]AreaTotals `json:"areas"`
	Rows            []Batch               `json:"rows"`
	MissingLessons  int                   `json:"missingLessons"`
	MissingVariants int                   `json:"missingVariants"`
	Remaining       int                   `json:"remaining"`
	Unverified      int                   `json:"unverified"`
	Pending         map[string]string     `json:"pending"`
	Complete        bool                  `json:"complete"`
}

// PublishedLessons constructs the same course assets used for a new student.
// In particular, neither the task's private library nor mock items enter this list.
func PublishedLessons() ([]course.Lesson, error) {
	extra, err := Lessons()
	if err != nil {
		return nil, err
	}
	lessons := course.Analyst()
	for i := range lessons {
		ExtendIntro(&lessons[i])
	}
	return append(lessons, extra...), nil
}

func Worklist(s Scope, ls []course.Lesson, topics []Topic) ContentPlan {
	p := ContentPlan{Edition: s.Version, Pending: s.Pending, Areas: map[string]AreaTotals{}}
	for _, a := range s.Areas {
		p.Areas[a.ID] = AreaTotals{Name: a.Name}
	}
	for i, x := range Inventory(s, ls, topics) {
		t := s.Targets[i]
		b := Batch{Supply: x, Target: t, Assignee: "LearnLoop · " + p.Areas[t.Area].Name + " 内容维护"}
		switch {
		case strings.HasPrefix(t.Area, "K"):
			b.Use = "讲解与操作、A 首答、B 订正、C 至 G 独立变式"
			b.Accept = "更换条件后，能" + t.Goal + "，错选可回到对应图或证据。"
			b.Tasks = []string{"补齐综合知识互动课", "给每个目标备足可复测的变式"}
			if !x.Learnable {
				p.MissingLessons++
				b.Remaining++
			}
			for _, id := range []string{"A", "B"} {
				if !slices.Contains(x.Questions, id) {
					b.Remaining++
				}
			}
			variants := max(0, 5-x.Variants)
			p.MissingVariants += variants
			b.Remaining += variants
		default:
			b.Use = "分步和独立两份材料，按点自评并单项改写"
			b.Accept = "在两份不同题面中" + t.Goal + "，删去依据后能发现并复练该点。"
			b.Tasks = []string{"核齐案例小问与论文评分点"}
			b.Remaining = len(x.Gaps)
		}
		if !x.Verified {
			p.Unverified++
		}
		a := p.Areas[t.Area]
		a.Targets++
		a.Remaining += b.Remaining
		if b.Remaining == 0 && x.Aligned {
			a.Ready++
		}
		p.Areas[t.Area] = a
		p.Remaining += b.Remaining
		p.Rows = append(p.Rows, b)
	}
	p.MaterialIssues = MaterialIssues(s, topics)
	p.Complete = len(p.MaterialIssues) == 0 && len(p.Rows) > 0 && p.Remaining == 0 && p.Unverified == 0 && len(p.Pending) == 0
	for _, a := range p.Areas {
		if a.Targets == 0 || a.Ready != a.Targets {
			p.Complete = false
		}
	}
	return p
}

// ExtendIntro is idempotent and preserves imports as well as any original item.
func ExtendIntro(l *course.Lesson) {
	if lab := IntroLab(l.ID); lab != nil {
		l.Lab = lab
	}
	for _, q := range course.AdditionalVariants(l.ID) {
		if !slices.ContainsFunc(l.Questions, func(old course.Question) bool { return old.ID == q.ID }) {
			q.Source = l.Source
			l.Questions = append(l.Questions, q)
		}
	}
}
