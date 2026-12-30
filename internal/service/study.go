package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"learnloop/internal/analyst"
	"learnloop/internal/config"
	"learnloop/internal/course"
	"learnloop/internal/model"
	"learnloop/internal/repository"
)

type StudyRepository interface {
	StudyTimers(context.Context, int64) ([]model.StudyPlan, error)
	ActiveStudyPlans(context.Context) ([]model.StudyPlan, error)
	ListTasks(context.Context) ([]model.StudyTask, error)
	GetTask(context.Context, string) (model.StudyTask, error)
	Study(context.Context, string) (model.StudyPlan, error)
	SaveStudy(context.Context, model.StudyPlan) error
}
type StudyService struct {
	ai       config.AIConfig
	provider *Provider
	repo     StudyRepository
	now      func() time.Time
}

func NewStudyService(r StudyRepository) *StudyService { return &StudyService{repo: r, now: time.Now} }

type StudyCommand struct {
	Ratings   []model.MockRating `json:"ratings"`
	Card      *model.MockDraft   `json:"card"`
	Version   string             `json:"version"`
	Item      string             `json:"item"`
	Limit     int                `json:"limit"`
	Confirmed bool               `json:"confirmed"`
	Paper     *PaperInput        `json:"paper"`
	Bank      []BankInput        `json:"bank"`
	Draft     *course.Draft      `json:"draft"`
	Goal      *model.Goal        `json:"goal"`
	Minutes   int                `json:"minutes"`
	Kind      string             `json:"kind"`
	Texts     []string           `json:"texts"`
	Point     string             `json:"point"`
	Mark      string             `json:"mark"`
	Note      string             `json:"note"`
	Attempt   string             `json:"attempt"`
	Choice    *int               `json:"choice"`
	Action    string             `json:"action"`
	Revision  int                `json:"revision"`
	Course    string             `json:"course"`
	Lesson    string             `json:"lesson"`
	Step      string             `json:"step"`
	Params    []int              `json:"params"`
}
type StudyView struct {
	Simulation *SimulationView                 `json:"simulation,omitempty"`
	Recall     *RecallBoard                    `json:"recall,omitempty"`
	Points     *PointBoard                     `json:"points,omitempty"`
	Forecast   *Forecast                       `json:"forecast,omitempty"`
	Daily      *DailyView                      `json:"daily,omitempty"`
	Coverage   []ProgressRow                   `json:"coverage,omitempty"`
	Path       *StudyPath                      `json:"path,omitempty"`
	Topics     []analyst.Topic                 `json:"topics,omitempty"`
	Scope      *analyst.Scope                  `json:"scope,omitempty"`
	Unmapped   []string                        `json:"unmapped,omitempty"`
	Library    []model.LibraryEntry            `json:"library,omitempty"`
	NextLesson string                          `json:"nextLesson,omitempty"`
	AI         *Provider                       `json:"ai,omitempty"`
	Exam       *ExamView                       `json:"exam,omitempty"`
	Exams      []model.ExamResult              `json:"exams,omitempty"`
	Preview    []BankRow                       `json:"preview,omitempty"`
	Goal       *model.Goal                     `json:"goal,omitempty"`
	Agenda     *Agenda                         `json:"agenda,omitempty"`
	ServerNow  int64                           `json:"serverNow"`
	Writings   []model.Writing                 `json:"writings,omitempty"`
	Available  []string                        `json:"available,omitempty"`
	Reviews    map[string]model.Review         `json:"reviews"`
	Notes      map[string]string               `json:"notes"`
	History    []model.StudyAnswer             `json:"history"`
	Open       *OpenQuestion                   `json:"open,omitempty"`
	TaskID     string                          `json:"taskId"`
	Title      string                          `json:"title"`
	Revision   int                             `json:"revision"`
	Course     string                          `json:"course"`
	Lessons    []course.Lesson                 `json:"lessons"`
	Progress   map[string]model.LessonProgress `json:"progress"`
	Current    string                          `json:"current"`
	Today      string                          `json:"today"`
}

func (s *StudyService) studyView(task model.StudyTask, p model.StudyPlan, now time.Time) StudyView {
	d := p.Data
	v := StudyView{TaskID: task.ID, Title: task.Title, Revision: p.Revision, Course: d.Course, Progress: d.Progress, Current: d.Current, Today: now.Format(time.DateOnly), Lessons: []course.Lesson{}}
	v.ServerNow = now.UnixMilli()
	if v.Progress == nil {
		v.Progress = map[string]model.LessonProgress{}
	}
	if active := d.ActiveMock(); active != nil {
		v.Simulation = currentSitting(active)
		v.Notes = map[string]string{}
		v.Progress = map[string]model.LessonProgress{}
		v.History = []model.StudyAnswer{}
		v.Current = ""
		return v
	}
	v.Notes = d.Notes
	if v.Notes == nil || d.Exam != nil {
		v.Notes = map[string]string{}
	}
	if d.Exam != nil {
		v.Exam = publicExam(d.Exam)
		v.History = []model.StudyAnswer{}
		return v
	}
	v.Exams = d.Exams
	if inProgram(&d) {
		scope := analyst.PublicScope()
		v.Scope = &scope
		v.Simulation = simulationOptions(&d)
		for i := range d.Program.Runs {
			v.Simulation.Runs = append(v.Simulation.Runs, scoreSitting(&p, &d.Program.Runs[i]).MockSummary)
		}
		v.Topics = analyst.Topics()
		v.Points = pointBoard(d.Writings, v.Today, v.Topics)
		v.Recall = recallBoard(&d, now)
		path := learningPath(&d, scope, v.Topics)
		v.Path = &path
		v.Coverage = progressReport(scope, d, append(p.NewAnswers, p.History...), v.Topics)
		v.Unmapped = d.Program.Unmapped
	}
	for _, item := range d.Library {
		v.Library = append(v.Library, item.Entry)
	}
	v.AI = s.provider
	for _, lesson := range d.Lessons {
		lesson.Questions = nil
		v.Lessons = append(v.Lessons, lesson)
	}
	v.Open = publicQuestion(d.Open)
	for _, l := range additions(&d) {
		v.Available = append(v.Available, l.Title)
	}
	v.Goal = d.Goal
	v.Agenda = agenda(&d, now, append(p.NewAnswers, p.History...))
	if v.Agenda == nil {
		if item := recommend(p, task.Title, v.Today); item.Mode == "learn" {
			v.NextLesson = item.Lesson
		}
	}
	v.Writings = publicWritings(d.Writings)
	v.Reviews = d.Reviews
	v.History = append(p.NewAnswers, p.History...)
	if v.History == nil {
		v.History = []model.StudyAnswer{}
	}
	v.Daily = dayEligibility(p, v.History, v)
	if v.Path != nil && d.Goal != nil {
		v.Forecast = forecast(d, v, now)
	}
	return v
}
func (s *StudyService) Workspace(ctx context.Context, id string, c StudyCommand) (StudyView, error) {
	task, err := s.repo.GetTask(ctx, id)
	if err != nil {
		return StudyView{}, fmt.Errorf("study task: %w", err)
	}
	plan, err := s.repo.Study(ctx, id)
	if err != nil {
		return StudyView{}, fmt.Errorf("study record: %w", err)
	}
	now := s.now()
	if err := s.settle(ctx, &plan, now); err != nil {
		return StudyView{}, err
	}
	if c.Action == "mockReport" || repeatedPlan(&plan, c) {
		return s.viewReport(task, plan, c.Attempt, now)
	}
	if c.Action == "collect" {
		return s.studyView(task, plan, now), nil
	}
	if c.Action == "" || c.Action == "prepare" && inProgram(&plan.Data) || c.Action == "enroll" && plan.Data.Course == c.Course && plan.Revision > 0 {
		return s.studyView(task, plan, now), nil
	}
	if replayed(plan, c, now) {
		return s.studyView(task, plan, now), nil
	}
	if plan.Revision != c.Revision {
		return StudyView{}, repository.ErrStudyConflict
	}
	if plan.Data.Exam != nil && c.Action != "saveExam" && c.Action != "finishExam" {
		return StudyView{}, ErrInvalidInput
	}
	if c.Action == "previewBank" && plan.Data.ActiveMock() != nil {
		return StudyView{}, ErrInvalidInput
	}
	if c.Action == "previewBank" {
		v := s.studyView(task, plan, now)
		v.Preview, err = previewBank(&plan.Data, c.Bank)
		return v, err
	}
	if err := s.apply(&plan, c, now); err != nil {
		return StudyView{}, fmt.Errorf("study action: %w", err)
	}
	syncSession(&plan)
	plan.Revision++
	if err := s.repo.SaveStudy(ctx, plan); err != nil {
		// The same answer may have been accepted after this request read the plan.
		// Only return a committed result. Never reapply a stale command.
		if errors.Is(err, repository.ErrStudyConflict) {
			latest, readErr := s.repo.Study(ctx, id)
			if readErr != nil {
				return StudyView{}, fmt.Errorf("read concurrent submission: %w", readErr)
			}
			if repeatedPlan(&latest, c) {
				return s.viewReport(task, latest, c.Attempt, now)
			}
			if replayed(latest, c, now) {
				return s.studyView(task, latest, now), nil
			}
		}
		return StudyView{}, fmt.Errorf("persist workspace: %w", err)
	}
	if c.Action == "gradeMock" || c.Action == "planMock" {
		return s.viewReport(task, plan, c.Attempt, now)
	}
	return s.studyView(task, plan, now), nil
}
func findLesson(d *model.StudyData, id string) *course.Lesson {
	for i := range d.Lessons {
		if d.Lessons[i].ID == id {
			return &d.Lessons[i]
		}
	}
	return nil
}

func additions(d *model.StudyData) []course.Lesson {
	var extra []course.Lesson
	if d.Course == "analyst" {
		for _, l := range course.Analyst() {
			if findLesson(d, l.ID) == nil {
				extra = append(extra, l)
			}
		}
	}
	return extra
}

func (s *StudyService) apply(p *model.StudyPlan, c StudyCommand, now time.Time) error {
	d := &p.Data
	if s := d.ActiveMock(); s != nil {
		return advanceSitting(p, s, c, now)
	}
	switch c.Action {
	case "gradeMock", "planMock":
		return markSitting(p, c, now)
	case "beginMock":
		return beginMock(d, c, now)
	case "openStep":
		return agendaSubject(p, c.Item, now)
	case "dailyRepeat":
		return voluntaryRepeat(p, c.Lesson, now)
	case "dailyStart", "dailyOpen", "dailyAppend", "dailyRefresh", "dailyClose":
		return manageSession(p, c, now)
	case "dailyLimit":
		if !inProgram(d) || c.Limit < 1 || c.Limit > maxDailyLimit {
			return ErrInvalidInput
		}
		d.Program.DailyLimit = c.Limit
		return nil
	case "startTopic":
		return startTopic(d, c, now)
	case "prepare":
		return prepareProgram(p)
	case "leaveProgram":
		if !inProgram(d) {
			return ErrInvalidInput
		}
		d.Program.Active = false
		return nil
	case "mockRules":
		return selectRules(d, c)
	case "startExam":
		return startExam(p, c.Minutes, now)
	case "saveExam", "finishExam":
		return saveExam(p, c, now)
	case "importBank":
		return importBank(d, c.Bank, c.Confirmed)
	case "withdrawBank":
		return withdrawBank(d, c.Attempt, c.Note)
	case "startPrivate":
		return startPrivate(d, c.Attempt)
	case "publish":
		if c.Draft == nil || !c.Confirmed {
			return ErrInvalidInput
		}
		l, err := c.Draft.Build()
		if err != nil {
			return err
		}
		for _, old := range d.Lessons {
			if old.Title == l.Title {
				return course.ContentIssue("任务中已有同名课程")
			}
		}
		if d.Course == "" {
			d.Course = "personal"
			d.Progress = map[string]model.LessonProgress{}
		}
		d.Lessons = append(d.Lessons, l)
		d.Current = l.ID
		return nil
	case "setGoal":
		return setGoal(p, c.Goal)
	case "skip":
		return skipExplanation(p, c.Lesson)
	case "diagnose":
		return practiceQuestion(p, c, now)
	case "startWriting", "saveWriting", "handIn", "rate", "rewrite", "transfer", "newDraft":
		return handleWriting(p, c, now)
	}
	if c.Action == "upgrade" && d.Course == "analyst" {
		d.Lessons = append(d.Lessons, additions(d)...)
		return nil
	}
	if c.Action == "enroll" {
		if p.Revision != 0 || c.Course != "analyst" {
			return ErrInvalidInput
		}
		d.Course = c.Course
		d.Lessons = course.Analyst()
		d.Progress = make(map[string]model.LessonProgress)
		for _, l := range d.Lessons {
			if err := course.Validate(l); err != nil {
				return fmt.Errorf("built-in lesson: %w", err)
			}
		}
		return nil
	}
	if c.Action == "mixed" {
		return openMixed(p)
	}
	if c.Action == "correct" || c.Action == "note" {
		return revisit(p, c)
	}
	if c.Action == "submit" || c.Action == "hint" || c.Action == "open" || c.Action == "review" {
		return practiceQuestion(p, c, now)
	}
	l := findLesson(d, c.Lesson)
	if l == nil {
		return ErrInvalidInput
	}
	switch c.Action {
	case "read", "position":
		progress := d.Progress[l.ID]
		if c.Action == "read" {
			if !progress.Read {
				progress.ReadOn = now.Format(time.DateOnly)
				spend(d, now.Format(time.DateOnly), 10)
			}
			progress.Skipped = false
			progress.Read = true
		} else {
			if c.Step != "intro" && c.Step != "lab" {
				return ErrInvalidInput
			}
			if l.Lab != nil {
				if !l.Lab.Accepts(c.Params) {
					return ErrInvalidInput
				}
			} else if len(c.Params) > 0 {
				if len(c.Params) != len(l.Warmup.Params) {
					return ErrInvalidInput
				}
				for _, n := range c.Params {
					if n < 1 || n > 12 {
						return ErrInvalidInput
					}
				}
			}
			progress.Step, progress.Params = c.Step, c.Params
		}
		d.Current = l.ID
		d.Progress[l.ID] = progress
		return nil
	default:
		return ErrInvalidInput
	}
}
