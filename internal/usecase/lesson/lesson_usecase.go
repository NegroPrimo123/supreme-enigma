package lesson

import (
	"fmt"

	"github.com/google/uuid"

	"code-learning-platform/internal/domain"
	"code-learning-platform/internal/pkg/logger"
)

type LessonUsecase struct {
	lessonRepo domain.LessonRepository
	moduleRepo domain.ModuleRepository
	courseRepo domain.CourseRepository
	logger     *logger.Logger
}

func NewLessonUsecase(lessonRepo domain.LessonRepository, moduleRepo domain.ModuleRepository, courseRepo domain.CourseRepository, logger *logger.Logger) domain.LessonUsecase {
	return &LessonUsecase{
		lessonRepo: lessonRepo,
		moduleRepo: moduleRepo,
		courseRepo: courseRepo,
		logger:     logger,
	}
}

func (u *LessonUsecase) Create(req *domain.CreateLessonRequest, moduleID uuid.UUID, teacherID uuid.UUID) (*domain.Lesson, error) {
	// Get module and check permissions
	module, err := u.moduleRepo.GetByID(moduleID)
	if err != nil {
		return nil, err
	}

	if module.Course.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}

	lesson := &domain.Lesson{
		ID:          uuid.New(),
		ModuleID:    moduleID,
		Title:       req.Title,
		ContentText: req.ContentText,
		ContentType: req.ContentType,
		OrderIndex:  req.OrderIndex,
	}

	if lesson.ContentType == "" {
		lesson.ContentType = "text"
	}

	if err := u.lessonRepo.Create(lesson); err != nil {
		u.logger.Errorf("Failed to create lesson: %v", err)
		return nil, fmt.Errorf("failed to create lesson")
	}

	return lesson, nil
}

func (u *LessonUsecase) Update(id uuid.UUID, req *domain.UpdateLessonRequest, teacherID uuid.UUID) (*domain.Lesson, error) {
	lesson, err := u.lessonRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if lesson.Module.Course.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}

	if req.Title != "" {
		lesson.Title = req.Title
	}
	if req.ContentText != "" {
		lesson.ContentText = req.ContentText
	}
	if req.ContentType != "" {
		lesson.ContentType = req.ContentType
	}
	if req.OrderIndex != nil {
		lesson.OrderIndex = *req.OrderIndex
	}

	if err := u.lessonRepo.Update(lesson); err != nil {
		u.logger.Errorf("Failed to update lesson: %v", err)
		return nil, fmt.Errorf("failed to update lesson")
	}

	return lesson, nil
}

func (u *LessonUsecase) Delete(id uuid.UUID, teacherID uuid.UUID) error {
	lesson, err := u.lessonRepo.GetByID(id)
	if err != nil {
		return err
	}

	if lesson.Module.Course.TeacherID != teacherID {
		return domain.ErrForbidden
	}

	return u.lessonRepo.Delete(id)
}

func (u *LessonUsecase) GetByModule(moduleID uuid.UUID, userID uuid.UUID, role domain.UserRole) ([]*domain.Lesson, error) {
	// Get module to check permissions
	module, err := u.moduleRepo.GetByID(moduleID)
	if err != nil {
		return nil, err
	}

	if role == domain.RoleStudent {
		enrolled, err := u.courseRepo.IsEnrolled(module.CourseID, userID)
		if err != nil {
			return nil, err
		}
		if !enrolled {
			return nil, domain.ErrForbidden
		}
	}

	return u.lessonRepo.GetByModule(moduleID)
}

func (u *LessonUsecase) GetByID(id uuid.UUID, userID uuid.UUID, role domain.UserRole) (*domain.Lesson, error) {
	lesson, err := u.lessonRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Check permissions
	if role == domain.RoleStudent {
		enrolled, err := u.courseRepo.IsEnrolled(lesson.Module.CourseID, userID)
		if err != nil {
			return nil, err
		}
		if !enrolled {
			return nil, domain.ErrForbidden
		}
	} else if role == domain.RoleTeacher {
		if lesson.Module.Course.TeacherID != userID {
			return nil, domain.ErrForbidden
		}
	}

	return lesson, nil
}
