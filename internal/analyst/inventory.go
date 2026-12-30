package analyst

import (
	"fmt"
	"slices"
	"strings"

	"learnloop/internal/course"
)

// Binding is a safe reference to an exercise. The text of its rubric stays in
// the private material until the learner has submitted the corresponding work.
type Binding struct {
	Topic string `json:"topic"`
	Part  int    `json:"part"`
	Point string `json:"point"`
}

type Supply struct {
	ID        string    `json:"id"`
	Aligned   bool      `json:"aligned"`
	Verified  bool      `json:"verified"`
	Learnable bool      `json:"learnable"`
	Practice  bool      `json:"practice"`
	Questions []string  `json:"questions,omitempty"`
	Variants  int       `json:"variants,omitempty"`
	Bindings  []Binding `json:"bindings,omitempty"`
	Gaps      []string  `json:"gaps,omitempty"`
}

// QuestionKey includes the data displayed in a graph but ignores answer order.
func QuestionKey(q course.Question) string {
	material := q.Material
	if len(q.Params) > 0 {
		material += fmt.Sprint(q.Params)
	}
	if q.DFD != nil {
		material += fmt.Sprint(*q.DFD)
	}
	return StemKey("choice", material, q.Prompt)
}

func Inventory(s Scope, ls []course.Lesson, ts []Topic) []Supply {
	problems := s.Check()
	lessons := map[string]course.Lesson{}
	for _, l := range ls {
		lessons[l.ID] = l
	}
	assigned := map[string]bool{}
	result := make([]Supply, 0, len(s.Targets))
	for _, t := range s.Targets {
		x := Supply{ID: t.ID, Aligned: problems[t.ID] == ""}
		x.Verified = x.Aligned && t.Page > 0 && s.Pending[t.ID] == "" && s.Pending[t.Area] == ""
		if strings.HasPrefix(t.Area, "C") && s.Pending["C"+t.Ref] != "" || strings.HasPrefix(t.Area, "E") && s.Pending[Essay] != "" {
			x.Verified = false
		}
		if strings.HasPrefix(t.Area, "K") {
			x.inspectLesson(lessons[t.ID], assigned)
		} else {
			x.inspectMaterials(t, ts)
		}
		result = append(result, x)
	}
	return result
}

func (x *Supply) inspectLesson(l course.Lesson, assigned map[string]bool) {
	interactive := l.Kind == "dfd" || l.Kind == "flow" || l.Kind == "route" || l.Kind == "tree" || l.Lab != nil && l.Lab.Check() == nil
	x.Learnable = interactive && l.Body != "" && l.Goal != "" && l.Warmup.ID != "" && l.Source != ""
	if !x.Learnable {
		x.Gaps = append(x.Gaps, "互动课")
	}
	first, correction := false, false
	seen := map[string]bool{QuestionKey(l.Warmup): true}
	for _, q := range l.Questions {
		// Course questions use one-letter IDs. Private imports have UUIDs and do not count.
		if len(q.ID) != 1 || q.ID < "A" || q.ID > "Z" || slices.Contains(x.Questions, q.ID) {
			continue
		}
		if q.ID == "A" && q.Correction || q.ID == "B" && !q.Correction && l.ID != "flow" {
			continue
		}
		key := QuestionKey(q)
		if seen[key] || assigned[key] {
			continue
		}
		sample := l
		sample.Questions = []course.Question{q}
		if course.Validate(sample) != nil {
			continue
		}
		seen[key] = true
		assigned[key] = true
		x.Questions = append(x.Questions, q.ID)
		switch {
		case q.ID == "A" && !q.Correction:
			first = true
		case q.ID == "B" && (q.Correction || l.ID == "flow"):
			correction = true
		case q.ID > "B" && !q.Correction:
			x.Variants++
		}
	}
	x.Practice = first && correction
	if !first {
		x.Gaps = append(x.Gaps, "独立首答")
	}
	if !correction {
		x.Gaps = append(x.Gaps, "订正")
	}
	if x.Variants < 5 {
		x.Gaps = append(x.Gaps, fmt.Sprintf("还缺 %d 道变式", 5-x.Variants))
	}
}

func materialBindings(t Target, topic Topic) []Binding {
	w := topic.Work
	if w.Title == "" || w.Brief == "" || w.Source == "" || topic.ID == "" || w.MaterialID != topic.ID {
		return nil
	}
	if topic.Kind == Case && (len(w.Trace) == 0 || len(w.Items) < 2) {
		return nil
	}
	if topic.Kind == Essay && len(w.Items) != 5 {
		return nil
	}
	seen := map[string]bool{}
	var links []Binding
	for i, item := range w.Items {
		for _, pt := range item.Points {
			if pt.Target != t.ID {
				continue
			}
			if item.Prompt == "" || pt.Score <= 0 || pt.ID == "" || seen[pt.ID] || strings.TrimSpace(pt.Reference) == "" || pt.Name == "" {
				return nil
			}
			seen[pt.ID] = true
			links = append(links, Binding{Topic: topic.ID, Part: i + 1, Point: pt.ID})
		}
	}
	if topic.Kind == Essay && len(links) != 5 {
		return nil
	}
	return links
}

func (x *Supply) inspectMaterials(t Target, ts []Topic) {
	guided, independent := false, false
	seen := map[string]bool{}
	for _, topic := range ts {
		if t.Area != topic.Area {
			continue
		}
		links := materialBindings(t, topic)
		key := StemKey(topic.Kind, "", topic.Work.Brief)
		if len(links) == 0 || seen[key] {
			continue
		}
		seen[key] = true
		x.Bindings = append(x.Bindings, links...)
		if topic.Guided {
			guided = true
		} else {
			independent = true
		}
	}
	x.Learnable = guided
	x.Practice = guided && independent
	if !guided {
		x.Gaps = append(x.Gaps, "分步题或评分依据")
	}
	if !independent {
		x.Gaps = append(x.Gaps, "独立题或评分依据")
	}
}
