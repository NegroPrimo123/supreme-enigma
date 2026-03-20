package postgres

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"code-learning-platform/internal/domain"
)

type LessonRepository struct {
	db *gorm.DB
}

func NewLessonRepository(db *gorm.DB) domain.LessonRepository {
	return &LessonRepository{db: db}
}

func (r *LessonRepository) Create(lesson *domain.Lesson) error {
	result := r.db.Create(lesson)
	if result.Error != nil {
		return fmt.Errorf("failed to create lesson: %w", result.Error)
	}
	return nil
}

func (r *LessonRepository) GetByID(id uuid.UUID) (*domain.Lesson, error) {
	var lesson domain.Lesson
	result := r.db.Preload("Module.Course").First(&lesson, "id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, domain.ErrLessonNotFound
		}
		return nil, fmt.Errorf("failed to get lesson: %w", result.Error)
	}
	return &lesson, nil
}

func (r *LessonRepository) GetByModule(moduleID uuid.UUID) ([]*domain.Lesson, error) {
	var lessons []*domain.Lesson
	result := r.db.Where("module_id = ?", moduleID).
		Order("order_index ASC").
		Find(&lessons)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to get lessons: %w", result.Error)
	}
	return lessons, nil
}

func (r *LessonRepository) Update(lesson *domain.Lesson) error {
	result := r.db.Save(lesson)
	if result.Error != nil {
		return fmt.Errorf("failed to update lesson: %w", result.Error)
	}
	return nil
}

func (r *LessonRepository) Delete(id uuid.UUID) error {
	result := r.db.Delete(&domain.Lesson{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete lesson: %w", result.Error)
	}
	return nil
}

func (r *LessonRepository) UpdateOrder(lessonID uuid.UUID, newOrder int) error {
	result := r.db.Model(&domain.Lesson{}).
		Where("id = ?", lessonID).
		Update("order_index", newOrder)

	if result.Error != nil {
		return fmt.Errorf("failed to update lesson order: %w", result.Error)
	}
	return nil
}
