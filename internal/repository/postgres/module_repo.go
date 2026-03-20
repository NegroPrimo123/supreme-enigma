package postgres

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"code-learning-platform/internal/domain"
)

type ModuleRepository struct {
	db *gorm.DB
}

func NewModuleRepository(db *gorm.DB) domain.ModuleRepository {
	return &ModuleRepository{db: db}
}

func (r *ModuleRepository) Create(module *domain.Module) error {
	result := r.db.Create(module)
	if result.Error != nil {
		return fmt.Errorf("failed to create module: %w", result.Error)
	}
	return nil
}

func (r *ModuleRepository) GetByID(id uuid.UUID) (*domain.Module, error) {
	var module domain.Module
	result := r.db.Preload("Course").First(&module, "id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, domain.ErrModuleNotFound
		}
		return nil, fmt.Errorf("failed to get module: %w", result.Error)
	}
	return &module, nil
}

func (r *ModuleRepository) GetByCourse(courseID uuid.UUID) ([]*domain.Module, error) {
	var modules []*domain.Module
	result := r.db.Where("course_id = ?", courseID).
		Order("order_index ASC").
		Find(&modules)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to get modules: %w", result.Error)
	}
	return modules, nil
}

func (r *ModuleRepository) Update(module *domain.Module) error {
	result := r.db.Save(module)
	if result.Error != nil {
		return fmt.Errorf("failed to update module: %w", result.Error)
	}
	return nil
}

func (r *ModuleRepository) Delete(id uuid.UUID) error {
	result := r.db.Delete(&domain.Module{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete module: %w", result.Error)
	}
	return nil
}

func (r *ModuleRepository) UpdateOrder(moduleID uuid.UUID, newOrder int) error {
	result := r.db.Model(&domain.Module{}).
		Where("id = ?", moduleID).
		Update("order_index", newOrder)

	if result.Error != nil {
		return fmt.Errorf("failed to update module order: %w", result.Error)
	}
	return nil
}
