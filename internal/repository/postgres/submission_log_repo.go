package postgres

import (
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"code-learning-platform/internal/domain"
)

type SubmissionLogRepository struct {
	db *gorm.DB
}

func NewSubmissionLogRepository(db *gorm.DB) domain.SubmissionLogRepository {
	return &SubmissionLogRepository{db: db}
}

func (r *SubmissionLogRepository) Create(log *domain.SubmissionLog) error {
	result := r.db.Create(log)
	if result.Error != nil {
		return fmt.Errorf("failed to create submission log: %w", result.Error)
	}
	return nil
}

func (r *SubmissionLogRepository) GetBySubmission(submissionID uuid.UUID) ([]*domain.SubmissionLog, error) {
	var logs []*domain.SubmissionLog
	result := r.db.Where("submission_id = ?", submissionID).
		Order("created_at ASC").
		Find(&logs)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to get submission logs: %w", result.Error)
	}
	return logs, nil
}
