package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestProgramFiveVariantsThenOldest(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("flow")
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	tr.answer(true)
	for i, id := range []string{"C", "D", "E", "F", "G", "C", "D"} {
		due, err := time.ParseInLocation(time.DateOnly, tr.state.Reviews["flow"].Due, tr.day.Location())
		require.NoError(t, err)
		tr.day = due
		v := tr.do(StudyCommand{Action: "review", Lesson: "flow"})
		require.Equal(t, i >= 5, v.Open.Repeat)
		a := tr.answer(true)
		require.Equal(t, id, a.Question.ID)
		require.Equal(t, i+1, tr.state.Reviews["flow"].Streak)
		again, err := tr.s.Workspace(t.Context(), tr.task, StudyCommand{Action: "submit", Attempt: a.ID, Choice: &a.Choice, Revision: v.Revision})
		require.NoError(t, err)
		require.Equal(t, tr.state.Revision, again.Revision)
	}
}
func TestProgramRecallExcludesExposureUntilNewVariant(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("db")
	tr.do(StudyCommand{Action: "open", Lesson: "db"})
	tr.answer(true)
	tr.do(StudyCommand{Action: "open", Lesson: "db"})
	tr.answer(true)
	r := tr.state.Reviews["db"]
	require.Zero(t, r.Streak)
	tr.advance(1)
	for _, id := range []string{"D", "E", "F", "G"} {
		q := tr.do(StudyCommand{Action: "review", Lesson: "db"}).Open
		tr.do(StudyCommand{Action: "hint", Attempt: q.ID})
		a := tr.answer(true)
		require.Equal(t, id, a.Question.ID)
		require.Equal(t, r.Due, tr.state.Reviews["db"].Due)
		require.Zero(t, tr.state.Reviews["db"].Streak)
	}
	require.True(t, tr.state.Reviews["db"].NeedsVariant)
	tr.reject(StudyCommand{Action: "review", Lesson: "db"})
	item := authorSample().Questions[0]
	item.Prompt = "一次操作中的两笔扣款，怎样保证同时成功？"
	item.Options = []string{"同一事务", "分别提交"}
	item.Source = "我的学习卡"
	item.Explanation = "一个事务具有原子性。"
	item.Location = "body"
	tr.do(StudyCommand{Action: "importBank", Bank: []BankInput{{Lesson: "db", DraftQuestion: item}}})
	q := tr.do(StudyCommand{Action: "review", Lesson: "db"}).Open
	require.Equal(t, item.Prompt, q.Prompt)
	tr.answer(true)
	require.Equal(t, 1, tr.state.Reviews["db"].Streak)
}
