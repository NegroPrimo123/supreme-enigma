package assignment

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"code-learning-platform/internal/domain"
	"code-learning-platform/internal/pkg/logger"
)

type AssignmentUsecase struct {
	assignmentRepo domain.AssignmentRepository
	lessonRepo     domain.LessonRepository
	courseRepo     domain.CourseRepository
	logger         *logger.Logger
}

func NewAssignmentUsecase(
	assignmentRepo domain.AssignmentRepository,
	lessonRepo domain.LessonRepository,
	courseRepo domain.CourseRepository,
	logger *logger.Logger,
) domain.AssignmentUsecase {
	return &AssignmentUsecase{
		assignmentRepo: assignmentRepo,
		lessonRepo:     lessonRepo,
		courseRepo:     courseRepo,
		logger:         logger,
	}
}

func (u *AssignmentUsecase) Create(req *domain.CreateAssignmentRequest, lessonID uuid.UUID, teacherID uuid.UUID) (*domain.Assignment, error) {
	// Get lesson and check permissions
	lesson, err := u.lessonRepo.GetByID(lessonID)
	if err != nil {
		return nil, err
	}

	if lesson.Module.Course.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}

	// Validate tests JSON
	var tests []domain.TestCase
	if err := json.Unmarshal(req.TestsJSON, &tests); err != nil {
		return nil, fmt.Errorf("invalid tests format: %w", err)
	}

	if len(tests) == 0 {
		return nil, fmt.Errorf("at least one test is required")
	}

	assignment := &domain.Assignment{
		ID:          uuid.New(),
		LessonID:    lessonID,
		Title:       req.Title,
		Description: req.Description,
		Language:    domain.Language(req.Language),
		TestsJSON:   req.TestsJSON,
		MaxScore:    req.MaxScore,
		TimeLimit:   req.TimeLimit,
		MemoryLimit: req.MemoryLimit,
	}

	if assignment.MaxScore == 0 {
		assignment.MaxScore = 100
	}
	if assignment.TimeLimit == 0 {
		assignment.TimeLimit = 5
	}
	if assignment.MemoryLimit == 0 {
		assignment.MemoryLimit = 256
	}

	if err := u.assignmentRepo.Create(assignment); err != nil {
		u.logger.Errorf("Failed to create assignment: %v", err)
		return nil, fmt.Errorf("failed to create assignment")
	}

	return assignment, nil
}

func (u *AssignmentUsecase) Update(id uuid.UUID, req *domain.UpdateAssignmentRequest, teacherID uuid.UUID) (*domain.Assignment, error) {
	assignment, err := u.assignmentRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if assignment.Lesson.Module.Course.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}

	if req.Title != "" {
		assignment.Title = req.Title
	}
	if req.Description != "" {
		assignment.Description = req.Description
	}
	if req.Language != "" {
		assignment.Language = domain.Language(req.Language)
	}
	if req.TestsJSON != nil {
		// Validate new tests
		var tests []domain.TestCase
		if err := json.Unmarshal(req.TestsJSON, &tests); err != nil {
			return nil, fmt.Errorf("invalid tests format: %w", err)
		}
		if len(tests) == 0 {
			return nil, fmt.Errorf("at least one test is required")
		}
		assignment.TestsJSON = req.TestsJSON
	}
	if req.MaxScore > 0 {
		assignment.MaxScore = req.MaxScore
	}
	if req.TimeLimit > 0 {
		assignment.TimeLimit = req.TimeLimit
	}
	if req.MemoryLimit > 0 {
		assignment.MemoryLimit = req.MemoryLimit
	}

	if err := u.assignmentRepo.Update(assignment); err != nil {
		u.logger.Errorf("Failed to update assignment: %v", err)
		return nil, fmt.Errorf("failed to update assignment")
	}

	return assignment, nil
}

func (u *AssignmentUsecase) Delete(id uuid.UUID, teacherID uuid.UUID) error {
	assignment, err := u.assignmentRepo.GetByID(id)
	if err != nil {
		return err
	}

	if assignment.Lesson.Module.Course.TeacherID != teacherID {
		return domain.ErrForbidden
	}

	return u.assignmentRepo.Delete(id)
}

func (u *AssignmentUsecase) GetByID(id uuid.UUID, userID uuid.UUID, role domain.UserRole) (*domain.Assignment, error) {
	assignment, err := u.assignmentRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Check permissions
	if role == domain.RoleStudent {
		enrolled, err := u.courseRepo.IsEnrolled(assignment.Lesson.Module.CourseID, userID)
		if err != nil {
			return nil, err
		}
		if !enrolled {
			return nil, domain.ErrForbidden
		}
	}

	return assignment, nil
}

func (u *AssignmentUsecase) GetByLesson(lessonID uuid.UUID, userID uuid.UUID, role domain.UserRole) ([]*domain.Assignment, error) {
	// Get lesson to check permissions
	lesson, err := u.lessonRepo.GetByID(lessonID)
	if err != nil {
		return nil, err
	}

	if role == domain.RoleStudent {
		enrolled, err := u.courseRepo.IsEnrolled(lesson.Module.CourseID, userID)
		if err != nil {
			return nil, err
		}
		if !enrolled {
			return nil, domain.ErrForbidden
		}
	}

	return u.assignmentRepo.GetByLesson(lessonID)
}

func (u *AssignmentUsecase) AddFile(assignmentID uuid.UUID, req *domain.AddFileRequest, teacherID uuid.UUID) (*domain.AssignmentFile, error) {
	assignment, err := u.assignmentRepo.GetByID(assignmentID)
	if err != nil {
		return nil, err
	}

	if assignment.Lesson.Module.Course.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}

	file := &domain.AssignmentFile{
		ID:           uuid.New(),
		AssignmentID: assignmentID,
		FileName:     req.FileName,
		FileURL:      req.FileURL,
		FileType:     req.FileType,
	}

	if err := u.assignmentRepo.AddFile(file); err != nil {
		u.logger.Errorf("Failed to add file: %v", err)
		return nil, fmt.Errorf("failed to add file")
	}

	return file, nil
}
