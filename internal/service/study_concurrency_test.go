package service

import (
	"context"
	"errors"
	"testing"

	"learnloop/internal/model"
	"learnloop/internal/repository"
)

// Commit a second tab's answer between the first tab's read and conditional write.
type submitInOtherTab struct {
	StudyRepository
	commit func()
}

func (r submitInOtherTab) SaveStudy(ctx context.Context, p model.StudyPlan) error {
	r.commit()
	return r.StudyRepository.SaveStudy(ctx, p)
}

func TestStudyOverlappingSubmissions(t *testing.T) {
	for _, tc := range []struct {
		name     string
		choice   int
		conflict bool
	}{
		{"same answer", 2, false},
		{"different answer", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tr := newTrial(t)
			tr.do(StudyCommand{Action: "open", Lesson: "flow"})
			tr.submit(3)
			tr.advance(1)
			start := tr.do(StudyCommand{Action: "review", Lesson: "flow"})
			other := NewStudyService(submitInOtherTab{StudyRepository: tr.repo, commit: func() { tr.submit(2) }})
			other.now = tr.s.now
			view, err := other.Workspace(context.Background(), tr.task, StudyCommand{
				Action: "submit", Attempt: start.Open.ID, Choice: &tc.choice, Revision: start.Revision,
			})
			if tc.conflict {
				if !errors.Is(err, repository.ErrStudyConflict) {
					t.Fatalf("expected conflict, got %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if view.Open != nil || view.Revision != start.Revision+1 || len(view.History) != 2 ||
					view.History[0].ID != start.Open.ID || !view.History[0].Correct || view.Reviews["flow"].Streak != 1 {
					t.Fatal("retry did not recover the first committed result")
				}
			}
			saved := tr.do(StudyCommand{})
			if saved.Open != nil || len(saved.History) != 2 || saved.History[0].Choice != 2 || saved.Reviews["flow"].Streak != 1 || saved.Revision != start.Revision+1 {
				t.Fatal("another submission changed the committed answer or advanced review twice")
			}
		})
	}
}
