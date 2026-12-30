package service

import (
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"learnloop/internal/model"
)

func essayPoints() []model.RubricPoint {
	return []model.RubricPoint{
		{ID: "background", Name: "交代项目背景", Reference: "项目解决了谁的什么问题？说明范围、规模或核心业务。"},
		{ID: "role", Name: "说明个人职责", Reference: "用具体动作界定本人负责的分析、决策和交付物。"},
		{ID: "constraint", Name: "说明关键约束", Reference: "写明工期、成本、技术或质量要求怎样限制了选择。"},
		{ID: "alternatives", Name: "解释方案取舍", Reference: "列出可行备选方案，按相同标准比较，并交代最终选择的代价。"},
		{ID: "proof", Name: "补充验证依据", Reference: "给出验证方法、可核对的前后结果与局限。没有实测数字时，请如实说明验证过程和证据。"},
	}
}

func startWriting(d *model.StudyData, c StudyCommand, now time.Time) error {
	for _, w := range d.Writings {
		if w.Kind == c.Kind && w.Submitted == "" && w.Focus == "" && (w.MaterialID == "" || w.Deadline > 0) {
			return ErrInvalidInput
		}
	}
	points := essayPoints()
	w := model.Writing{ID: uuid.NewString(), Kind: c.Kind, Version: 1, Brief: "论信息系统分析中的方案选择。结合自己参与的项目，说明限制条件、备选方案、决策过程与实际效果。请隐去个人与客户敏感信息。"}
	switch c.Kind {
	case "case":
		w = deliveryCase()
	case "outline":
		w.Title = "项目提纲"
		prompts := []string{"项目背景与目标", "我的职责与交付物", "约束和风险", "备选方案与取舍", "验证结果和依据"}
		for i, p := range points {
			w.Items = append(w.Items, model.WrittenItem{Prompt: prompts[i], Points: []model.RubricPoint{p}})
		}
	case "paragraph":
		w.Title = "论证段落"
		w.Items = []model.WrittenItem{{Prompt: "用一个段落说明一项关键决策及其验证结果。", Points: points[2:]}}
	case "essay":
		if c.Minutes < 1 || c.Minutes > 240 {
			return ErrInvalidInput
		}
		w.Title = "限时全文"
		w.Minutes = c.Minutes
		w.Deadline = now.Add(time.Duration(c.Minutes) * time.Minute).UnixMilli()
		w.Items = []model.WrittenItem{{Prompt: "写出标题、摘要与正文。", Points: points}}
	default:
		return ErrInvalidInput
	}
	addWriting(d, w)
	return nil
}

func newDraft(d *model.StudyData, w model.Writing) error {
	if w.Kind == "case" || w.Submitted == "" {
		return ErrInvalidInput
	}
	for _, existing := range d.Writings {
		if existing.Parent == w.ID && existing.Focus == "" {
			return ErrInvalidInput
		}
	}
	w.Parent, w.ID, w.Version = w.ID, uuid.NewString(), w.Version+1
	w.Submitted, w.Focus, w.Deadline = "", "", 0
	w.Items = slices.Clone(w.Items)
	for i, item := range w.Items {
		w.Items[i].Points = slices.Clone(item.Points)
		for j := range item.Points {
			w.Items[i].Points[j].Mark = ""
			w.Items[i].Points[j].Due = ""
		}
	}
	if w.Kind == "essay" && w.MaterialID == "" {
		w.Title = "全文改稿"
	}
	addWriting(d, w)
	return nil
}

// Deadlines are absolute server timestamps. Only text saved before expiry is graded.
func expireWritings(p *model.StudyPlan, now time.Time) bool {
	changed := false
	for i := range p.Data.Writings {
		w := &p.Data.Writings[i]
		if w.Submitted != "" || w.Deadline == 0 || now.UnixMilli() < w.Deadline {
			continue
		}
		changed = true
		w.Submitted = time.UnixMilli(w.Deadline).In(now.Location()).Format(time.DateOnly)
		if inProgram(&p.Data) && p.Data.Budget.Date <= w.Submitted {
			spend(&p.Data, w.Submitted, writingMinutes(*w))
		}
		for _, item := range w.Items {
			if strings.TrimSpace(item.Text) != "" {
				p.CheckIn = &model.CheckIn{ID: w.ID, TaskID: p.TaskID, CheckInDate: w.Submitted, Source: model.CheckInSourcePractice}
				break
			}
		}
	}
	return changed
}
