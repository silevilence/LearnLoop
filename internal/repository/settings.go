package repository

import (
	"context"
	"fmt"

	"learnloop/internal/model"

	"gorm.io/gorm"
)

type SettingsRepository interface {
	Get(ctx context.Context, key string) (model.AppSetting, error)
	Save(ctx context.Context, setting model.AppSetting) error
}

type GormSettingsRepository struct {
	db *gorm.DB
}

func NewSettingsRepository(db *gorm.DB) *GormSettingsRepository {
	return &GormSettingsRepository{db: db}
}

func (r *GormSettingsRepository) Get(ctx context.Context, key string) (model.AppSetting, error) {
	var setting model.AppSetting
	if err := r.db.WithContext(ctx).First(&setting, "key = ?", key).Error; err != nil {
		return model.AppSetting{}, fmt.Errorf("get setting %q: %w", key, err)
	}
	return setting, nil
}

func (r *GormSettingsRepository) Save(ctx context.Context, setting model.AppSetting) error {
	if err := r.db.WithContext(ctx).Save(&setting).Error; err != nil {
		return fmt.Errorf("save setting %q: %w", setting.Key, err)
	}
	return nil
}
