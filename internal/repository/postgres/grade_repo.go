package postgres

import (
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"code-learning-platform/internal/domain"
)

type GradeRepository struct {
	db *gorm.DB
}

func NewGradeRepository(db *gorm.DB) domain.GradeRepository {
	return &GradeRepository{db: db}
}

func (r *GradeRepository) Create(grade *domain.Grade) error {
	result := r.db.Create(grade)
	if result.Error != nil {
		return fmt.Errorf("failed to create grade: %w", result.Error)
	}
	return nil
}

func (r *GradeRepository) GetBySubmission(submissionID uuid.UUID) (*domain.Grade, error) {
	var grade domain.Grade
	result := r.db.Preload("GradedBy").First(&grade, "submission_id = ?", submissionID)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get grade: %w", result.Error)
	}
	return &grade, nil
}

func (r *GradeRepository) Update(grade *domain.Grade) error {
	result := r.db.Save(grade)
	if result.Error != nil {
		return fmt.Errorf("failed to update grade: %w", result.Error)
	}
	return nil
}
