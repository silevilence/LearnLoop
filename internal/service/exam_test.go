package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestStudyExamPrivacyAndReview(t *testing.T) {
	tr := newTrial(t)
	tr.reject(StudyCommand{Action: "startExam", Minutes: -1})
	state := tr.do(StudyCommand{Action: "startExam", Minutes: 30})
	exam := state.Exam
	if exam == nil || len(exam.Items) != 6 || len(exam.Case.Items) != 2 || exam.Deadline != tr.day.Add(30*time.Minute).UnixMilli() {
		t.Fatal("incomplete mock")
	}
	bytes, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"answer":`, `"feedback":`, `"points":`, `"explanation":`} {
		if strings.Contains(string(bytes), key) {
			t.Fatal("leaked before hand-in", key)
		}
	}
	tr.reject(StudyCommand{Action: "open", Lesson: "flow"})
	tr.reject(StudyCommand{Action: "saveExam", Attempt: exam.ID, Paper: &PaperInput{Choices: []int{99}}})
	input := &PaperInput{Choices: []int{0, -1, 0, 1, 0, 2}, CaseTexts: []string{"问一", "问二"}, Essay: "项目原文"}
	tr.do(StudyCommand{Action: "saveExam", Attempt: exam.ID, Paper: input})
	if tr.do(StudyCommand{}).Exam.Case.Items[1].Text != "问二" || len(tr.state.History) != 0 {
		t.Fatal("lost paper or graded early")
	}
	result := tr.do(StudyCommand{Action: "finishExam", Attempt: exam.ID, Paper: input})
	if result.Exam != nil || len(result.Exams) != 1 || len(result.History) != 6 || len(result.Writings) != 2 || len(result.Reviews) == 0 {
		t.Fatal("did not release all three parts")
	}
	if len(result.Writings[0].Items[0].Points) == 0 || result.Writings[1].Items[0].Text != "项目原文" || result.Exams[0].Unanswered != 1 {
		t.Fatal("invalid result")
	}
	tr.reject(StudyCommand{Action: "finishExam", Attempt: exam.ID, Paper: input})
	tr.do(StudyCommand{Action: "rate", Attempt: result.Exams[0].EssayID, Point: "proof", Mark: "missed"})
	tr.do(StudyCommand{Action: "rewrite", Attempt: result.Exams[0].EssayID, Point: "proof"})
	if len(tr.state.Writings) != 3 || tr.state.Writings[0].Focus != "proof" {
		t.Fatal("exam feedback not actionable")
	}
}
func TestStudyExamDeadline(t *testing.T) {
	tr := newTrial(t)
	tr.do(StudyCommand{Action: "startExam", Minutes: 1})
	tr.day = tr.day.Add(61 * time.Second)
	today, err := tr.s.Today(context.Background())
	if err != nil || len(today) == 0 || today[0].Mode == "exam" {
		t.Error("expired exam recommended")
	}
	v := tr.do(StudyCommand{Action: "collect"})
	if len(v.Reviews) != 0 {
		t.Error("unanswered items counted as mistakes")
	}
	if v.Exam != nil || len(v.Exams) != 1 || !v.Exams[0].Timeout || v.Exams[0].Unanswered != 6 {
		t.Fatal("expiry")
	}
	if len(tr.do(StudyCommand{}).History) != 6 {
		t.Fatal("regraded")
	}
}
