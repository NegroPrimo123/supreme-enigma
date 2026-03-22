package module

import (
	"fmt"

	"github.com/google/uuid"

	"code-learning-platform/internal/domain"
	"code-learning-platform/internal/pkg/logger"
)

type ModuleUsecase struct {
	moduleRepo domain.ModuleRepository
	courseRepo domain.CourseRepository
	logger     *logger.Logger
}

func NewModuleUsecase(moduleRepo domain.ModuleRepository, courseRepo domain.CourseRepository, logger *logger.Logger) domain.ModuleUsecase {
	return &ModuleUsecase{
		moduleRepo: moduleRepo,
		courseRepo: courseRepo,
		logger:     logger,
	}
}

func (u *ModuleUsecase) Create(req *domain.CreateModuleRequest, courseID uuid.UUID, teacherID uuid.UUID) (*domain.Module, error) {
	// Check if course exists and belongs to teacher
	course, err := u.courseRepo.GetByID(courseID)
	if err != nil {
		return nil, err
	}

	if course.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}

	module := &domain.Module{
		ID:          uuid.New(),
		CourseID:    courseID,
		Title:       req.Title,
		Description: req.Description,
		OrderIndex:  req.OrderIndex,
	}

	if err := u.moduleRepo.Create(module); err != nil {
		u.logger.Errorf("Failed to create module: %v", err)
		return nil, fmt.Errorf("failed to create module")
	}

	return module, nil
}

func (u *ModuleUsecase) Update(id uuid.UUID, req *domain.UpdateModuleRequest, teacherID uuid.UUID) (*domain.Module, error) {
	module, err := u.moduleRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Verify teacher owns the course
	if module.Course.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}

	if req.Title != "" {
		module.Title = req.Title
	}
	if req.Description != "" {
		module.Description = req.Description
	}
	if req.OrderIndex != 0 {
		module.OrderIndex = req.OrderIndex
	}

	if err := u.moduleRepo.Update(module); err != nil {
		u.logger.Errorf("Failed to update module: %v", err)
		return nil, fmt.Errorf("failed to update module")
	}

	return module, nil
}

func (u *ModuleUsecase) Delete(id uuid.UUID, teacherID uuid.UUID) error {
	module, err := u.moduleRepo.GetByID(id)
	if err != nil {
		return err
	}

	if module.Course.TeacherID != teacherID {
		return domain.ErrForbidden
	}

	return u.moduleRepo.Delete(id)
}

func (u *ModuleUsecase) GetByCourse(courseID uuid.UUID, userID uuid.UUID, role domain.UserRole) ([]*domain.Module, error) {
	// Check permissions for students
	if role == domain.RoleStudent {
		enrolled, err := u.courseRepo.IsEnrolled(courseID, userID)
		if err != nil {
			return nil, err
		}
		if !enrolled {
			return nil, domain.ErrForbidden
		}
	}

	return u.moduleRepo.GetByCourse(courseID)
}

func (u *ModuleUsecase) GetByID(id uuid.UUID, userID uuid.UUID, role domain.UserRole) (*domain.Module, error) {
	module, err := u.moduleRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Check permissions
	if role == domain.RoleStudent {
		enrolled, err := u.courseRepo.IsEnrolled(module.CourseID, userID)
		if err != nil {
			return nil, err
		}
		if !enrolled {
			return nil, domain.ErrForbidden
		}
	} else if role == domain.RoleTeacher {
		if module.Course.TeacherID != userID {
			return nil, domain.ErrForbidden
		}
	}

	return module, nil
}
