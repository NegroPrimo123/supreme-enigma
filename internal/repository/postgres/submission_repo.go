package postgres

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"code-learning-platform/internal/domain"
)

type SubmissionRepository struct {
	db *gorm.DB
}

func NewSubmissionRepository(db *gorm.DB) domain.SubmissionRepository {
	return &SubmissionRepository{db: db}
}

func (r *SubmissionRepository) Create(submission *domain.Submission) error {
	result := r.db.Create(submission)
	if result.Error != nil {
		return fmt.Errorf("failed to create submission: %w", result.Error)
	}
	return nil
}

func (r *SubmissionRepository) GetByID(id uuid.UUID) (*domain.Submission, error) {
	var submission domain.Submission
	result := r.db.Preload("Assignment.Lesson.Module.Course").
		Preload("Student").
		First(&submission, "id = ?", id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, domain.ErrSubmissionNotFound
		}
		return nil, fmt.Errorf("failed to get submission: %w", result.Error)
	}
	return &submission, nil
}

func (r *SubmissionRepository) GetByAssignment(assignmentID uuid.UUID, studentID uuid.UUID) ([]*domain.Submission, error) {
	var submissions []*domain.Submission
	query := r.db.Where("assignment_id = ?", assignmentID)

	if studentID != uuid.Nil {
		query = query.Where("student_id = ?", studentID)
	}

	result := query.Order("created_at DESC").Find(&submissions)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to get submissions: %w", result.Error)
	}
	return submissions, nil
}

func (r *SubmissionRepository) GetStudentSubmissions(studentID uuid.UUID) ([]*domain.Submission, error) {
	var submissions []*domain.Submission
	result := r.db.Where("student_id = ?", studentID).
		Preload("Assignment").
		Order("created_at DESC").
		Find(&submissions)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to get student submissions: %w", result.Error)
	}
	return submissions, nil
}

func (r *SubmissionRepository) Update(submission *domain.Submission) error {
	result := r.db.Save(submission)
	if result.Error != nil {
		return fmt.Errorf("failed to update submission: %w", result.Error)
	}
	return nil
}

func (r *SubmissionRepository) Delete(id uuid.UUID) error {
	result := r.db.Delete(&domain.Submission{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete submission: %w", result.Error)
	}
	return nil
}
