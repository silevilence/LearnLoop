package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"learnloop/internal/model"
	"learnloop/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrInvalidInput = errors.New("invalid learning input")

const MaxNoteContentLength = 1_000_000

type LearningService struct {
	repository repository.LearningRepository
	now        func() time.Time
}

func NewLearningService(repository repository.LearningRepository) *LearningService {
	return &LearningService{repository: repository, now: time.Now}
}

type SaveTaskInput struct {
	Template    string
	Title       string
	Description string
	Status      string
}

type MaterialLinkInput struct {
	Name string
	URL  string
}

type SaveMaterialInput struct {
	Title string
	Type  string
	Links []MaterialLinkInput
}

type SaveNoteInput struct {
	Title   string
	Content string
}

type TaskSummary struct {
	Task           model.StudyTask
	CheckedInToday bool
}

func (s *LearningService) CreateTask(ctx context.Context, input SaveTaskInput) (model.StudyTask, error) {
	if err := validateTaskInput(input); err != nil {
		return model.StudyTask{}, err
	}
	task := model.StudyTask{ID: uuid.NewString(), Title: strings.TrimSpace(input.Title), Description: strings.TrimSpace(input.Description), Status: input.Status}
	if input.Template != "" {
		if input.Template != "analyst" {
			return model.StudyTask{}, ErrInvalidInput
		}
		plan := model.StudyPlan{TaskID: task.ID, Revision: 1}
		if err := prepareProgram(&plan); err != nil {
			return model.StudyTask{}, err
		}
		if err := s.repository.CreateTaskWithPlan(ctx, task, plan); err != nil {
			return model.StudyTask{}, fmt.Errorf("create exam preparation: %w", err)
		}
		return task, nil
	}
	if err := s.repository.CreateTask(ctx, task); err != nil {
		return model.StudyTask{}, fmt.Errorf("create task: %w", err)
	}
	return task, nil
}

func (s *LearningService) ListTasks(ctx context.Context) ([]TaskSummary, error) {
	tasks, err := s.repository.ListTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	checkIns, err := s.repository.ListCheckInsForDate(ctx, s.today())
	if err != nil {
		return nil, fmt.Errorf("list today check-ins: %w", err)
	}
	checkedIn := make(map[string]bool, len(checkIns))
	for _, checkIn := range checkIns {
		checkedIn[checkIn.TaskID] = true
	}
	summaries := make([]TaskSummary, 0, len(tasks))
	for _, task := range tasks {
		summaries = append(summaries, TaskSummary{Task: task, CheckedInToday: checkedIn[task.ID]})
	}
	return summaries, nil
}

func (s *LearningService) UpdateTask(ctx context.Context, id string, input SaveTaskInput) (model.StudyTask, error) {
	if err := validateTaskInput(input); err != nil {
		return model.StudyTask{}, err
	}
	task, err := s.repository.GetTask(ctx, id)
	if err != nil {
		return model.StudyTask{}, fmt.Errorf("get task for update: %w", err)
	}
	task.Title, task.Description, task.Status = strings.TrimSpace(input.Title), strings.TrimSpace(input.Description), input.Status
	if err := s.repository.SaveTask(ctx, task); err != nil {
		return model.StudyTask{}, fmt.Errorf("update task: %w", err)
	}
	return task, nil
}

func (s *LearningService) DeleteTask(ctx context.Context, id string) error {
	if err := s.repository.DeleteTask(ctx, id); err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	return nil
}

func (s *LearningService) CreateMaterial(ctx context.Context, taskID string, input SaveMaterialInput) (model.Material, []model.MaterialLink, error) {
	if err := validateMaterialInput(input); err != nil {
		return model.Material{}, nil, err
	}
	if _, err := s.repository.GetTask(ctx, taskID); err != nil {
		return model.Material{}, nil, fmt.Errorf("get task for material: %w", err)
	}
	material := model.Material{ID: uuid.NewString(), TaskID: taskID, Title: strings.TrimSpace(input.Title), Type: input.Type}
	links := materialLinks(material.ID, input.Links)
	if err := s.repository.CreateMaterial(ctx, material, links); err != nil {
		return model.Material{}, nil, fmt.Errorf("create material: %w", err)
	}
	return material, links, nil
}

func (s *LearningService) ListMaterials(ctx context.Context, taskID string) ([]model.Material, error) {
	if _, err := s.repository.GetTask(ctx, taskID); err != nil {
		return nil, fmt.Errorf("get task for materials: %w", err)
	}
	materials, err := s.repository.ListMaterials(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("list materials: %w", err)
	}
	return materials, nil
}

func (s *LearningService) GetMaterialLinks(ctx context.Context, materialID string) ([]model.MaterialLink, error) {
	links, err := s.repository.ListMaterialLinks(ctx, materialID)
	if err != nil {
		return nil, fmt.Errorf("list material links: %w", err)
	}
	return links, nil
}

func (s *LearningService) UpdateMaterial(ctx context.Context, id string, input SaveMaterialInput) (model.Material, []model.MaterialLink, error) {
	if err := validateMaterialInput(input); err != nil {
		return model.Material{}, nil, err
	}
	material, err := s.repository.GetMaterial(ctx, id)
	if err != nil {
		return model.Material{}, nil, fmt.Errorf("get material for update: %w", err)
	}
	material.Title, material.Type = strings.TrimSpace(input.Title), input.Type
	links := materialLinks(material.ID, input.Links)
	if err := s.repository.SaveMaterial(ctx, material, links); err != nil {
		return model.Material{}, nil, fmt.Errorf("update material: %w", err)
	}
	return material, links, nil
}

func (s *LearningService) DeleteMaterial(ctx context.Context, id string) error {
	if err := s.repository.DeleteMaterial(ctx, id); err != nil {
		return fmt.Errorf("delete material: %w", err)
	}
	return nil
}

func (s *LearningService) CreateNote(ctx context.Context, materialID string, input SaveNoteInput) (model.StudyNote, error) {
	if err := validateNoteInput(input); err != nil {
		return model.StudyNote{}, err
	}
	material, err := s.repository.GetMaterial(ctx, materialID)
	if err != nil {
		return model.StudyNote{}, fmt.Errorf("get material for note: %w", err)
	}
	note := model.StudyNote{ID: uuid.NewString(), MaterialID: materialID, Title: strings.TrimSpace(input.Title), Content: input.Content}
	if err := s.repository.CreateNote(ctx, note); err != nil {
		return model.StudyNote{}, fmt.Errorf("create note: %w", err)
	}
	if err := s.checkIn(ctx, material.TaskID, model.CheckInSourceNote); err != nil {
		return model.StudyNote{}, fmt.Errorf("auto check-in after note creation: %w", err)
	}
	return note, nil
}

func (s *LearningService) ListNotes(ctx context.Context, materialID string) ([]model.StudyNote, error) {
	if _, err := s.repository.GetMaterial(ctx, materialID); err != nil {
		return nil, fmt.Errorf("get material for notes: %w", err)
	}
	notes, err := s.repository.ListNotes(ctx, materialID)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	return notes, nil
}

func (s *LearningService) UpdateNote(ctx context.Context, id string, input SaveNoteInput) (model.StudyNote, error) {
	if err := validateNoteInput(input); err != nil {
		return model.StudyNote{}, err
	}
	note, err := s.repository.GetNote(ctx, id)
	if err != nil {
		return model.StudyNote{}, fmt.Errorf("get note for update: %w", err)
	}
	material, err := s.repository.GetMaterial(ctx, note.MaterialID)
	if err != nil {
		return model.StudyNote{}, fmt.Errorf("get material for note update: %w", err)
	}
	note.Title, note.Content = strings.TrimSpace(input.Title), input.Content
	if err := s.repository.SaveNote(ctx, note); err != nil {
		return model.StudyNote{}, fmt.Errorf("update note: %w", err)
	}
	if err := s.checkIn(ctx, material.TaskID, model.CheckInSourceNote); err != nil {
		return model.StudyNote{}, fmt.Errorf("auto check-in after note update: %w", err)
	}
	return note, nil
}

func (s *LearningService) DeleteNote(ctx context.Context, id string) error {
	if err := s.repository.DeleteNote(ctx, id); err != nil {
		return fmt.Errorf("delete note: %w", err)
	}
	return nil
}

func (s *LearningService) CheckInTasks(ctx context.Context, taskIDs []string) error {
	if len(taskIDs) == 0 {
		return fmt.Errorf("%w: at least one task is required", ErrInvalidInput)
	}
	seen := make(map[string]struct{}, len(taskIDs))
	uniqueTaskIDs := make([]string, 0, len(taskIDs))
	for _, taskID := range taskIDs {
		if _, ok := seen[taskID]; ok {
			continue
		}
		seen[taskID] = struct{}{}
		uniqueTaskIDs = append(uniqueTaskIDs, taskID)
	}
	// Verify every requested task before mutating check-ins. A nonexistent task
	// can no longer leave earlier tasks checked in while returning an error.
	for _, taskID := range uniqueTaskIDs {
		if _, err := s.repository.GetTask(ctx, taskID); err != nil {
			return fmt.Errorf("get task for check-in: %w", err)
		}
	}
	for _, taskID := range uniqueTaskIDs {
		if err := s.checkIn(ctx, taskID, model.CheckInSourceManual); err != nil {
			return fmt.Errorf("check in task: %w", err)
		}
	}
	return nil
}

func (s *LearningService) checkIn(ctx context.Context, taskID, source string) error {
	_, err := s.repository.CreateCheckInIfAbsent(ctx, model.CheckIn{ID: uuid.NewString(), TaskID: taskID, CheckInDate: s.today(), Source: source})
	return err
}

func (s *LearningService) today() string { return s.now().Format("2006-01-02") }

func validateTaskInput(input SaveTaskInput) error {
	if strings.TrimSpace(input.Title) == "" || len([]rune(strings.TrimSpace(input.Title))) > 200 {
		return fmt.Errorf("%w: task title must be 1-200 characters", ErrInvalidInput)
	}
	if input.Status != model.TaskStatusInProgress && input.Status != model.TaskStatusCompleted {
		return fmt.Errorf("%w: task status is invalid", ErrInvalidInput)
	}
	return nil
}

func validateMaterialInput(input SaveMaterialInput) error {
	if strings.TrimSpace(input.Title) == "" || len([]rune(strings.TrimSpace(input.Title))) > 200 {
		return fmt.Errorf("%w: material title must be 1-200 characters", ErrInvalidInput)
	}
	if input.Type != model.MaterialTypeBook && input.Type != model.MaterialTypeVideo && input.Type != model.MaterialTypeArticle {
		return fmt.Errorf("%w: material type is invalid", ErrInvalidInput)
	}
	for _, link := range input.Links {
		name, rawURL := strings.TrimSpace(link.Name), strings.TrimSpace(link.URL)
		if name == "" || rawURL == "" {
			return fmt.Errorf("%w: each material link needs a name and URL", ErrInvalidInput)
		}
		if len(rawURL) > 2048 {
			return fmt.Errorf("%w: material link URL must be at most 2048 characters", ErrInvalidInput)
		}
		parsedURL, err := url.ParseRequestURI(rawURL)
		scheme := strings.ToLower(parsedURL.Scheme)
		if err != nil || (scheme != "http" && scheme != "https") || parsedURL.Host == "" {
			return fmt.Errorf("%w: material link URL must use http or https", ErrInvalidInput)
		}
	}
	return nil
}

func validateNoteInput(input SaveNoteInput) error {
	if strings.TrimSpace(input.Title) == "" || len([]rune(strings.TrimSpace(input.Title))) > 200 {
		return fmt.Errorf("%w: note title must be 1-200 characters", ErrInvalidInput)
	}
	if len(input.Content) > MaxNoteContentLength {
		return fmt.Errorf("%w: note content must be at most %d bytes", ErrInvalidInput, MaxNoteContentLength)
	}
	return nil
}

func materialLinks(materialID string, inputs []MaterialLinkInput) []model.MaterialLink {
	links := make([]model.MaterialLink, 0, len(inputs))
	for _, input := range inputs {
		links = append(links, model.MaterialLink{ID: uuid.NewString(), MaterialID: materialID, Name: strings.TrimSpace(input.Name), URL: strings.TrimSpace(input.URL)})
	}
	return links
}

func IsNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }
