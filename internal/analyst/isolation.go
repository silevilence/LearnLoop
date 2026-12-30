package analyst

import (
	"fmt"
	"learnloop/internal/course"
	"learnloop/internal/model"
	"strings"
)

// Compare exact stems even after numbering or option order changes. A shared
// passage may serve multiple questions in the same set, never another set.
func (c Content) isolation(r *ReleaseAudit) {
	type owner struct{ set, loc string }
	used := map[string]owner{}
	add := func(set, loc, key string, shared bool) {
		if key == "" {
			return
		}
		old, ok := used[key]
		if ok {
			if old.loc != loc && (old.set != set || !shared) {
				r.Conflicts = append(r.Conflicts, loc+" 与 "+old.loc+" 同源")
			}
			return
		}
		used[key] = owner{set, loc}
	}
	family := func(set, loc, id string) {
		if id = strings.TrimSpace(id); id != "" {
			add(set, loc, "family/"+strings.ToLower(id), false)
		}
	}
	question := func(set, loc string, q course.Question) {
		add(set, loc, QuestionKey(q), false)
		if q.Material != "" {
			add(set, loc, StemKey("材料", q.Material, ""), true)
		}
		family(set, loc, q.Family)
	}
	writing := func(set, loc string, w model.Writing) {
		add(set, loc, StemKey("材料", w.Brief, ""), false)
		add(set, loc, StemKey(w.Kind, "", w.Title), false)
		family(set, loc, w.MaterialID)
	}
	for _, l := range c.Lessons {
		question("日常", "课程/"+l.ID+"/暖身", l.Warmup)
		for _, q := range l.Questions {
			question("日常", "课程/"+l.ID+"/"+q.ID, q)
		}
	}
	for _, t := range c.Topics {
		writing("日常", "训练/"+t.ID, t.Work)
	}
	for id, q := range course.PaperQuestions() {
		question("短练", "短练/"+id, q)
	}
	for _, p := range c.Papers {
		for _, g := range []struct {
			name  string
			items []model.ExamItem
		}{{"综合", p.Choices}, {"案例", p.Cases}, {"论文", p.Essays}} {
			for _, it := range g.items {
				loc := fmt.Sprintf("%s/%s%d", p.Code, g.name, it.Number)
				family(p.Code, loc, it.Family)
				if it.Choice != nil {
					question(p.Code, loc, *it.Choice)
				}
				if it.Work != nil {
					writing(p.Code, loc, *it.Work)
				}
			}
		}
	}
}
