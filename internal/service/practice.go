package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"learnloop/internal/model"
	"learnloop/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	TableCellPractice            = "practice"
	TableCellFixed               = "fixed"
	TableCellEmpty               = "empty"
	maxPracticeUploadBytes int64 = 20 << 20
)

type PracticeFrequency struct {
	Kind                string `json:"kind"`
	Weekdays            []int  `json:"weekdays,omitempty"`
	MonthDays           []int  `json:"monthDays,omitempty"`
	Cron                string `json:"cron,omitempty"`
	EbbinghausIntervals []int  `json:"ebbinghausIntervals,omitempty"`
}

type TableCell struct {
	Value string `json:"value"`
	State string `json:"state"`
}
type PracticeTable struct {
	Cells       [][]TableCell `json:"cells"`
	Mode        string        `json:"mode"`
	RandomCount int           `json:"randomCount,omitempty"`
}
type PracticeAssociationInput struct {
	ResourceType string `json:"resourceType"`
	ResourceID   string `json:"resourceId"`
}
type SavePracticeInput struct {
	Title        string                     `json:"title"`
	Type         string                     `json:"type"`
	Frequency    PracticeFrequency          `json:"frequency"`
	Table        PracticeTable              `json:"table"`
	PassingMode  string                     `json:"passingMode"`
	PassingValue int                        `json:"passingValue"`
	Associations []PracticeAssociationInput `json:"associations"`
}
type PracticeView struct {
	model.Practice
	Frequency        PracticeFrequency           `json:"frequency"`
	PendingFrequency *PracticeFrequency          `json:"pendingFrequency,omitempty"`
	Table            PracticeTable               `json:"table"`
	Associations     []model.PracticeAssociation `json:"associations"`
}
type PracticeTodo struct {
	Practice PracticeView           `json:"practice"`
	Instance model.PracticeInstance `json:"instance"`
	Overdue  bool                   `json:"overdue"`
}
type TableQuestionCell struct {
	ID       string `json:"id"`
	State    string `json:"state"`
	Value    string `json:"value"`
	Required bool   `json:"required"`
}
type TableQuestion struct {
	Cells [][]TableQuestionCell `json:"cells"`
}
type StartedPractice struct {
	Practice PracticeView           `json:"practice"`
	Instance model.PracticeInstance `json:"instance"`
	Question *TableQuestion         `json:"question,omitempty"`
}
type TableAnswer struct {
	CellID string `json:"cellId"`
	Value  string `json:"value"`
}
type SubmissionResult struct {
	Instance model.PracticeInstance `json:"instance"`
	Question *TableQuestion         `json:"question,omitempty"`
}

type PracticeService struct {
	repository repository.PracticeRepository
	uploadDir  string
	now        func() time.Time
}

func NewPracticeService(repo repository.PracticeRepository, uploadDir string) *PracticeService {
	return &PracticeService{repository: repo, uploadDir: uploadDir, now: time.Now}
}

func (s *PracticeService) Create(ctx context.Context, taskID string, input SavePracticeInput) (PracticeView, error) {
	if err := validatePracticeInput(input); err != nil {
		return PracticeView{}, err
	}
	if _, err := s.repository.GetTask(ctx, taskID); err != nil {
		return PracticeView{}, fmt.Errorf("get task for practice: %w", err)
	}
	associations, err := s.associations(ctx, taskID, input.Associations)
	if err != nil {
		return PracticeView{}, err
	}
	frequencyJSON, err := json.Marshal(normalizeFrequency(input.Frequency))
	if err != nil {
		return PracticeView{}, fmt.Errorf("encode practice frequency: %w", err)
	}
	tableJSON, err := json.Marshal(normalizeTable(input.Table))
	if err != nil {
		return PracticeView{}, fmt.Errorf("encode practice table: %w", err)
	}
	practice := model.Practice{ID: uuid.NewString(), TaskID: taskID, Title: strings.TrimSpace(input.Title), Type: input.Type, FrequencyJSON: string(frequencyJSON), TableJSON: string(tableJSON), PassingMode: input.PassingMode, PassingValue: input.PassingValue, NextDueDate: s.today()}
	for i := range associations {
		associations[i].ID, associations[i].PracticeID = uuid.NewString(), practice.ID
	}
	if err := s.repository.CreatePractice(ctx, practice, associations); err != nil {
		return PracticeView{}, fmt.Errorf("create practice: %w", err)
	}
	return s.view(ctx, practice)
}

func (s *PracticeService) Get(ctx context.Context, id string) (PracticeView, error) {
	practice, err := s.repository.GetPractice(ctx, id)
	if err != nil {
		return PracticeView{}, fmt.Errorf("get practice: %w", err)
	}
	practice, err = s.applyPendingFrequency(ctx, practice)
	if err != nil {
		return PracticeView{}, err
	}
	if err := s.ensureInstances(ctx, practice, s.today()); err != nil {
		return PracticeView{}, err
	}
	return s.view(ctx, practice)
}

func (s *PracticeService) ListForTask(ctx context.Context, taskID string) ([]PracticeView, error) {
	if _, err := s.repository.GetTask(ctx, taskID); err != nil {
		return nil, fmt.Errorf("get task for practices: %w", err)
	}
	practices, err := s.repository.ListPractices(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("list practices: %w", err)
	}
	return s.viewsAfterRefresh(ctx, practices)
}

func (s *PracticeService) ListTodos(ctx context.Context) ([]PracticeTodo, error) {
	practices, err := s.repository.ListAllPractices(ctx)
	if err != nil {
		return nil, fmt.Errorf("list practices for todos: %w", err)
	}
	if _, err := s.viewsAfterRefresh(ctx, practices); err != nil {
		return nil, err
	}
	instances, err := s.repository.ListPendingInstancesDueBy(ctx, s.today())
	if err != nil {
		return nil, err
	}
	items := make([]PracticeTodo, 0, len(instances))
	for _, instance := range instances {
		practice, err := s.repository.GetPractice(ctx, instance.PracticeID)
		if err != nil {
			return nil, err
		}
		view, err := s.view(ctx, practice)
		if err != nil {
			return nil, err
		}
		items = append(items, PracticeTodo{Practice: view, Instance: instance, Overdue: instance.ScheduledDate < s.today()})
	}
	return items, nil
}

func (s *PracticeService) Update(ctx context.Context, id string, input SavePracticeInput) (PracticeView, error) {
	if err := validatePracticeInput(input); err != nil {
		return PracticeView{}, err
	}
	practice, err := s.repository.GetPractice(ctx, id)
	if err != nil {
		return PracticeView{}, fmt.Errorf("get practice for update: %w", err)
	}
	associations, err := s.associations(ctx, practice.TaskID, input.Associations)
	if err != nil {
		return PracticeView{}, err
	}
	tableJSON, err := json.Marshal(normalizeTable(input.Table))
	if err != nil {
		return PracticeView{}, fmt.Errorf("encode practice table: %w", err)
	}
	practice.Title, practice.TableJSON, practice.PassingMode, practice.PassingValue = strings.TrimSpace(input.Title), string(tableJSON), input.PassingMode, input.PassingValue
	// Frequency changes affect scheduling, so use ChangeFrequency to guarantee
	// natural-day activation and an explanatory history record.
	if err := s.repository.SavePractice(ctx, practice); err != nil {
		return PracticeView{}, fmt.Errorf("save practice: %w", err)
	}
	for i := range associations {
		associations[i].ID, associations[i].PracticeID = uuid.NewString(), practice.ID
	}
	if err := s.repository.ReplacePracticeAssociations(ctx, practice.ID, associations); err != nil {
		return PracticeView{}, err
	}
	return s.view(ctx, practice)
}

func (s *PracticeService) ChangeFrequency(ctx context.Context, id string, frequency PracticeFrequency, note string) (PracticeView, error) {
	if err := validateFrequency(frequency); err != nil {
		return PracticeView{}, err
	}
	if strings.TrimSpace(note) == "" || len([]rune(strings.TrimSpace(note))) > 500 {
		return PracticeView{}, fmt.Errorf("%w: frequency change note must be 1-500 characters", ErrInvalidInput)
	}
	practice, err := s.repository.GetPractice(ctx, id)
	if err != nil {
		return PracticeView{}, fmt.Errorf("get practice for frequency change: %w", err)
	}
	frequencyJSON, err := json.Marshal(normalizeFrequency(frequency))
	if err != nil {
		return PracticeView{}, fmt.Errorf("encode pending frequency: %w", err)
	}
	effectiveDate := s.now().AddDate(0, 0, 1).Format("2006-01-02")
	practice.PendingFrequencyJSON, practice.PendingFrequencyDate, practice.PendingFrequencyNote = string(frequencyJSON), effectiveDate, strings.TrimSpace(note)
	if err := s.repository.SavePractice(ctx, practice); err != nil {
		return PracticeView{}, fmt.Errorf("save pending practice frequency: %w", err)
	}
	change := model.PracticeFrequencyChange{ID: uuid.NewString(), PracticeID: id, FrequencyJSON: string(frequencyJSON), Note: strings.TrimSpace(note), EffectiveDate: effectiveDate}
	if err := s.repository.CreateFrequencyChange(ctx, change); err != nil {
		return PracticeView{}, fmt.Errorf("record frequency change: %w", err)
	}
	return s.view(ctx, practice)
}

func (s *PracticeService) Delete(ctx context.Context, id string) error {
	files, err := s.repository.ListFiles(ctx, id, "")
	if err != nil {
		return fmt.Errorf("list practice files for deletion: %w", err)
	}
	if err := s.repository.DeletePractice(ctx, id); err != nil {
		return fmt.Errorf("delete practice: %w", err)
	}
	for _, file := range files {
		if err := os.Remove(file.StoragePath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("delete practice file %q: %w", file.Name, err)
		}
	}
	return nil
}
func (s *PracticeService) History(ctx context.Context, id string) ([]model.PracticeInstance, []model.PracticeFrequencyChange, error) {
	if _, err := s.repository.GetPractice(ctx, id); err != nil {
		return nil, nil, err
	}
	instances, err := s.repository.ListInstances(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	changes, err := s.repository.ListFrequencyChanges(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	return instances, changes, nil
}

func (s *PracticeService) practiceInstance(ctx context.Context, practiceID, instanceID string) (model.PracticeInstance, error) {
	instance, err := s.repository.GetInstance(ctx, instanceID)
	if err != nil {
		return model.PracticeInstance{}, fmt.Errorf("get practice instance: %w", err)
	}
	if instance.PracticeID != practiceID {
		return model.PracticeInstance{}, fmt.Errorf("%w: 这份记录不属于当前练习", ErrInvalidInput)
	}
	return instance, nil
}

func (s *PracticeService) Start(ctx context.Context, practiceID, instanceID string) (StartedPractice, error) {
	practice, err := s.Get(ctx, practiceID)
	if err != nil {
		return StartedPractice{}, err
	}
	var instance model.PracticeInstance
	if instanceID != "" {
		instance, err = s.practiceInstance(ctx, practiceID, instanceID)
	} else {
		instance, err = s.nextPendingInstance(ctx, practiceID)
	}
	if err != nil {
		return StartedPractice{}, fmt.Errorf("find practice instance: %w", err)
	}
	if instance.Status != model.PracticeInstancePending {
		return StartedPractice{}, fmt.Errorf("%w: this practice instance is already finished", ErrInvalidInput)
	}
	now := s.now()
	if instance.StartedAt == nil {
		instance.StartedAt = &now
	}
	if instance.TimerStatus == "" {
		instance.TimerStatus, instance.TimerStartedAt = model.TimerRunning, &now
	}
	if practice.Type == model.PracticeTypeTable && instance.ResultJSON == "" {
		question, err := questionForTable(practice.Table, instance.QuestionJSON)
		if err != nil {
			return StartedPractice{}, err
		}
		if instance.QuestionJSON == "" {
			selected, err := json.Marshal(questionIDs(question))
			if err != nil {
				return StartedPractice{}, fmt.Errorf("encode table question: %w", err)
			}
			instance.QuestionJSON = string(selected)
		}
		if err := s.repository.SaveInstance(ctx, instance); err != nil {
			return StartedPractice{}, err
		}
		return StartedPractice{Practice: practice, Instance: instance, Question: &question}, nil
	}
	if err := s.repository.SaveInstance(ctx, instance); err != nil {
		return StartedPractice{}, err
	}
	return StartedPractice{Practice: practice, Instance: instance}, nil
}

func (s *PracticeService) Pause(ctx context.Context, instanceID string) (model.PracticeInstance, error) {
	return s.transitionTimer(ctx, instanceID, false)
}
func (s *PracticeService) Resume(ctx context.Context, instanceID string) (model.PracticeInstance, error) {
	return s.transitionTimer(ctx, instanceID, true)
}
func (s *PracticeService) End(ctx context.Context, instanceID string) (model.PracticeInstance, error) {
	instance, err := s.repository.GetInstance(ctx, instanceID)
	if err != nil {
		return model.PracticeInstance{}, err
	}
	s.stopTimer(&instance, s.now())
	instance.TimerStatus = model.TimerEnded
	if err := s.repository.SaveInstance(ctx, instance); err != nil {
		return model.PracticeInstance{}, err
	}
	return instance, nil
}

func (s *PracticeService) SubmitTable(ctx context.Context, practiceID, instanceID string, answers []TableAnswer) (SubmissionResult, error) {
	practice, err := s.Get(ctx, practiceID)
	if err != nil {
		return SubmissionResult{}, err
	}
	if practice.Type != model.PracticeTypeTable {
		return SubmissionResult{}, fmt.Errorf("%w: this is not a table practice", ErrInvalidInput)
	}
	instance, err := s.practiceInstance(ctx, practiceID, instanceID)
	if err != nil {
		return SubmissionResult{}, fmt.Errorf("get table practice instance: %w", err)
	}
	if instance.Status != model.PracticeInstancePending {
		return SubmissionResult{}, fmt.Errorf("%w: this practice instance is already submitted", ErrInvalidInput)
	}
	question, err := questionForTable(practice.Table, instance.QuestionJSON)
	if err != nil {
		return SubmissionResult{}, err
	}
	answerByID := make(map[string]string, len(answers))
	for _, answer := range answers {
		answerByID[answer.CellID] = answer.Value
	}
	selected := questionIDs(question)
	correct, total := 0, len(selected)
	details := make(map[string]bool, total)
	for _, id := range selected {
		r, c, valid := parseTableCellID(id, practice.Table)
		if !valid {
			continue
		}
		expected := practice.Table.Cells[r][c].Value
		matches := strings.EqualFold(strings.TrimSpace(answerByID[id]), strings.TrimSpace(expected))
		details[id] = matches
		if matches {
			correct++
		}
	}
	passed := passes(practice.PassingMode, practice.PassingValue, correct, total)
	resultJSON, err := json.Marshal(map[string]any{"answers": answerByID, "correct": details})
	if err != nil {
		return SubmissionResult{}, fmt.Errorf("encode table result: %w", err)
	}
	now := s.now()
	s.stopTimer(&instance, now)
	instance.TimerStatus, instance.Status, instance.EndedAt, instance.ResultJSON, instance.CorrectCount, instance.TotalCount, instance.Passed = model.TimerEnded, model.PracticeInstanceCompleted, &now, string(resultJSON), correct, total, &passed
	if err := s.repository.SaveInstance(ctx, instance); err != nil {
		return SubmissionResult{}, err
	}
	if err := s.afterCompletion(ctx, &practice.Practice, passed); err != nil {
		return SubmissionResult{}, err
	}
	return SubmissionResult{Instance: instance, Question: &question}, nil
}

func (s *PracticeService) SubmitOffline(ctx context.Context, practiceID, instanceID, note string, passed bool) (model.PracticeInstance, error) {
	practice, err := s.Get(ctx, practiceID)
	if err != nil {
		return model.PracticeInstance{}, err
	}
	if practice.Type != model.PracticeTypeOffline {
		return model.PracticeInstance{}, fmt.Errorf("%w: this is not an offline practice", ErrInvalidInput)
	}
	instance, err := s.practiceInstance(ctx, practiceID, instanceID)
	if err != nil {
		return model.PracticeInstance{}, fmt.Errorf("get offline practice instance: %w", err)
	}
	if instance.Status != model.PracticeInstancePending {
		return model.PracticeInstance{}, fmt.Errorf("%w: this practice instance is already submitted", ErrInvalidInput)
	}
	now := s.now()
	s.stopTimer(&instance, now)
	resultJSON, err := json.Marshal(map[string]any{"note": strings.TrimSpace(note), "passed": passed})
	if err != nil {
		return model.PracticeInstance{}, fmt.Errorf("encode offline result: %w", err)
	}
	instance.TimerStatus, instance.Status, instance.EndedAt, instance.ResultJSON, instance.CompletionNote, instance.Passed = model.TimerEnded, model.PracticeInstanceCompleted, &now, string(resultJSON), strings.TrimSpace(note), &passed
	if err := s.repository.SaveInstance(ctx, instance); err != nil {
		return model.PracticeInstance{}, err
	}
	if err := s.afterCompletion(ctx, &practice.Practice, passed); err != nil {
		return model.PracticeInstance{}, err
	}
	return instance, nil
}

func (s *PracticeService) RescheduleTomorrow(ctx context.Context, practiceID, instanceID string) (model.PracticeInstance, error) {
	instance, err := s.practiceInstance(ctx, practiceID, instanceID)
	if err != nil {
		return model.PracticeInstance{}, fmt.Errorf("get instance for reschedule: %w", err)
	}
	if instance.Status != model.PracticeInstanceCompleted || instance.Passed == nil || *instance.Passed {
		return model.PracticeInstance{}, fmt.Errorf("%w: only a failed completed practice can be rescheduled", ErrInvalidInput)
	}
	date := s.now().AddDate(0, 0, 1).Format("2006-01-02")
	next := model.PracticeInstance{ID: uuid.NewString(), PracticeID: practiceID, ScheduledDate: date, Status: model.PracticeInstancePending}
	_, err = s.repository.CreateInstanceIfAbsent(ctx, next)
	if err != nil {
		return model.PracticeInstance{}, err
	}
	return s.repository.GetInstanceByPracticeDate(ctx, practiceID, date)
}

func (s *PracticeService) Ignore(ctx context.Context, instanceID string) (model.PracticeInstance, error) {
	instance, err := s.repository.GetInstance(ctx, instanceID)
	if err != nil {
		return model.PracticeInstance{}, err
	}
	if instance.Status != model.PracticeInstancePending {
		return model.PracticeInstance{}, fmt.Errorf("%w: only a pending practice can be ignored", ErrInvalidInput)
	}
	instance.Status = model.PracticeInstanceIgnored
	if err := s.repository.SaveInstance(ctx, instance); err != nil {
		return model.PracticeInstance{}, err
	}
	return instance, nil
}

func (s *PracticeService) viewsAfterRefresh(ctx context.Context, practices []model.Practice) ([]PracticeView, error) {
	views := make([]PracticeView, 0, len(practices))
	for _, practice := range practices {
		active, err := s.applyPendingFrequency(ctx, practice)
		if err != nil {
			return nil, err
		}
		if err := s.ensureInstances(ctx, active, s.today()); err != nil {
			return nil, err
		}
		view, err := s.view(ctx, active)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}
func (s *PracticeService) view(ctx context.Context, practice model.Practice) (PracticeView, error) {
	frequency, err := decodeFrequency(practice.FrequencyJSON)
	if err != nil {
		return PracticeView{}, err
	}
	table, err := decodeTable(practice.TableJSON)
	if err != nil {
		return PracticeView{}, err
	}
	associations, err := s.repository.ListPracticeAssociations(ctx, practice.ID)
	if err != nil {
		return PracticeView{}, err
	}
	view := PracticeView{Practice: practice, Frequency: frequency, Table: table, Associations: associations}
	if practice.PendingFrequencyJSON != "" {
		pending, err := decodeFrequency(practice.PendingFrequencyJSON)
		if err != nil {
			return PracticeView{}, err
		}
		view.PendingFrequency = &pending
	}
	return view, nil
}
func (s *PracticeService) applyPendingFrequency(ctx context.Context, practice model.Practice) (model.Practice, error) {
	if practice.PendingFrequencyJSON == "" || practice.PendingFrequencyDate > s.today() {
		return practice, nil
	}
	practice.FrequencyJSON, practice.PendingFrequencyJSON, practice.PendingFrequencyDate, practice.PendingFrequencyNote = practice.PendingFrequencyJSON, "", "", ""
	if err := s.repository.SavePractice(ctx, practice); err != nil {
		return model.Practice{}, fmt.Errorf("activate pending frequency: %w", err)
	}
	return practice, nil
}
func (s *PracticeService) ensureInstances(ctx context.Context, practice model.Practice, date string) error {
	frequency, err := decodeFrequency(practice.FrequencyJSON)
	if err != nil {
		return err
	}
	day, _ := time.Parse("2006-01-02", date)
	if frequency.Kind == model.FrequencyEbbinghaus {
		if practice.NextDueDate != "" && practice.NextDueDate <= date {
			_, err = s.repository.CreateInstanceIfAbsent(ctx, model.PracticeInstance{ID: uuid.NewString(), PracticeID: practice.ID, ScheduledDate: practice.NextDueDate, Status: model.PracticeInstancePending})
			return err
		}
		return nil
	}
	start := practice.CreatedAt
	if start.IsZero() {
		start = day
	}
	for cursor := dateOf(start); !cursor.After(day); cursor = cursor.AddDate(0, 0, 1) {
		if schedulesOn(frequency, cursor) {
			if _, err := s.repository.CreateInstanceIfAbsent(ctx, model.PracticeInstance{ID: uuid.NewString(), PracticeID: practice.ID, ScheduledDate: cursor.Format("2006-01-02"), Status: model.PracticeInstancePending}); err != nil {
				return err
			}
		}
	}
	return nil
}
func (s *PracticeService) nextPendingInstance(ctx context.Context, practiceID string) (model.PracticeInstance, error) {
	instances, err := s.repository.ListInstances(ctx, practiceID)
	if err != nil {
		return model.PracticeInstance{}, err
	}
	for index := len(instances) - 1; index >= 0; index-- {
		instance := instances[index]
		if instance.Status == model.PracticeInstancePending {
			return instance, nil
		}
	}
	return model.PracticeInstance{}, gorm.ErrRecordNotFound
}
func (s *PracticeService) transitionTimer(ctx context.Context, instanceID string, resume bool) (model.PracticeInstance, error) {
	instance, err := s.repository.GetInstance(ctx, instanceID)
	if err != nil {
		return model.PracticeInstance{}, err
	}
	now := s.now()
	if resume {
		if instance.TimerStatus != model.TimerPaused {
			return model.PracticeInstance{}, fmt.Errorf("%w: timer is not paused", ErrInvalidInput)
		}
		instance.TimerStatus, instance.TimerStartedAt = model.TimerRunning, &now
	} else {
		if instance.TimerStatus != model.TimerRunning {
			return model.PracticeInstance{}, fmt.Errorf("%w: timer is not running", ErrInvalidInput)
		}
		s.stopTimer(&instance, now)
		instance.TimerStatus = model.TimerPaused
	}
	if err := s.repository.SaveInstance(ctx, instance); err != nil {
		return model.PracticeInstance{}, err
	}
	return instance, nil
}
func (s *PracticeService) stopTimer(instance *model.PracticeInstance, now time.Time) {
	if instance.TimerStatus == model.TimerRunning && instance.TimerStartedAt != nil {
		instance.ActiveSeconds += int64(now.Sub(*instance.TimerStartedAt).Seconds())
		instance.TimerStartedAt = nil
	}
}
func (s *PracticeService) afterCompletion(ctx context.Context, practice *model.Practice, _ bool) error {
	if _, err := s.repository.CreateCheckInIfAbsent(ctx, model.CheckIn{ID: uuid.NewString(), TaskID: practice.TaskID, CheckInDate: s.today(), Source: model.CheckInSourcePractice}); err != nil {
		return fmt.Errorf("auto check in completed practice: %w", err)
	}
	frequency, err := decodeFrequency(practice.FrequencyJSON)
	if err != nil {
		return err
	}
	if frequency.Kind == model.FrequencyEbbinghaus {
		intervals := frequency.EbbinghausIntervals
		if len(intervals) == 0 {
			intervals = []int{1, 2, 4, 7, 15, 30}
		}
		step := practice.ReviewStep
		if step >= len(intervals) {
			step = len(intervals) - 1
		}
		practice.NextDueDate, practice.ReviewStep = s.now().AddDate(0, 0, intervals[step]).Format("2006-01-02"), practice.ReviewStep+1
		return s.repository.SavePractice(ctx, *practice)
	}
	return nil
}
func (s *PracticeService) associations(ctx context.Context, taskID string, inputs []PracticeAssociationInput) ([]model.PracticeAssociation, error) {
	seen := map[string]bool{}
	result := make([]model.PracticeAssociation, 0, len(inputs))
	for _, input := range inputs {
		key := input.ResourceType + ":" + input.ResourceID
		if seen[key] {
			continue
		}
		seen[key] = true
		switch input.ResourceType {
		case "material":
			material, err := s.repository.GetMaterial(ctx, input.ResourceID)
			if err != nil || material.TaskID != taskID {
				return nil, fmt.Errorf("%w: associated material must belong to this task", ErrInvalidInput)
			}
		case "note":
			note, err := s.repository.GetNote(ctx, input.ResourceID)
			if err != nil {
				return nil, fmt.Errorf("%w: associated note does not exist", ErrInvalidInput)
			}
			material, err := s.repository.GetMaterial(ctx, note.MaterialID)
			if err != nil || material.TaskID != taskID {
				return nil, fmt.Errorf("%w: associated note must belong to this task", ErrInvalidInput)
			}
		default:
			return nil, fmt.Errorf("%w: association type must be material or note", ErrInvalidInput)
		}
		result = append(result, model.PracticeAssociation{ResourceType: input.ResourceType, ResourceID: input.ResourceID})
	}
	return result, nil
}
func (s *PracticeService) today() string { return s.now().Format("2006-01-02") }

func validatePracticeInput(input SavePracticeInput) error {
	if strings.TrimSpace(input.Title) == "" || len([]rune(strings.TrimSpace(input.Title))) > 200 {
		return fmt.Errorf("%w: practice title must be 1-200 characters", ErrInvalidInput)
	}
	if input.Type != model.PracticeTypeTable && input.Type != model.PracticeTypeOffline {
		return fmt.Errorf("%w: practice type is invalid", ErrInvalidInput)
	}
	if err := validateFrequency(input.Frequency); err != nil {
		return err
	}
	if input.PassingMode != model.PassingAccuracy && input.PassingMode != model.PassingCorrectCount && input.PassingMode != model.PassingErrorCount {
		return fmt.Errorf("%w: passing mode is invalid", ErrInvalidInput)
	}
	if input.PassingValue < 0 || (input.PassingMode != model.PassingErrorCount && input.PassingValue < 1) || (input.PassingMode == model.PassingAccuracy && input.PassingValue > 100) {
		return fmt.Errorf("%w: passing value is invalid", ErrInvalidInput)
	}
	if input.Type == model.PracticeTypeTable {
		return validateTable(input.Table)
	}
	return nil
}
func validateFrequency(f PracticeFrequency) error {
	switch f.Kind {
	case model.FrequencyDaily:
	case model.FrequencyWeekly:
		for _, day := range f.Weekdays {
			if day < 0 || day > 6 {
				return fmt.Errorf("%w: weekday must be 0-6", ErrInvalidInput)
			}
		}
	case model.FrequencyMonthly:
		for _, day := range f.MonthDays {
			if day < 1 || day > 31 {
				return fmt.Errorf("%w: month day must be 1-31", ErrInvalidInput)
			}
		}
	case model.FrequencyCron:
		if len(strings.Fields(f.Cron)) != 5 {
			return fmt.Errorf("%w: custom schedule must contain five fields", ErrInvalidInput)
		}
	case model.FrequencyEbbinghaus:
		for _, interval := range f.EbbinghausIntervals {
			if interval < 1 || interval > 3650 {
				return fmt.Errorf("%w: review interval must be 1-3650 days", ErrInvalidInput)
			}
		}
	default:
		return fmt.Errorf("%w: frequency type is invalid", ErrInvalidInput)
	}
	return nil
}
func validateTable(table PracticeTable) error {
	if len(table.Cells) == 0 || len(table.Cells) > 50 {
		return fmt.Errorf("%w: table must contain 1-50 rows", ErrInvalidInput)
	}
	width := len(table.Cells[0])
	if width == 0 || width > 50 {
		return fmt.Errorf("%w: table must contain 1-50 columns", ErrInvalidInput)
	}
	count := 0
	for _, row := range table.Cells {
		if len(row) != width {
			return fmt.Errorf("%w: every table row must have the same number of cells", ErrInvalidInput)
		}
		for _, cell := range row {
			if cell.State != TableCellPractice && cell.State != TableCellFixed && cell.State != TableCellEmpty {
				return fmt.Errorf("%w: table cell state is invalid", ErrInvalidInput)
			}
			if len([]rune(cell.Value)) > 2000 {
				return fmt.Errorf("%w: table cell is too long", ErrInvalidInput)
			}
			if cell.State == TableCellPractice && strings.TrimSpace(cell.Value) != "" {
				count++
			}
		}
	}
	if count == 0 {
		return fmt.Errorf("%w: table needs at least one practice cell with an answer", ErrInvalidInput)
	}
	if table.Mode != "all" && table.Mode != "random" {
		return fmt.Errorf("%w: table mode is invalid", ErrInvalidInput)
	}
	if table.Mode == "random" && (table.RandomCount < 1 || table.RandomCount > count) {
		return fmt.Errorf("%w: random count must fit the number of practice cells", ErrInvalidInput)
	}
	return nil
}
func normalizeFrequency(f PracticeFrequency) PracticeFrequency {
	if f.Kind == model.FrequencyEbbinghaus && len(f.EbbinghausIntervals) == 0 {
		f.EbbinghausIntervals = []int{1, 2, 4, 7, 15, 30}
	}
	sort.Ints(f.Weekdays)
	sort.Ints(f.MonthDays)
	return f
}
func normalizeTable(t PracticeTable) PracticeTable {
	for r := range t.Cells {
		for c := range t.Cells[r] {
			t.Cells[r][c].Value = strings.TrimSpace(t.Cells[r][c].Value)
			if t.Cells[r][c].Value == "" {
				t.Cells[r][c].State = TableCellEmpty
			}
		}
	}
	return t
}
func decodeFrequency(raw string) (PracticeFrequency, error) {
	var f PracticeFrequency
	if err := json.Unmarshal([]byte(raw), &f); err != nil {
		return f, fmt.Errorf("decode practice frequency: %w", err)
	}
	return f, nil
}
func decodeTable(raw string) (PracticeTable, error) {
	var t PracticeTable
	if err := json.Unmarshal([]byte(raw), &t); err != nil {
		return t, fmt.Errorf("decode practice table: %w", err)
	}
	return t, nil
}
func dateOf(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, value.Location())
}
func schedulesOn(f PracticeFrequency, date time.Time) bool {
	switch f.Kind {
	case model.FrequencyDaily:
		return true
	case model.FrequencyWeekly:
		if len(f.Weekdays) == 0 {
			return date.Weekday() == time.Monday
		}
		for _, weekday := range f.Weekdays {
			if int(date.Weekday()) == weekday {
				return true
			}
		}
		return false
	case model.FrequencyMonthly:
		days := f.MonthDays
		if len(days) == 0 {
			days = []int{1}
		}
		for _, day := range days {
			if date.Day() == day {
				return true
			}
		}
		return false
	case model.FrequencyCron:
		fields := strings.Fields(f.Cron)
		return cronPartMatches(fields[2], date.Day(), 1, 31) && cronPartMatches(fields[3], int(date.Month()), 1, 12) && cronPartMatches(fields[4], int(date.Weekday()), 0, 6)
	}
	return false
}
func cronPartMatches(part string, value, min, max int) bool {
	for _, choice := range strings.Split(part, ",") {
		if choice == "*" {
			return true
		}
		if strings.HasPrefix(choice, "*/") {
			n, _ := strconv.Atoi(strings.TrimPrefix(choice, "*/"))
			if n > 0 && (value-min)%n == 0 {
				return true
			}
			continue
		}
		if strings.Contains(choice, "/") {
			startText, stepText, _ := strings.Cut(choice, "/")
			start, startErr := strconv.Atoi(startText)
			step, stepErr := strconv.Atoi(stepText)
			if startErr == nil && stepErr == nil && step > 0 && value >= start && (value-start)%step == 0 {
				return true
			}
			continue
		}
		if strings.Contains(choice, "-") {
			a, b, ok := strings.Cut(choice, "-")
			start, e1 := strconv.Atoi(a)
			end, e2 := strconv.Atoi(b)
			if ok && e1 == nil && e2 == nil && value >= start && value <= end {
				return true
			}
			continue
		}
		n, err := strconv.Atoi(choice)
		if err == nil && n == value {
			return true
		}
	}
	return false
}
func questionForTable(table PracticeTable, rawIDs string) (TableQuestion, error) {
	selected := map[string]bool{}
	if rawIDs != "" {
		var ids []string
		if err := json.Unmarshal([]byte(rawIDs), &ids); err != nil {
			return TableQuestion{}, fmt.Errorf("decode table question: %w", err)
		}
		for _, id := range ids {
			if _, _, ok := parseTableCellID(id, table); ok {
				selected[id] = true
			}
		}
	} else {
		for r, row := range table.Cells {
			for c, cell := range row {
				if cell.State == TableCellPractice && strings.TrimSpace(cell.Value) != "" {
					selected[fmt.Sprintf("%d:%d", r, c)] = true
				}
			}
		}
	}
	if table.Mode == "random" && rawIDs == "" {
		ids := make([]string, 0, len(selected))
		for id := range selected {
			ids = append(ids, id)
		}
		rand.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
		selected = map[string]bool{}
		for _, id := range ids[:table.RandomCount] {
			selected[id] = true
		}
	}
	question := TableQuestion{Cells: make([][]TableQuestionCell, len(table.Cells))}
	for r, row := range table.Cells {
		question.Cells[r] = make([]TableQuestionCell, len(row))
		for c, cell := range row {
			id := fmt.Sprintf("%d:%d", r, c)
			value := cell.Value
			if cell.State == TableCellPractice {
				value = ""
			}
			question.Cells[r][c] = TableQuestionCell{ID: id, State: cell.State, Value: value, Required: selected[id]}
		}
	}
	return question, nil
}

func parseTableCellID(id string, table PracticeTable) (int, int, bool) {
	row, column, found := strings.Cut(id, ":")
	if !found {
		return 0, 0, false
	}
	r, rowErr := strconv.Atoi(row)
	c, columnErr := strconv.Atoi(column)
	if rowErr != nil || columnErr != nil || r < 0 || r >= len(table.Cells) || c < 0 || c >= len(table.Cells[r]) || table.Cells[r][c].State != TableCellPractice {
		return 0, 0, false
	}
	return r, c, true
}

func questionIDs(question TableQuestion) []string {
	ids := []string{}
	for _, row := range question.Cells {
		for _, cell := range row {
			if cell.Required {
				ids = append(ids, cell.ID)
			}
		}
	}
	return ids
}

func passes(mode string, value, correct, total int) bool {
	if mode == model.PassingCorrectCount {
		return correct >= value
	}
	if mode == model.PassingErrorCount {
		return total-correct <= value
	}
	return total > 0 && correct*100 >= value*total
}

func isImageExtension(extension string) bool {
	switch strings.ToLower(extension) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		return true
	default:
		return false
	}
}
