package analyst

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"

	"learnloop/internal/course"
	"learnloop/internal/model"
)

// Only shipped, version-controlled assets are eligible. Student data and
// candidate links are deliberately outside this input.
type Content struct {
	Scope   Scope
	Lessons []course.Lesson
	Topics  []Topic
	Papers  []model.PaperSet
	Sources map[string]Origin
	Reviews map[string]string
}

//go:embed reviewed.json
var checkedContent []byte

func CurrentContent() (Content, error) {
	ls, err := PublishedLessons()
	if err != nil {
		return Content{}, fmt.Errorf("课程清单: %w", err)
	}
	c := Content{Scope: PublicScope(), Lessons: ls, Topics: Topics(), Papers: PaperPlans(), Sources: Sources()}
	if err := json.Unmarshal(checkedContent, &c.Reviews); err != nil {
		return Content{}, fmt.Errorf("内容复核记录: %w", err)
	}
	return c, nil
}

type asset struct {
	key, origin string
	value       any
}

func (c Content) assets() []asset {
	var result []asset
	for _, l := range c.Lessons {
		result = append(result, asset{"课程/" + l.ID, "studio", l})
	}
	for _, t := range c.Topics {
		result = append(result, asset{"训练/" + t.ID, "studio", t})
	}
	for _, p := range c.Papers {
		for _, g := range []struct {
			title string
			items []model.ExamItem
		}{{"综合", p.Choices}, {"案例", p.Cases}, {"论文", p.Essays}} {
			for _, it := range g.items {
				key := fmt.Sprintf("%s/%s%d", p.Code, g.title, it.Number)
				result = append(result, asset{key, it.Origin, it})
			}
		}
	}
	return result
}

// Digests only describes the candidate revision. No check updates the register.
func (c Content) Digests() (map[string]string, error) {
	rows := map[string]string{}
	for _, a := range c.assets() {
		if _, ok := rows[a.key]; ok {
			return nil, fmt.Errorf("%s 重复登记", a.key)
		}
		raw, err := json.Marshal(a.value)
		if err != nil {
			return nil, fmt.Errorf("序列化%s: %w", a.key, err)
		}
		rows[a.key] = fmt.Sprintf("%x", sha256.Sum256(raw))
	}
	return rows, nil
}
func (c Content) verifySources(r *ReleaseAudit, day string) {
	rows, err := c.Digests()
	if err != nil {
		r.Issues = append(r.Issues, err.Error())
		return
	}
	for _, a := range c.assets() {
		origin, ok := c.Sources[a.origin]
		switch {
		case !ok || !origin.Publishable(day):
			r.Unreviewed[a.key] = "来源、适用版本、许可或复核信息无效 " + a.origin
		case rows[a.key] != c.Reviews[a.key]:
			r.Unreviewed[a.key] = "尚未登记或题面、依据有改动"
		default:
			r.Checked++
		}
	}
	for key := range c.Reviews {
		if _, ok := rows[key]; !ok {
			r.Issues = append(r.Issues, key+" 已登记但缺少内容")
		}
	}
}
