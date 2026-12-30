package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"learnloop/internal/model"

	"gorm.io/gorm"
)

func TestLearningServiceValidatesInputs(t *testing.T) {
	validLink := MaterialLinkInput{Name: "官网", URL: "https://example.com/course"}
	tests := []struct {
		name string
		err  error
	}{
		{"empty task title", validateTaskInput(SaveTaskInput{Status: model.TaskStatusInProgress})},
		{"long task title", validateTaskInput(SaveTaskInput{Title: strings.Repeat("a", 201), Status: model.TaskStatusInProgress})},
		{"invalid task status", validateTaskInput(SaveTaskInput{Title: "任务", Status: "paused"})},
		{"valid task", validateTaskInput(SaveTaskInput{Title: "任务", Status: model.TaskStatusCompleted})},
		{"invalid material type", validateMaterialInput(SaveMaterialInput{Title: "教材", Type: "podcast"})},
		{"invalid material title", validateMaterialInput(SaveMaterialInput{Title: "", Type: model.MaterialTypeBook})},
		{"blank link", validateMaterialInput(SaveMaterialInput{Title: "教材", Type: model.MaterialTypeBook, Links: []MaterialLinkInput{{Name: "", URL: "https://example.com"}}})},
		{"javascript link", validateMaterialInput(SaveMaterialInput{Title: "教材", Type: model.MaterialTypeBook, Links: []MaterialLinkInput{{Name: "危险", URL: "javascript:alert(1)"}}})},
		{"link without host", validateMaterialInput(SaveMaterialInput{Title: "教材", Type: model.MaterialTypeBook, Links: []MaterialLinkInput{{Name: "坏链接", URL: "https:///path"}}})},
		{"long link", validateMaterialInput(SaveMaterialInput{Title: "教材", Type: model.MaterialTypeBook, Links: []MaterialLinkInput{{Name: "长链接", URL: "https://example.com/" + strings.Repeat("a", 2048)}}})},
		{"valid material", validateMaterialInput(SaveMaterialInput{Title: "教材", Type: model.MaterialTypeArticle, Links: []MaterialLinkInput{validLink}})},
		{"empty note title", validateNoteInput(SaveNoteInput{})},
		{"long note", validateNoteInput(SaveNoteInput{Title: "笔记", Content: strings.Repeat("a", MaxNoteContentLength+1)})},
		{"valid note", validateNoteInput(SaveNoteInput{Title: "笔记", Content: "内容"})},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if strings.HasPrefix(test.name, "valid") {
				if test.err != nil {
					t.Fatalf("validation error = %v", test.err)
				}
				return
			}
			if !errors.Is(test.err, ErrInvalidInput) {
				t.Fatalf("validation error = %v, want ErrInvalidInput", test.err)
			}
		})
	}
}

func TestLearningServiceWorkflow(t *testing.T) {
	ctx := context.Background()
	repo := newMemoryLearningRepository()
	service := NewLearningService(repo)
	service.now = func() time.Time { return time.Date(2026, 8, 1, 9, 0, 0, 0, time.FixedZone("CST", 8*3600)) }

	first, err := service.CreateTask(ctx, SaveTaskInput{Title: "  学习 Go  ", Description: "  并发  ", Status: model.TaskStatusInProgress})
	if err != nil || first.Title != "学习 Go" || first.Description != "并发" {
		t.Fatalf("CreateTask() = (%+v, %v)", first, err)
	}
	second, err := service.CreateTask(ctx, SaveTaskInput{Title: "复盘", Status: model.TaskStatusInProgress})
	if err != nil {
		t.Fatalf("create second task: %v", err)
	}
	updated, err := service.UpdateTask(ctx, first.ID, SaveTaskInput{Title: "学习 Go 进阶", Description: "channel", Status: model.TaskStatusCompleted})
	if err != nil || updated.Status != model.TaskStatusCompleted {
		t.Fatalf("UpdateTask() = (%+v, %v)", updated, err)
	}

	material, links, err := service.CreateMaterial(ctx, first.ID, SaveMaterialInput{Title: "  Go 文档 ", Type: model.MaterialTypeArticle, Links: []MaterialLinkInput{{Name: "官网", URL: "https://go.dev"}}})
	if err != nil || material.Title != "Go 文档" || len(links) != 1 {
		t.Fatalf("CreateMaterial() = (%+v, %+v, %v)", material, links, err)
	}
	if materials, err := service.ListMaterials(ctx, first.ID); err != nil || len(materials) != 1 {
		t.Fatalf("ListMaterials() = (%+v, %v)", materials, err)
	}
	if gotLinks, err := service.GetMaterialLinks(ctx, material.ID); err != nil || len(gotLinks) != 1 {
		t.Fatalf("GetMaterialLinks() = (%+v, %v)", gotLinks, err)
	}
	material, links, err = service.UpdateMaterial(ctx, material.ID, SaveMaterialInput{Title: "Go 文档更新", Type: model.MaterialTypeBook, Links: []MaterialLinkInput{{Name: "包文档", URL: "https://pkg.go.dev"}}})
	if err != nil || material.Type != model.MaterialTypeBook || len(links) != 1 || links[0].Name != "包文档" {
		t.Fatalf("UpdateMaterial() = (%+v, %+v, %v)", material, links, err)
	}

	note, err := service.CreateNote(ctx, material.ID, SaveNoteInput{Title: "  要点 ", Content: "# channel"})
	if err != nil || note.Title != "要点" {
		t.Fatalf("CreateNote() = (%+v, %v)", note, err)
	}
	if len(repo.checkIns) != 1 {
		t.Fatalf("auto check-ins = %d, want 1", len(repo.checkIns))
	}
	note, err = service.UpdateNote(ctx, note.ID, SaveNoteInput{Title: "更新要点", Content: "内容"})
	if err != nil || note.Title != "更新要点" || len(repo.checkIns) != 1 {
		t.Fatalf("UpdateNote() = (%+v, %v), check-ins %d", note, err, len(repo.checkIns))
	}
	if notes, err := service.ListNotes(ctx, material.ID); err != nil || len(notes) != 1 {
		t.Fatalf("ListNotes() = (%+v, %v)", notes, err)
	}

	if err := service.CheckInTasks(ctx, []string{first.ID, second.ID, second.ID}); err != nil {
		t.Fatalf("CheckInTasks() error = %v", err)
	}
	if len(repo.checkIns) != 2 {
		t.Fatalf("check-ins = %d, want 2", len(repo.checkIns))
	}
	tasks, err := service.ListTasks(ctx)
	if err != nil || len(tasks) != 2 || !tasks[0].CheckedInToday || !tasks[1].CheckedInToday {
		t.Fatalf("ListTasks() = (%+v, %v), want both checked in", tasks, err)
	}
	if err := service.DeleteNote(ctx, note.ID); err != nil {
		t.Fatalf("DeleteNote() error = %v", err)
	}
	if err := service.DeleteMaterial(ctx, material.ID); err != nil {
		t.Fatalf("DeleteMaterial() error = %v", err)
	}
	if err := service.DeleteTask(ctx, first.ID); err != nil {
		t.Fatalf("DeleteTask() error = %v", err)
	}
}

func TestLearningServiceRejectsMissingCheckInTaskBeforeMutation(t *testing.T) {
	ctx := context.Background()
	repo := newMemoryLearningRepository()
	repo.tasks["present"] = model.StudyTask{ID: "present", Title: "存在", Status: model.TaskStatusInProgress}
	service := NewLearningService(repo)
	if err := service.CheckInTasks(ctx, []string{"present", "missing"}); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("CheckInTasks() error = %v, want not found", err)
	}
	if len(repo.checkIns) != 0 {
		t.Fatalf("check-ins = %d, want no partial mutation", len(repo.checkIns))
	}
}

func TestLearningServicePropagatesMissingResources(t *testing.T) {
	ctx := context.Background()
	service := NewLearningService(newMemoryLearningRepository())
	validTask := SaveTaskInput{Title: "任务", Status: model.TaskStatusInProgress}
	validMaterial := SaveMaterialInput{Title: "教材", Type: model.MaterialTypeBook}
	validNote := SaveNoteInput{Title: "笔记"}

	tests := []struct {
		name string
		call func() error
	}{
		{"update task", func() error { _, err := service.UpdateTask(ctx, "missing", validTask); return err }},
		{"delete task", func() error { return service.DeleteTask(ctx, "missing") }},
		{"create material", func() error { _, _, err := service.CreateMaterial(ctx, "missing", validMaterial); return err }},
		{"list materials", func() error { _, err := service.ListMaterials(ctx, "missing"); return err }},
		{"update material", func() error { _, _, err := service.UpdateMaterial(ctx, "missing", validMaterial); return err }},
		{"delete material", func() error { return service.DeleteMaterial(ctx, "missing") }},
		{"create note", func() error { _, err := service.CreateNote(ctx, "missing", validNote); return err }},
		{"list notes", func() error { _, err := service.ListNotes(ctx, "missing"); return err }},
		{"update note", func() error { _, err := service.UpdateNote(ctx, "missing", validNote); return err }},
		{"delete note", func() error { return service.DeleteNote(ctx, "missing") }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); !IsNotFound(err) {
				t.Fatalf("error = %v, want record not found", err)
			}
		})
	}
}

type memoryLearningRepository struct {
	plans     map[string]model.StudyPlan
	tasks     map[string]model.StudyTask
	materials map[string]model.Material
	links     map[string][]model.MaterialLink
	notes     map[string]model.StudyNote
	checkIns  map[string]model.CheckIn
}

func (r *memoryLearningRepository) CreateTaskWithPlan(ctx context.Context, t model.StudyTask, p model.StudyPlan) error {
	if err := r.CreateTask(ctx, t); err != nil {
		return err
	}
	if r.plans == nil {
		r.plans = map[string]model.StudyPlan{}
	}
	r.plans[t.ID] = p
	return nil
}

func newMemoryLearningRepository() *memoryLearningRepository {
	return &memoryLearningRepository{tasks: map[string]model.StudyTask{}, materials: map[string]model.Material{}, links: map[string][]model.MaterialLink{}, notes: map[string]model.StudyNote{}, checkIns: map[string]model.CheckIn{}}
}

func (r *memoryLearningRepository) CreateTask(_ context.Context, task model.StudyTask) error {
	r.tasks[task.ID] = task
	return nil
}
func (r *memoryLearningRepository) ListTasks(_ context.Context) ([]model.StudyTask, error) {
	tasks := make([]model.StudyTask, 0, len(r.tasks))
	for _, task := range r.tasks {
		tasks = append(tasks, task)
	}
	return tasks, nil
}
func (r *memoryLearningRepository) GetTask(_ context.Context, id string) (model.StudyTask, error) {
	task, ok := r.tasks[id]
	if !ok {
		return model.StudyTask{}, gorm.ErrRecordNotFound
	}
	return task, nil
}
func (r *memoryLearningRepository) SaveTask(_ context.Context, task model.StudyTask) error {
	if _, ok := r.tasks[task.ID]; !ok {
		return gorm.ErrRecordNotFound
	}
	r.tasks[task.ID] = task
	return nil
}
func (r *memoryLearningRepository) DeleteTask(_ context.Context, id string) error {
	if _, ok := r.tasks[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(r.tasks, id)
	for materialID, material := range r.materials {
		if material.TaskID == id {
			_ = r.DeleteMaterial(context.Background(), materialID)
		}
	}
	for key, checkIn := range r.checkIns {
		if checkIn.TaskID == id {
			delete(r.checkIns, key)
		}
	}
	return nil
}
func (r *memoryLearningRepository) CreateMaterial(_ context.Context, material model.Material, links []model.MaterialLink) error {
	r.materials[material.ID] = material
	r.links[material.ID] = links
	return nil
}
func (r *memoryLearningRepository) ListMaterials(_ context.Context, taskID string) ([]model.Material, error) {
	materials := []model.Material{}
	for _, material := range r.materials {
		if material.TaskID == taskID {
			materials = append(materials, material)
		}
	}
	return materials, nil
}
func (r *memoryLearningRepository) GetMaterial(_ context.Context, id string) (model.Material, error) {
	material, ok := r.materials[id]
	if !ok {
		return model.Material{}, gorm.ErrRecordNotFound
	}
	return material, nil
}
func (r *memoryLearningRepository) ListMaterialLinks(_ context.Context, id string) ([]model.MaterialLink, error) {
	return r.links[id], nil
}
func (r *memoryLearningRepository) SaveMaterial(_ context.Context, material model.Material, links []model.MaterialLink) error {
	if _, ok := r.materials[material.ID]; !ok {
		return gorm.ErrRecordNotFound
	}
	r.materials[material.ID] = material
	r.links[material.ID] = links
	return nil
}
func (r *memoryLearningRepository) DeleteMaterial(_ context.Context, id string) error {
	if _, ok := r.materials[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(r.materials, id)
	delete(r.links, id)
	for noteID, note := range r.notes {
		if note.MaterialID == id {
			delete(r.notes, noteID)
		}
	}
	return nil
}
func (r *memoryLearningRepository) CreateNote(_ context.Context, note model.StudyNote) error {
	r.notes[note.ID] = note
	return nil
}
func (r *memoryLearningRepository) ListNotes(_ context.Context, materialID string) ([]model.StudyNote, error) {
	notes := []model.StudyNote{}
	for _, note := range r.notes {
		if note.MaterialID == materialID {
			notes = append(notes, note)
		}
	}
	return notes, nil
}
func (r *memoryLearningRepository) GetNote(_ context.Context, id string) (model.StudyNote, error) {
	note, ok := r.notes[id]
	if !ok {
		return model.StudyNote{}, gorm.ErrRecordNotFound
	}
	return note, nil
}
func (r *memoryLearningRepository) SaveNote(_ context.Context, note model.StudyNote) error {
	if _, ok := r.notes[note.ID]; !ok {
		return gorm.ErrRecordNotFound
	}
	r.notes[note.ID] = note
	return nil
}
func (r *memoryLearningRepository) DeleteNote(_ context.Context, id string) error {
	if _, ok := r.notes[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(r.notes, id)
	return nil
}
func (r *memoryLearningRepository) CreateCheckInIfAbsent(_ context.Context, checkIn model.CheckIn) (bool, error) {
	key := checkIn.TaskID + "/" + checkIn.CheckInDate
	if _, ok := r.checkIns[key]; ok {
		return false, nil
	}
	r.checkIns[key] = checkIn
	return true, nil
}
func (r *memoryLearningRepository) ListCheckInsForDate(_ context.Context, date string) ([]model.CheckIn, error) {
	checkIns := []model.CheckIn{}
	for _, checkIn := range r.checkIns {
		if checkIn.CheckInDate == date {
			checkIns = append(checkIns, checkIn)
		}
	}
	return checkIns, nil
}
