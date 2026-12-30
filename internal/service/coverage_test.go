package service

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/analyst"
	"learnloop/internal/course"
	"learnloop/internal/model"
	"testing"
)

func TestCoverageKeepsSupplySeparateFromLearning(t *testing.T) {
	s := analyst.PublicScope()
	s.Targets = s.Targets[:10]
	d := model.StudyData{Lessons: course.Analyst(), Progress: map[string]model.LessonProgress{}}
	for i := range s.Targets {
		s.Targets[i].Page = i + 1
		if i < 4 {
			d.Progress[s.Targets[i].ID] = model.LessonProgress{Read: true}
		}
	}
	for i := range d.Lessons {
		d.Lessons[i].Lab = analyst.IntroLab(d.Lessons[i].ID)
	}
	report := progressReport(s, d, nil, nil)
	require.Len(t, report, 10)
	var lessons, read int
	for _, row := range report {
		if row.Learnable {
			lessons++
		}
		if row.Studied {
			read++
		}
		require.False(t, row.Passed)
	}
	require.Equal(t, 6, lessons)
	require.Equal(t, 4, read)
}
func TestCoverageLosesMissingRubric(t *testing.T) {
	topics := analyst.Topics()
	s := analyst.PublicScope()
	find := func(id string) ProgressRow {
		for _, r := range progressReport(s, model.StudyData{}, nil, topics) {
			if r.ID == id {
				return r
			}
		}
		t.Fatalf("missing %s", id)
		return ProgressRow{}
	}
	require.True(t, find("c1-1").Practice)
	require.True(t, find("e1").Practice)
	topics[0].Work.Items[0].Points[0].Reference = ""
	require.False(t, find("c1-1").Practice)
	require.True(t, find("c1-2").Practice)
	for _, topic := range topics {
		if topic.ID == "E1-b" {
			topic.Work.Items[2].Points = nil
		}
	}
	require.False(t, find("e1").Practice)
}
func TestCoverageLinksAndPending(t *testing.T) {
	tr := newTrial(t)
	tr.do(StudyCommand{Action: "prepare"})
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	tr.do(StudyCommand{Action: "hint", Attempt: tr.state.Open.ID})
	p, err := tr.repo.Study(t.Context(), tr.task)
	require.NoError(t, err)
	tr.submit(p.Data.Open.Question.Answer)
	w := tr.do(StudyCommand{Action: "startTopic", Lesson: "C1-a", Kind: "case"}).Writings[0]
	v := tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"a", "b", "c"}})
	for _, r := range v.Coverage {
		switch r.ID {
		case "flow":
			require.False(t, r.Passed)
		case "c1-1":
			require.Equal(t, 1, r.Pending)
			require.Contains(t, r.Written, w.ID)
			require.NotEmpty(t, r.Bindings)
		case "e1":
			require.Zero(t, r.Pending)
		}
	}
}
