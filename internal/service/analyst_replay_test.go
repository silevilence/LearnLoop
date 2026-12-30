package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
)

func (tr *studyTrial) reviseOne(parent, point string) {
	tr.t.Helper()
	w := tr.do(StudyCommand{Action: "rewrite", Attempt: parent, Point: point}).Writings[0]
	require.Equal(tr.t, parent, w.Parent)
	require.Equal(tr.t, point, w.Focus)
	tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"订单写入和库存扣减同一事务完成，用两次并发申请检验余量。"}})
	tr.mark(w, point, "met")
}

func (tr *studyTrial) submitSample(id, kind string) model.Writing {
	tr.t.Helper()
	w := tr.do(StudyCommand{Action: "startTopic", Lesson: id, Kind: kind}).Writings[0]
	texts := make([]string, len(w.Items))
	for i := range texts {
		texts[i] = "我负责定义订单检查条件，先核对库存状态，再提交申请。"
	}
	w = tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: texts}).Writings[0]
	first := w.Items[0].Points[0].ID
	for _, part := range w.Items {
		for _, pt := range part.Points {
			mark := "met"
			if pt.ID == first {
				mark = "missed"
			}
			tr.mark(w, pt.ID, mark)
		}
	}
	return w
}
func TestAnalystCompleteReplay(t *testing.T) {
	tr := newEmptyTrial(t)
	tr.prepare()
	require.Len(t, tr.state.Lessons, 115)
	require.Empty(t, tr.state.Library)
	require.Nil(t, tr.state.AI)
	require.Empty(t, tr.state.Daily.Proposed)
	g := &model.Goal{Minutes: 480, Weekdays: []int{0, 1, 2, 3, 4, 5, 6}, ExamDate: "2027-05-01"}
	v := tr.do(StudyCommand{Action: "setGoal", Goal: g})
	require.Equal(t, 720, v.Forecast.MockMinutes)
	require.Equal(t, "k1-1", v.Path.Next)
	tr.do(StudyCommand{Action: "dailyLimit", Limit: 1})
	tr.do(StudyCommand{Action: "position", Lesson: v.Path.Next, Step: "intro"})
	tr.learn("k1-1")
	session := tr.do(StudyCommand{Action: "dailyStart"}).Daily.Session
	require.Len(t, session.Items, 1)
	require.Equal(t, "k1-1", session.Items[0].Target)
	tr.do(StudyCommand{Action: "dailyOpen", Attempt: session.ID, Item: session.Items[0].Key})
	first := tr.answer(true)
	require.True(t, first.Correct)
	require.Equal(t, "2026-12-29", tr.state.Reviews[first.Lesson].Due)
	require.True(t, tr.state.Daily.Session.Items[0].Done)
	require.Equal(t, "k1-2", tr.state.Path.Next)
	tr.learn("k1-2")
	tr.do(StudyCommand{Action: "open", Lesson: "k1-2"})
	wrong := tr.answer(false)
	tr.do(StudyCommand{Action: "correct", Attempt: wrong.ID})
	require.True(t, tr.answer(true).Correct)
	require.True(t, tr.state.Reviews[wrong.Lesson].Strengthen)
	for _, days := range []int{1, 3} {
		tr.advance(days)
		require.Equal(t, 2, tr.state.Recall.Due)
		for _, a := range []model.StudyAnswer{first, wrong} {
			q := tr.do(StudyCommand{Action: "review", Lesson: a.Lesson}).Open
			require.NotEqual(t, a.Question.Prompt, q.Prompt)
			require.True(t, tr.answer(true).Correct)
		}
	}
	require.Equal(t, "2027-01-08", tr.state.Reviews[first.Lesson].Due)
	require.False(t, tr.state.Reviews[wrong.Lesson].Strengthen)
	tr.learn("dfd", "k3-4", "db")
	require.Equal(t, "C1-a", tr.state.Path.Next)
	w := tr.submitSample("C1-a", "case")
	require.Equal(t, "E2-a", tr.state.Path.Next)
	e := tr.submitSample("E2-a", "paragraph")
	tr.advance(1)
	require.Equal(t, 2, tr.state.Points.Due)
	for _, x := range []model.Writing{w, e} {
		tr.reviseOne(x.ID, x.Items[0].Points[0].ID)
	}
	require.Equal(t, 2, tr.state.Points.Passed)
	a := tr.sit("A", 1, 3)
	a = tr.grade(a, 74, 70)
	require.Equal(t, 73, a.Scores[0].Score)
	require.Equal(t, 360, tr.state.Forecast.MockMinutes)
	r := tr.do(StudyCommand{Action: "planMock", Attempt: a.ID, Confirmed: true}).Simulation.Report
	require.Len(t, r.Losses, 4)
	require.Equal(t, "k1-3", tr.state.Path.Next)
	require.NotContains(t, tr.state.Daily.Eligible, "k1-3")
	tr.advance(1)
	tr.learn("k1-3")
	tr.do(StudyCommand{Action: "open", Lesson: "k1-3"})
	tr.answer(true)
	tr.do(StudyCommand{Action: "review", Lesson: "k1-1"})
	tr.answer(true)
	for _, loss := range r.Losses {
		if loss.Parent != "" {
			tr.reviseOne(loss.Parent, loss.Point)
		}
	}
	require.Equal(t, 4, tr.state.Points.Passed)
	b := tr.sit("B")
	b = tr.grade(b, 75, 75)
	require.False(t, b.Seen)
	require.Equal(t, a.ID, b.Previous.ID)
	require.Equal(t, 73, b.Previous.Scores[0].Score)
	require.Equal(t, "met", b.Outcome)
	require.Zero(t, tr.state.Forecast.MockMinutes)
	require.Len(t, tr.state.Simulation.Runs, 2)
	// Recreate the service to discard any process-local session state.
	tr.s = NewStudyService(tr.repo)
	tr.s.now = func() time.Time { return tr.day }
	require.Equal(t, a.Scores, tr.report(a.ID).Scores)
	require.Equal(t, b.Scores, tr.report(b.ID).Scores)
	require.Empty(t, tr.state.Library)
	require.Nil(t, tr.state.AI)
}

func TestAnalystLegacyAndPersonalReplay(t *testing.T) {
	tr := newTrial(t)
	tr.learn("flow")
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	a := tr.answer(false)
	tr.do(StudyCommand{Action: "note", Attempt: a.ID, Note: "复查出口"})
	tr.prepare()
	task := tr.task
	tr.task = "personal"
	tr.createTask(tr.task)
	tr.do(StudyCommand{})
	v := tr.do(StudyCommand{Action: "publish", Draft: authorSample(), Confirmed: true})
	require.Nil(t, v.Simulation)
	require.Nil(t, v.Scope)
	tr.reject(StudyCommand{Action: "prepare"})
	tr.reject(StudyCommand{Action: "beginMock", Confirmed: true, Item: "A"})
	tr.do(StudyCommand{Action: "open", Lesson: v.Current})
	tr.answer(true)
	tr.task = task
	v = tr.do(StudyCommand{})
	require.Equal(t, "复查出口", v.Notes[a.ID])
	require.Equal(t, a, v.History[0])
	require.Len(t, v.History, 1)
	require.True(t, v.Reviews["flow"].Strengthen)
}

// Walk every published prerequisite edge and open every exercise from the next
// step suggested to a new learner. This does not simulate real study duration.
func TestAnalystWalkAllPublishedSteps(t *testing.T) {
	tr := newEmptyTrial(t)
	tr.prepare()
	seen := map[string]bool{}
	initial := len(tr.state.Path.Items)
	for range initial {
		path := tr.state.Path
		require.NotEmpty(t, path.Next, "no next step after %d completions", len(seen))
		n := path.lookup(path.Next)
		require.False(t, seen[n.ID], n.ID)
		require.Empty(t, n.Missing, n.ID)
		seen[n.ID] = true
		switch n.Kind {
		case "learn":
			tr.learn(n.ID)
			tr.do(StudyCommand{Action: "open", Lesson: n.ID})
			require.True(t, tr.answer(true).Correct)
		case "case", "paragraph":
			w := tr.do(StudyCommand{Action: "startTopic", Lesson: n.ID, Kind: n.Kind}).Writings[0]
			texts := make([]string, len(w.Items))
			for i, part := range w.Items {
				require.NotEmpty(t, part.Prompt)
				require.Empty(t, part.Points)
				texts[i] = "从业务目标推导约束，核对依据和例外"
			}
			tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: texts})
		default:
			t.Fatalf("unknown step %s", n.Kind)
		}
	}
	require.Empty(t, tr.state.Path.Next)
	require.Len(t, tr.state.History, 115)
	require.Len(t, tr.state.Writings, 30)
	require.Len(t, tr.state.Reviews, 115)
	require.Len(t, tr.state.Daily.Eligible, 115)
	require.Nil(t, tr.state.AI)
	require.Empty(t, tr.state.Library)
}
