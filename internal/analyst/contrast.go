package analyst

import (
	"strings"

	"learnloop/internal/course"
)

// A contrast is a worked example with two distinct assessment scenarios.
// Frames explain the mechanism. The independent prompts are never sent with it.
type contrast struct {
	answer, condition, action, result, principle string
	first, second                                string
}

func compare(id, title, body, question, hint string, columns [3]string, items [4]contrast, sequence [8]int) unit {
	u := unit{ID: id, Title: title, Body: body, Hint: hint}
	u.Lab = course.Lab{Mode: "evidence", Columns: columns[:], Instruction: "切换条件，先预测结果，再点选每一列，找出能支持判断的证据。" + hint}
	for i, it := range items {
		u.Options = append(u.Options, alternative{it.answer, it.principle, i + 1})
		u.Lab.Frames = append(u.Lab.Frames, course.Frame{Label: it.condition, Cells: []string{it.condition, it.action, it.result}, Focus: 2, Result: it.answer, Note: it.principle})
	}
	for _, v := range sequence {
		i := v % len(items)
		it := items[i]
		prompt := it.first
		if v >= len(items) {
			prompt = it.second
		}
		if !strings.HasSuffix(prompt, "？") && !strings.HasSuffix(prompt, "?") {
			prompt += question
		}
		u.Questions = append(u.Questions, probe{prompt, i, it.answer + "。" + it.principle})
	}
	return u
}
