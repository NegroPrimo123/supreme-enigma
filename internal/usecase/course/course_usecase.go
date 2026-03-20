package course

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"

	"code-learning-platform/internal/domain"
	"code-learning-platform/internal/pkg/logger"
)

type CourseUsecase struct {
	courseRepo domain.CourseRepository
	userRepo   domain.UserRepository
	logger     *logger.Logger
}

func NewCourseUsecase(courseRepo domain.CourseRepository, userRepo domain.UserRepository, logger *logger.Logger) domain.CourseUsecase {
	return &CourseUsecase{
		courseRepo: courseRepo,
		userRepo:   userRepo,
		logger:     logger,
	}
}

func (u *CourseUsecase) Create(req *domain.CreateCourseRequest, teacherID uuid.UUID) (*domain.Course, error) {
	// Verify teacher exists
	teacher, err := u.userRepo.GetByID(teacherID)
	if err != nil {
		return nil, fmt.Errorf("teacher not found")
	}

	if teacher.Role != domain.RoleTeacher {
		return nil, domain.ErrForbidden
	}

	// Generate unique course code
	code := generateCourseCode()

	course := &domain.Course{
		ID:          uuid.New(),
		Title:       req.Title,
		Description: req.Description,
		TeacherID:   teacherID,
		Code:        code,
	}

	if err := u.courseRepo.Create(course); err != nil {
		u.logger.Errorf("Failed to create course: %v", err)
		return nil, fmt.Errorf("failed to create course")
	}

	return course, nil
}

func (u *CourseUsecase) GetByID(id uuid.UUID, userID uuid.UUID, role domain.UserRole) (*domain.Course, error) {
	course, err := u.courseRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Check permissions
	if role == domain.RoleStudent {
		enrolled, err := u.courseRepo.IsEnrolled(id, userID)
		if err != nil {
			return nil, err
		}
		if !enrolled {
			return nil, domain.ErrForbidden
		}
	}

	return course, nil
}

func (u *CourseUsecase) Update(id uuid.UUID, req *domain.UpdateCourseRequest, teacherID uuid.UUID) (*domain.Course, error) {
	course, err := u.courseRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Check if user is the teacher
	if course.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}

	if req.Title != "" {
		course.Title = req.Title
	}
	if req.Description != "" {
		course.Description = req.Description
	}

	if err := u.courseRepo.Update(course); err != nil {
		return nil, fmt.Errorf("failed to update course")
	}

	return course, nil
}

func (u *CourseUsecase) Delete(id uuid.UUID, teacherID uuid.UUID) error {
	course, err := u.courseRepo.GetByID(id)
	if err != nil {
		return err
	}

	if course.TeacherID != teacherID {
		return domain.ErrForbidden
	}

	return u.courseRepo.Delete(id)
}

func (u *CourseUsecase) JoinCourse(code string, studentID uuid.UUID) error {
	course, err := u.courseRepo.GetByCode(code)
	if err != nil {
		return domain.ErrInvalidCourseCode
	}

	// Check if already enrolled
	enrolled, err := u.courseRepo.IsEnrolled(course.ID, studentID)
	if err != nil {
		return err
	}

	if enrolled {
		return domain.ErrAlreadyEnrolled
	}

	return u.courseRepo.EnrollStudent(course.ID, studentID)
}

func (u *CourseUsecase) GetTeacherCourses(teacherID uuid.UUID) ([]*domain.Course, error) {
	return u.courseRepo.GetTeacherCourses(teacherID)
}

func (u *CourseUsecase) GetStudentCourses(studentID uuid.UUID) ([]*domain.Course, error) {
	return u.courseRepo.GetStudentCourses(studentID)
}

func (u *CourseUsecase) GetEnrolledStudents(courseID uuid.UUID, teacherID uuid.UUID) ([]*domain.User, error) {
	course, err := u.courseRepo.GetByID(courseID)
	if err != nil {
		return nil, err
	}

	if course.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}

	return u.courseRepo.GetEnrolledStudents(courseID)
}

func generateCourseCode() string {
	bytes := make([]byte, 4)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
