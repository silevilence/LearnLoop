package service

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"learnloop/internal/model"

	"github.com/google/uuid"
)

func (s *PracticeService) UploadFile(ctx context.Context, practiceID, instanceID, kind, role, name, contentType string, source io.Reader) (model.PracticeFile, error) {
	practice, err := s.repository.GetPractice(ctx, practiceID)
	if err != nil {
		return model.PracticeFile{}, fmt.Errorf("get practice for upload: %w", err)
	}
	if kind != model.PracticeFileDocument && kind != model.PracticeFileResultImage {
		return model.PracticeFile{}, fmt.Errorf("%w: file kind is invalid", ErrInvalidInput)
	}
	if kind == model.PracticeFileDocument && (practice.Type != model.PracticeTypeOffline || (role != model.PracticeFileQuestion && role != model.PracticeFileAnswer)) {
		return model.PracticeFile{}, fmt.Errorf("%w: PDF role is invalid", ErrInvalidInput)
	}
	if kind == model.PracticeFileResultImage {
		instance, err := s.repository.GetInstance(ctx, instanceID)
		if instanceID == "" || err != nil || instance.PracticeID != practiceID {
			return model.PracticeFile{}, fmt.Errorf("%w: result image instance is invalid", ErrInvalidInput)
		}
	}
	if strings.TrimSpace(name) == "" || len([]rune(name)) > 255 || s.uploadDir == "" {
		return model.PracticeFile{}, fmt.Errorf("%w: upload file is invalid", ErrInvalidInput)
	}
	id, extension := uuid.NewString(), filepath.Ext(filepath.Base(name))
	if len(extension) > 12 {
		extension = ""
	}
	if kind == model.PracticeFileDocument && !strings.EqualFold(extension, ".pdf") {
		return model.PracticeFile{}, fmt.Errorf("%w: document must be a PDF", ErrInvalidInput)
	}
	if kind == model.PracticeFileResultImage && !isImageExtension(extension) {
		return model.PracticeFile{}, fmt.Errorf("%w: result must be an image", ErrInvalidInput)
	}
	if err := os.MkdirAll(s.uploadDir, 0o750); err != nil {
		return model.PracticeFile{}, fmt.Errorf("create upload directory: %w", err)
	}
	path, temporary := filepath.Join(s.uploadDir, id+strings.ToLower(extension)), filepath.Join(s.uploadDir, id+strings.ToLower(extension))+".tmp"
	file, err := os.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return model.PracticeFile{}, fmt.Errorf("create uploaded file: %w", err)
	}
	written, copyErr := io.Copy(file, io.LimitReader(source, maxPracticeUploadBytes+1))
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(temporary)
		if copyErr != nil {
			return model.PracticeFile{}, fmt.Errorf("store uploaded file: %w", copyErr)
		}
		return model.PracticeFile{}, fmt.Errorf("close uploaded file: %w", closeErr)
	}
	if written > maxPracticeUploadBytes {
		_ = os.Remove(temporary)
		return model.PracticeFile{}, fmt.Errorf("%w: uploaded file must not exceed 20 MB", ErrInvalidInput)
	}
	if err := os.Rename(temporary, path); err != nil {
		_ = os.Remove(temporary)
		return model.PracticeFile{}, fmt.Errorf("finalize uploaded file: %w", err)
	}
	stored := model.PracticeFile{ID: id, PracticeID: practiceID, InstanceID: instanceID, Kind: kind, Role: role, Name: filepath.Base(name), ContentType: contentTypeForExtension(extension, contentType), StoragePath: path}
	if err := s.repository.CreateFile(ctx, stored); err != nil {
		_ = os.Remove(path)
		return model.PracticeFile{}, fmt.Errorf("save uploaded file: %w", err)
	}
	return stored, nil
}

func (s *PracticeService) ListFiles(ctx context.Context, practiceID, instanceID string) ([]model.PracticeFile, error) {
	return s.repository.ListFiles(ctx, practiceID, instanceID)
}
func (s *PracticeService) GetFile(ctx context.Context, fileID string) (model.PracticeFile, error) {
	return s.repository.GetFile(ctx, fileID)
}
func (s *PracticeService) DeleteFile(ctx context.Context, fileID string) error {
	file, err := s.repository.GetFile(ctx, fileID)
	if err != nil {
		return err
	}
	if err := s.repository.DeleteFile(ctx, fileID); err != nil {
		return err
	}
	if err := os.Remove(file.StoragePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete uploaded file: %w", err)
	}
	return nil
}
func (s *PracticeService) UpdateFileRole(ctx context.Context, fileID, role string) (model.PracticeFile, error) {
	file, err := s.repository.GetFile(ctx, fileID)
	if err != nil {
		return model.PracticeFile{}, err
	}
	if file.Kind != model.PracticeFileDocument || (role != model.PracticeFileQuestion && role != model.PracticeFileAnswer) {
		return model.PracticeFile{}, fmt.Errorf("%w: PDF role is invalid", ErrInvalidInput)
	}
	practice, err := s.repository.GetPractice(ctx, file.PracticeID)
	if err != nil {
		return model.PracticeFile{}, err
	}
	if practice.Type != model.PracticeTypeOffline {
		return model.PracticeFile{}, fmt.Errorf("%w: PDF role is invalid", ErrInvalidInput)
	}
	file.Role = role
	if err := s.repository.SaveFile(ctx, file); err != nil {
		return model.PracticeFile{}, err
	}
	return file, nil
}

func contentTypeForExtension(extension, fallback string) string {
	switch strings.ToLower(extension) {
	case ".pdf":
		return "application/pdf"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	default:
		return fallback
	}
}
