package service

import (
	"context"
	"testing"
	"time"

	"learnloop/internal/config"
	"learnloop/internal/database"
	"learnloop/internal/model"
	"learnloop/internal/repository"
)

type studyTrial struct {
	t     *testing.T
	repo  *repository.GormLearningRepository
	s     *StudyService
	day   time.Time
	task  string
	state StudyView
}

func newEmptyTrial(t *testing.T) *studyTrial {
	t.Helper()
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	conn.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	r := repository.NewLearningRepository(db)
	tr := &studyTrial{t: t, repo: r, s: NewStudyService(r), task: "study", day: time.Date(2026, 12, 28, 16, 0, 0, 0, time.Local)}
	tr.s.now = func() time.Time { return tr.day }
	tr.createTask(tr.task)
	return tr
}
func newTrial(t *testing.T) *studyTrial {
	t.Helper()
	tr := newEmptyTrial(t)
	tr.do(StudyCommand{Action: "enroll", Course: "analyst"})
	return tr
}
func (tr *studyTrial) createTask(id string) {
	tr.t.Helper()
	if err := tr.repo.CreateTask(context.Background(), model.StudyTask{ID: id, Title: id, Status: model.TaskStatusInProgress}); err != nil {
		tr.t.Fatal(err)
	}
}
func (tr *studyTrial) do(c StudyCommand) StudyView {
	tr.t.Helper()
	c.Revision = tr.state.Revision
	state, err := tr.s.Workspace(context.Background(), tr.task, c)
	if err != nil {
		tr.t.Fatalf("action %+v: %v", c, err)
	}
	tr.state = state
	return state
}
func (tr *studyTrial) submit(choice int) model.StudyAnswer {
	tr.t.Helper()
	return tr.do(StudyCommand{Action: "submit", Choice: &choice, Attempt: tr.state.Open.ID}).History[0]
}
func TestStudyCorrection(t *testing.T) {
	tr := newTrial(t)
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	a := tr.submit(3)
	tr.do(StudyCommand{Action: "correct", Attempt: a.ID})
	b := tr.submit(2)
	if a.Correct || a.Question.Focus[a.Choice] != "AM,SB" || !b.Correct || b.Mode != "correction" || b.Question.ID != "B" || b.OriginalID != a.ID {
		t.Fatalf("incorrect correction %+v", b)
	}
	if len(tr.state.History) != 2 || tr.state.History[1].Choice != 3 {
		t.Fatal("original overwritten")
	}
}

func TestStudyNotes(t *testing.T) {
	tr := newTrial(t)
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	a := tr.submit(0)
	tr.do(StudyCommand{Action: "note", Attempt: a.ID, Note: " 漏看另一条路 "})
	if tr.do(StudyCommand{}).Notes[a.ID] != "漏看另一条路" {
		t.Fatal("note missing")
	}
}

func (tr *studyTrial) advance(days int) {
	tr.day = tr.day.AddDate(0, 0, days)
	tr.do(StudyCommand{})
}
func TestStudyAcrossDays(t *testing.T) {
	tr := newTrial(t)
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	first := tr.submit(3)
	tr.do(StudyCommand{Action: "correct", Attempt: first.ID})
	tr.submit(2)
	if r := tr.state.Reviews["flow"]; r.Due != "2026-12-29" || r.Streak != 0 {
		t.Fatalf("Monday %+v", r)
	}
	tr.advance(1)
	tr.do(StudyCommand{Action: "review", Lesson: "flow"})
	old := tr.state
	if tr.submit(2).Question.ID != "C" || tr.state.Reviews["flow"].Due != "2027-01-01" {
		t.Fatal("Tuesday review")
	}
	other := 0
	if _, err := tr.s.Workspace(context.Background(), tr.task, StudyCommand{Revision: old.Revision, Action: "submit", Attempt: old.Open.ID, Choice: &other}); err == nil {
		t.Fatal("concurrent answer changed result")
	}
	tr.advance(3)
	tr.do(StudyCommand{Action: "review", Lesson: "flow"})
	if tr.submit(0).Question.ID != "D" || tr.state.Reviews["flow"].Due != "" || tr.state.Reviews["flow"].Streak != 2 {
		t.Fatal("Friday pass")
	}
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	tr.submit(0)
	if tr.state.Reviews["flow"].Due != "2027-01-02" {
		t.Fatal("second mistake did not restart")
	}
}

func TestStudyTodayAndDeferrals(t *testing.T) {
	tr := newTrial(t)
	ctx := context.Background()
	check := func(mode string, count int, due string) {
		t.Helper()
		items, err := tr.s.Today(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if mode == "" && len(items) == 0 {
			return
		}
		if len(items) != 1 || items[0].Mode != mode || items[0].Count != count || items[0].Due != due {
			t.Fatalf("expected %s %s, got %+v", mode, due, items)
		}
	}
	check("learn", 0, "")
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	check("resume", 0, "")
	tr.submit(0)
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	tr.submit(2)
	if tr.state.Reviews["flow"].Streak != 0 {
		t.Fatal("early answer counted")
	}
	tr.advance(1)
	check("review", 1, "2026-12-29")
	tr.do(StudyCommand{Action: "review", Lesson: "flow"})
	tr.do(StudyCommand{Action: "hint", Attempt: tr.state.Open.ID})
	check("resume", 0, "")
	tr.submit(0)
	check("review", 1, "2026-12-29")
	task, err := tr.repo.GetTask(ctx, tr.task)
	if err != nil {
		t.Fatal(err)
	}
	task.Status = model.TaskStatusCompleted
	if err := tr.repo.SaveTask(ctx, task); err != nil {
		t.Fatal(err)
	}
	tr.advance(10)
	check("", 0, "")
	task.Status = model.TaskStatusInProgress
	if err := tr.repo.SaveTask(ctx, task); err != nil {
		t.Fatal(err)
	}
	check("review", 1, "2026-12-29")
	tr.do(StudyCommand{Action: "review", Lesson: "flow"})
	tr.submit(0)
	if len(tr.state.Reviews) != 1 || tr.state.Reviews["flow"].Due != "2027-01-09" {
		t.Fatal("one group per skill")
	}
	tr.advance(1)
	check("review", 1, "2027-01-09")
}
func TestStudyFirstPassOrNoVariation(t *testing.T) {
	tr := newTrial(t)
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	tr.submit(2)
	if len(tr.state.Reviews) != 0 {
		t.Fatal("correct first answer created review")
	}
	plan, err := tr.repo.Study(context.Background(), tr.task)
	if err != nil {
		t.Fatal(err)
	}
	plan.Data.Lessons[0].Questions = plan.Data.Lessons[0].Questions[:1]
	updateReview(&plan.Data, model.StudyAnswer{Lesson: "flow", Question: plan.Data.Lessons[0].Questions[0]}, tr.day)
	if r := plan.Data.Reviews["flow"]; !r.NeedsVariant || isDue(r, "2027-01-15") {
		t.Fatal("must request a new variant")
	}
}

func TestStudyUpgradeInPlace(t *testing.T) {
	tr := newTrial(t)
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	a := tr.submit(3)
	ctx := context.Background()
	old, err := tr.repo.Study(ctx, tr.task)
	if err != nil {
		t.Fatal(err)
	}
	old.Data.Lessons = old.Data.Lessons[:1]
	old.Revision++
	if err := tr.repo.SaveStudy(ctx, old); err != nil {
		t.Fatal(err)
	}
	if len(tr.do(StudyCommand{}).Available) == 0 {
		t.Fatal("not offered new courses")
	}
	tr.do(StudyCommand{Action: "upgrade"})
	if len(tr.state.Lessons) < 2 || len(tr.state.Available) > 0 || tr.state.History[0].ID != a.ID || tr.state.Reviews["flow"].Due != "2026-12-29" {
		t.Fatal("lost old progress")
	}
	tr.do(StudyCommand{Action: "open", Lesson: "route"})
	tr.submit(3)
	tr.advance(1)
	tr.do(StudyCommand{Action: "review", Lesson: "route"})
	if tr.submit(1).Question.ID != "C" || tr.state.Reviews["route"].Streak != 1 || tr.state.Reviews["flow"].Streak != 0 {
		t.Fatal("route review not independent")
	}
}

func TestStudyMixedModels(t *testing.T) {
	tr := newTrial(t)
	groups := map[string]bool{}
	for i := 0; i < 3; i++ {
		q := tr.do(StudyCommand{Action: "mixed"}).Open
		if q.Kind != "model" || len(q.Options) != 3 {
			t.Fatal("not a model choice")
		}
		today, err := tr.s.Today(context.Background())
		if err != nil || len(today) != 1 || today[0].Name != "图论混合练习" || today[0].Lesson != "" || q.Lesson != "" {
			t.Fatal("revealed the model")
		}
		plan, err := tr.repo.Study(context.Background(), tr.task)
		if err != nil {
			t.Fatal(err)
		}
		answer := tr.submit((plan.Data.Open.Question.Answer + 1) % 3)
		groups[answer.Lesson] = true
	}
	if len(groups) != 3 || len(tr.state.Reviews) != 3 {
		t.Fatal("missing mixed group")
	}
	tr.advance(1)
	for _, id := range []string{"tree", "route", "flow"} {
		q := tr.do(StudyCommand{Action: "review", Lesson: id}).Open
		if q.Lesson != id || q.Kind != id || len(q.Params) == 0 {
			t.Fatal("model mistake cannot return to the corresponding lesson")
		}
		tr.submit(0)
	}
	if tr.do(StudyCommand{Action: "open", Lesson: "tree"}).Open.Mode != "first" {
		t.Fatal("missing first independent lesson attempt")
	}
}

func TestStudyDataFlow(t *testing.T) {
	tr := newTrial(t)
	first := tr.do(StudyCommand{Action: "open", Lesson: "dfd"}).Open
	if first.DFD == nil || first.DFD.Blank != "out" || len(first.Params) != 0 {
		t.Fatal("wrong data flow")
	}
	a := tr.submit(0)
	if a.Correct || a.Question.Focus[a.Choice] != "out" || a.Question.DFD == nil {
		t.Fatal("no reference to source sentence")
	}
	tr.advance(1)
	next := tr.do(StudyCommand{Action: "review", Lesson: "dfd"}).Open
	if next.DFD == nil || next.DFD.Process == first.DFD.Process || next.DFD.Blank != "in" {
		t.Fatal("missing alternate diagram")
	}
}

func TestStudyRouteNextLesson(t *testing.T) {
	tr := newTrial(t)
	assertNext := func(want string) {
		t.Helper()
		if tr.state.NextLesson != want {
			t.Fatalf("route should offer %q, got %q", want, tr.state.NextLesson)
		}
	}
	assertNext("flow")
	tr.do(StudyCommand{Action: "position", Lesson: "route", Step: "intro"})
	assertNext("route")
	tr.do(StudyCommand{Action: "read", Lesson: "route"})
	assertNext("flow")
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	assertNext("")
	tr.submit(3)
	tr.advance(1)
	assertNext("")
	tr.do(StudyCommand{Action: "review", Lesson: "flow"})
	tr.submit(2)
	assertNext("flow")
	tr.do(StudyCommand{Action: "setGoal", Goal: &model.Goal{Weekdays: []int{1}, Minutes: 20}})
	assertNext("")
}
