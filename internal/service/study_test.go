package service

import (
	"context"
	"learnloop/internal/config"
	"learnloop/internal/database"
	"learnloop/internal/model"
	"learnloop/internal/repository"
	"testing"
	"time"
)

type studyTrial struct {
	t     *testing.T
	repo  *repository.GormLearningRepository
	s     *StudyService
	day   time.Time
	task  string
	state StudyView
}

func newTrial(t *testing.T) *studyTrial {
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
	if a.Correct || a.Question.Focus[a.Choice] != "AM,SB" || !b.Correct || b.Mode != "correction" || b.Question.ID != "B" {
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
