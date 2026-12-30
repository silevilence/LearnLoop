package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"learnloop/internal/course"
	"learnloop/internal/model"
)

func trialBrief() BankInput {
	return BankInput{Kind: "case", Lesson: "db", Material: "订单发生回滚", Figure: "下单 → 扣款", RequiresFigure: true, Max: 5,
		DraftQuestion: course.DraftQuestion{Prompt: "流程诊断", Source: "个人编写"},
		Items:         []model.WrittenItem{{Prompt: "指出保证", Points: []model.RubricPoint{{Name: "原子性", Reference: "整体成功或回滚", Score: 5}}}}}
}

func TestStudyBankConflictAndAmendment(t *testing.T) {
	tr := newTrial(t)
	q := authorSample().Questions[0]
	q.Location = "body"
	q.Source = "自编"
	row := BankInput{Lesson: "db", Material: "并发场景", DraftQuestion: q, Family: "tx"}
	alt := row
	answer := 1 - *row.Answer
	alt.Answer = &answer
	v := tr.do(StudyCommand{Action: "previewBank", Bank: []BankInput{row, alt}})
	require.Contains(t, v.Preview[0].Problem, "冲突")
	require.Contains(t, v.Preview[1].Problem, "冲突")
	v = tr.do(StudyCommand{Action: "importBank", Bank: []BankInput{row}})
	alt.Replaces = v.Library[0].ID
	alt.Change = "更正参考答案"
	v = tr.do(StudyCommand{Action: "importBank", Bank: []BankInput{alt}, Confirmed: true})
	require.Len(t, v.Library, 2)
	require.Equal(t, "更正参考答案", v.Library[0].Retired)
	require.Equal(t, v.Library[0].ID, v.Library[1].Replaces)
	tr.reject(StudyCommand{Action: "importBank", Bank: []BankInput{alt}, Confirmed: true})
}

func TestStudyPersonalWritingImport(t *testing.T) {
	tr := newTrial(t)
	bad := trialBrief()
	bad.Figure = ""
	invalid := trialBrief()
	invalid.Max = 4
	draft := trialBrief()
	draft.Status = "draft"
	paper := trialBrief()
	paper.Kind = "essay"
	paper.Prompt = "谈事务补偿"
	data := []BankInput{bad, invalid, draft, trialBrief(), paper}
	v := tr.do(StudyCommand{Action: "previewBank", Bank: data})
	require.Empty(t, v.Library)
	for _, i := range []int{0, 1, 2} {
		require.NotEmpty(t, v.Preview[i].Problem)
	}
	require.Empty(t, v.Preview[3].Problem)
	require.Empty(t, v.Preview[4].Problem)
	tr.reject(StudyCommand{Action: "importBank", Bank: data})
	v = tr.do(StudyCommand{Action: "importBank", Bank: data, Confirmed: true})
	require.Len(t, v.Library, 2)
	tr.reject(StudyCommand{Action: "importBank", Bank: data, Confirmed: true})
	key := v.Library[0].ID
	v = tr.do(StudyCommand{Action: "startPrivate", Attempt: key})
	w := v.Writings[0]
	require.Equal(t, key, w.MaterialID)
	require.Contains(t, w.Brief, "扣款")
	require.Empty(t, w.Items[0].Points)
	v = tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"原子性"}})
	require.Equal(t, 5, v.Writings[0].Items[0].Points[0].Score)
	tr.do(StudyCommand{Action: "withdrawBank", Attempt: key, Note: "题图缺少退款步骤"})
	tr.reject(StudyCommand{Action: "startPrivate", Attempt: key})
	require.Equal(t, "原子性", tr.state.Writings[0].Items[0].Text)
	require.Equal(t, "题图缺少退款步骤", tr.state.Library[0].Retired)
}
