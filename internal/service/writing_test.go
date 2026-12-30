package service

import (
	"context"
	"testing"
)

func (tr *studyTrial) reject(c StudyCommand) {
	tr.t.Helper()
	c.Revision = tr.state.Revision
	if _, err := tr.s.Workspace(context.Background(), tr.task, c); err == nil {
		tr.t.Fatalf("unexpectedly accepted %s", c.Action)
	}
}
func TestStudyCaseWriting(t *testing.T) {
	tr := newTrial(t)
	draft := tr.do(StudyCommand{Action: "startWriting", Kind: "case"}).Writings[0]
	if len(draft.Items) != 2 || len(draft.Items[0].Points) != 0 {
		t.Fatal("rubric must be withheld")
	}
	tr.reject(StudyCommand{Action: "rate", Attempt: draft.ID, Point: "second", Mark: "met"})
	tr.reject(StudyCommand{Action: "handIn", Attempt: draft.ID, Texts: []string{"只写一题"}})
	texts := []string{"两条支路加起来只有 7。", "把 A 到 M 增加 1。"}
	tr.do(StudyCommand{Action: "saveWriting", Attempt: draft.ID, Texts: texts})
	if tr.do(StudyCommand{}).Writings[0].Items[1].Text != texts[1] {
		t.Fatal("lost draft")
	}
	submitted := tr.do(StudyCommand{Action: "handIn", Attempt: draft.ID, Texts: texts}).Writings[0]
	if submitted.Submitted == "" || len(submitted.Items[1].Points) < 2 || submitted.Items[0].Points[0].Mark != "" {
		t.Fatal("missing pending rubric")
	}
	tr.reject(StudyCommand{Action: "saveWriting", Attempt: draft.ID, Texts: texts})
	tr.do(StudyCommand{Action: "rate", Attempt: draft.ID, Point: "first", Mark: "met"})
	tr.do(StudyCommand{Action: "rate", Attempt: draft.ID, Point: "second", Mark: "missed"})
	tr.reject(StudyCommand{Action: "rewrite", Attempt: draft.ID, Point: "first"})
	next := tr.do(StudyCommand{Action: "rewrite", Attempt: draft.ID, Point: "second"}).Writings[0]
	if next.Parent != draft.ID || next.Focus != "second" || len(next.Items) != 1 || next.Items[0].Text != "" || next.Title != "寻找另一种方案" {
		t.Fatal("expected one focused task")
	}
	tr.reject(StudyCommand{Action: "rewrite", Attempt: draft.ID, Point: "second"})
	tr.do(StudyCommand{Action: "handIn", Attempt: next.ID, Texts: []string{"提高 S 到 B 的容量"}})
	list := tr.do(StudyCommand{}).Writings
	if len(list[0].Items[0].Points) != 1 || list[1].Items[1].Text != texts[1] || list[1].Items[1].Points[0].Mark != "met" {
		t.Fatal("original answer or self-evaluation overwritten")
	}
}
