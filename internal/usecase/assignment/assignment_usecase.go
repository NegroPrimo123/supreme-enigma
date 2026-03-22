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
		u.logger.Errorf("Failed to get lesson: %v", err)
		return nil, err
	}

	if lesson.Module.Course.TeacherID != teacherID {
		u.logger.Errorf("Teacher %s does not own course %s", teacherID, lesson.Module.CourseID)
		return nil, domain.ErrForbidden
	}

	// Debug: print raw TestsJSON
	u.logger.Debugf("Raw TestsJSON received: %s", string(req.TestsJSON))

	// Parse tests JSON to validate
	var tests []domain.TestCase
	if err := json.Unmarshal(req.TestsJSON, &tests); err != nil {
		u.logger.Errorf("Failed to parse tests JSON: %v", err)
		u.logger.Errorf("Raw JSON: %s", string(req.TestsJSON))

		// Try to parse as string (if it's double-encoded)
		var testsStr string
		if err2 := json.Unmarshal(req.TestsJSON, &testsStr); err2 == nil {
			u.logger.Infof("TestsJSON is a string, trying to parse inner: %s", testsStr)
			if err3 := json.Unmarshal([]byte(testsStr), &tests); err3 != nil {
				u.logger.Errorf("Failed to parse string as array: %v", err3)
				return nil, fmt.Errorf("invalid tests format: %w", err3)
			}
		} else {
			return nil, fmt.Errorf("invalid tests format: %w", err)
		}
	}

	u.logger.Infof("Successfully validated %d tests", len(tests))
	for i, test := range tests {
		u.logger.Debugf("Test %d: input=%s, expected=%s, weight=%d", i, test.Input, test.Expected, test.Weight)
	}

	if len(tests) == 0 {
		return nil, fmt.Errorf("at least one test is required")
	}

	// Marshal tests back to JSON (ensure it's a proper array)
	testsJSON, err := json.Marshal(tests)
	if err != nil {
		u.logger.Errorf("Failed to marshal tests: %v", err)
		return nil, fmt.Errorf("failed to marshal tests: %w", err)
	}

	u.logger.Debugf("Final TestsJSON to save: %s", string(testsJSON))

	// Create assignment
	assignment := &domain.Assignment{
		ID:          uuid.New(),
		LessonID:    lessonID,
		Title:       req.Title,
		Description: req.Description,
		Language:    domain.Language(req.Language),
		TestsJSON:   testsJSON, // Save as proper JSON array
		MaxScore:    req.MaxScore,
		TimeLimit:   req.TimeLimit,
		MemoryLimit: req.MemoryLimit,
	}

	// Set default values if not provided
	if assignment.MaxScore == 0 {
		assignment.MaxScore = 100
	}
	if assignment.TimeLimit == 0 {
		assignment.TimeLimit = 5
	}
	if assignment.MemoryLimit == 0 {
		assignment.MemoryLimit = 256
	}

	// Save to database
	if err := u.assignmentRepo.Create(assignment); err != nil {
		u.logger.Errorf("Failed to create assignment: %v", err)
		return nil, fmt.Errorf("failed to create assignment")
	}

	u.logger.Infof("Assignment created successfully: %s", assignment.ID)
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

	if role == domain.RoleTeacher {
		if lesson.Module.Course.TeacherID != userID {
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
