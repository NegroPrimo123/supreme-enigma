package postgres

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"code-learning-platform/internal/domain"
)

type AssignmentRepository struct {
	db *gorm.DB
}

func NewAssignmentRepository(db *gorm.DB) domain.AssignmentRepository {
	return &AssignmentRepository{db: db}
}

func (r *AssignmentRepository) Create(assignment *domain.Assignment) error {
	result := r.db.Create(assignment)
	if result.Error != nil {
		return fmt.Errorf("failed to create assignment: %w", result.Error)
	}
	return nil
}

func (r *AssignmentRepository) GetByID(id uuid.UUID) (*domain.Assignment, error) {
	var assignment domain.Assignment
	result := r.db.Preload("Lesson.Module.Course").
		Preload("Files").
		First(&assignment, "id = ?", id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, domain.ErrAssignmentNotFound
		}
		return nil, fmt.Errorf("failed to get assignment: %w", result.Error)
	}
	return &assignment, nil
}

func (r *AssignmentRepository) GetByLesson(lessonID uuid.UUID) ([]*domain.Assignment, error) {
	var assignments []*domain.Assignment
	result := r.db.Where("lesson_id = ?", lessonID).
		Preload("Files").
		Find(&assignments)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to get assignments: %w", result.Error)
	}
	return assignments, nil
}

func (r *AssignmentRepository) Update(assignment *domain.Assignment) error {
	result := r.db.Save(assignment)
	if result.Error != nil {
		return fmt.Errorf("failed to update assignment: %w", result.Error)
	}
	return nil
}

func (r *AssignmentRepository) Delete(id uuid.UUID) error {
	result := r.db.Delete(&domain.Assignment{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete assignment: %w", result.Error)
	}
	return nil
}

func (r *AssignmentRepository) AddFile(file *domain.AssignmentFile) error {
	result := r.db.Create(file)
	if result.Error != nil {
		return fmt.Errorf("failed to add file: %w", result.Error)
	}
	return nil
}

func (r *AssignmentRepository) GetFiles(assignmentID uuid.UUID) ([]*domain.AssignmentFile, error) {
	var files []*domain.AssignmentFile
	result := r.db.Where("assignment_id = ?", assignmentID).Find(&files)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to get files: %w", result.Error)
	}
	return files, nil
}
