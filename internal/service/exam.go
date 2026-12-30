package service

import (
	"context"
	"errors"
	"fmt"
	"learnloop/internal/repository"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"learnloop/internal/course"
	"learnloop/internal/model"
)

type PaperInput struct {
	Choices   []int    `json:"choices"`
	CaseTexts []string `json:"caseTexts"`
	Essay     string   `json:"essay"`
}
type ExamView struct {
	Rules    *model.ExamRules `json:"rules,omitempty"`
	ID       string           `json:"id"`
	Deadline int64            `json:"deadline"`
	Items    []*OpenQuestion  `json:"items"`
	Choices  []int            `json:"choices"`
	Case     model.Writing    `json:"case"`
	Essay    model.Writing    `json:"essay"`
}

func publicExam(p *model.MockPaper) *ExamView {
	if p == nil {
		return nil
	}
	parts := publicWritings([]model.Writing{p.Case, p.Essay})
	v := &ExamView{Rules: p.Rules, ID: p.ID, Deadline: p.Deadline, Case: parts[0], Essay: parts[1]}
	for i := range p.Objectives {
		a := &p.Objectives[i]
		v.Items = append(v.Items, publicQuestion(a))
		v.Choices = append(v.Choices, a.Choice)
	}
	return v
}

func startExam(p *model.StudyPlan, minutes int, now time.Time) error {
	d := &p.Data
	if minutes < 1 || minutes > 480 || d.Course != "analyst" || d.Exam != nil || d.Open != nil {
		return ErrInvalidInput
	}
	for _, w := range d.Writings {
		if w.Deadline != 0 && w.Submitted == "" {
			return course.ContentIssue("请先交卷正在计时的论文")
		}
	}
	mock := &model.MockPaper{Rules: shortRules(d, minutes), ID: uuid.NewString(), Deadline: now.Add(time.Duration(minutes) * time.Minute).UnixMilli(), Case: paperCase(), Essay: paperEssay()}
	questions := course.PaperQuestions()
	for _, id := range []string{"flow", "route", "tree", "dfd", "db", "design"} {
		l := findLesson(d, id)
		if l == nil {
			return course.ContentIssue("请先在学习路线添加新课，再开始模拟卷")
		}
		a := openAnswer(p, l, questions[id], "exam")
		a.Choice = -1
		mock.Objectives = append(mock.Objectives, *a)
	}
	d.Exam = mock
	return nil
}

func saveExam(plan *model.StudyPlan, c StudyCommand, now time.Time) error {
	p := plan.Data.Exam
	answers := c.Paper
	if p == nil || p.ID != c.Attempt || answers == nil || len(answers.Choices) != len(p.Objectives) || len(answers.CaseTexts) != len(p.Case.Items) || len([]rune(answers.Essay)) > 16000 {
		return ErrInvalidInput
	}
	for i, v := range answers.Choices {
		if v < -1 || v >= len(p.Objectives[i].Question.Options) {
			return ErrInvalidInput
		}
		p.Objectives[i].Choice = v
	}
	for i, v := range answers.CaseTexts {
		if len([]rune(v)) > 16000 {
			return ErrInvalidInput
		}
		p.Case.Items[i].Text = v
	}
	p.Essay.Items[0].Text = answers.Essay
	if c.Action == "finishExam" {
		gradeExam(plan, now, false)
	}
	return nil
}

func gradeExam(plan *model.StudyPlan, now time.Time, timeout bool) {
	d := &plan.Data
	p := d.Exam
	day := now.Format(time.DateOnly)
	result := model.ExamResult{Rules: p.Rules, ID: p.ID, Date: day, Timeout: timeout, CaseID: p.Case.ID, EssayID: p.Essay.ID}
	attempted := false
	for _, a := range p.Objectives {
		a.Sequence = plan.Revision + 1
		a.TaskID = plan.TaskID
		a.Date = day
		a.Correct = a.Choice == a.Question.Answer
		if a.Correct {
			result.Correct++
		}
		if a.Choice < 0 {
			result.Unanswered++
		} else {
			attempted = true
			updateReview(d, a, now)
		}
		plan.NewAnswers = append(plan.NewAnswers, a)
		result.Objectives = append(result.Objectives, a.ID)
	}
	for _, w := range []model.Writing{p.Essay, p.Case} {
		w.Submitted = day
		addWriting(d, w)
		for _, item := range w.Items {
			if strings.TrimSpace(item.Text) != "" {
				attempted = true
			}
		}
	}
	if attempted {
		plan.CheckIn = &model.CheckIn{ID: p.ID, TaskID: plan.TaskID, CheckInDate: day, Source: model.CheckInSourcePractice}
	}
	d.Exams = append([]model.ExamResult{result}, d.Exams...)
	d.Exam = nil
}

func (s *StudyService) settle(ctx context.Context, p *model.StudyPlan, now time.Time) error {
	for attempt := 0; expireTimedWork(p, now); attempt++ {
		syncSession(p)
		p.Revision++
		if err := s.repo.SaveStudy(ctx, *p); err != nil {
			if attempt < 2 && errors.Is(err, repository.ErrStudyConflict) {
				latest, readErr := s.repo.Study(ctx, p.TaskID)
				if readErr != nil {
					return fmt.Errorf("reload after simultaneous collection: %w", readErr)
				}
				*p = latest
				continue
			}
			return fmt.Errorf("save expired work: %w", err)
		}
		p.CheckIn = nil
		p.History = append(p.NewAnswers, p.History...)
		p.NewAnswers = nil
		break
	}
	return nil
}

func expireTimedWork(p *model.StudyPlan, now time.Time) bool {
	if exam := p.Data.Exam; exam != nil && now.UnixMilli() >= exam.Deadline {
		gradeExam(p, time.UnixMilli(exam.Deadline).In(now.Location()), true)
		return true
	}
	if s := p.Data.ActiveMock(); s != nil {
		return expireSitting(p, s, now)
	}
	return expireWritings(p, now)
}

type StudyTimer struct {
	TaskID    string `json:"taskId"`
	Writing   string `json:"writing"`
	Deadline  int64  `json:"deadline"`
	ServerNow int64  `json:"serverNow"`
}

func (s *StudyService) Timers(ctx context.Context) ([]StudyTimer, error) {
	at := s.now()
	now := at.UnixMilli()
	// An expired knowledge timer may have a live case timer behind it.
	rows, err := s.repo.StudyTimers(ctx, 0)
	if err != nil {
		return nil, fmt.Errorf("study timers: %w", err)
	}
	items := make([]StudyTimer, 0, len(rows))
	for _, row := range rows {
		if row.TimerDeadline <= now {
			plan, readErr := s.repo.Study(ctx, row.TaskID)
			if readErr != nil {
				return nil, fmt.Errorf("reload timer: %w", readErr)
			}
			if err := s.settle(ctx, &plan, at); err != nil {
				return nil, err
			}
			row.TimerDeadline, row.TimerWriting = plan.Data.Timer()
			if row.TimerDeadline <= now {
				continue
			}
		}
		items = append(items, StudyTimer{TaskID: row.TaskID, Writing: row.TimerWriting, Deadline: row.TimerDeadline, ServerNow: now})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Deadline < items[j].Deadline })
	return items, nil
}
