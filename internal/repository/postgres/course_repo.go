package postgres

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"code-learning-platform/internal/domain"
)

type CourseRepository struct {
	db *gorm.DB
}

func NewCourseRepository(db *gorm.DB) domain.CourseRepository {
	return &CourseRepository{db: db}
}

func (r *CourseRepository) Create(course *domain.Course) error {
	result := r.db.Create(course)
	if result.Error != nil {
		return fmt.Errorf("failed to create course: %w", result.Error)
	}
	return nil
}

func (r *CourseRepository) GetByID(id uuid.UUID) (*domain.Course, error) {
	var course domain.Course
	result := r.db.Preload("Teacher").First(&course, "id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, domain.ErrCourseNotFound
		}
		return nil, fmt.Errorf("failed to get course: %w", result.Error)
	}
	return &course, nil
}

func (r *CourseRepository) GetByCode(code string) (*domain.Course, error) {
	var course domain.Course
	result := r.db.Preload("Teacher").Where("code = ?", code).First(&course)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, domain.ErrCourseNotFound
		}
		return nil, fmt.Errorf("failed to get course: %w", result.Error)
	}
	return &course, nil
}

func (r *CourseRepository) GetTeacherCourses(teacherID uuid.UUID) ([]*domain.Course, error) {
	var courses []*domain.Course
	result := r.db.Where("teacher_id = ?", teacherID).Order("created_at DESC").Find(&courses)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to get teacher courses: %w", result.Error)
	}
	return courses, nil
}

func (r *CourseRepository) GetStudentCourses(studentID uuid.UUID) ([]*domain.Course, error) {
	var courses []*domain.Course
	result := r.db.Joins("JOIN course_enrollments ON course_enrollments.course_id = courses.id").
		Where("course_enrollments.student_id = ?", studentID).
		Order("courses.created_at DESC").
		Find(&courses)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to get student courses: %w", result.Error)
	}
	return courses, nil
}

func (r *CourseRepository) Update(course *domain.Course) error {
	result := r.db.Save(course)
	if result.Error != nil {
		return fmt.Errorf("failed to update course: %w", result.Error)
	}
	return nil
}

func (r *CourseRepository) Delete(id uuid.UUID) error {
	result := r.db.Delete(&domain.Course{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete course: %w", result.Error)
	}
	return nil
}

func (r *CourseRepository) EnrollStudent(courseID, studentID uuid.UUID) error {
	enrollment := &domain.CourseEnrollment{
		CourseID:  courseID,
		StudentID: studentID,
	}

	result := r.db.Create(enrollment)
	if result.Error != nil {
		return fmt.Errorf("failed to enroll student: %w", result.Error)
	}
	return nil
}

func (r *CourseRepository) GetEnrolledStudents(courseID uuid.UUID) ([]*domain.User, error) {
	var students []*domain.User
	result := r.db.Joins("JOIN course_enrollments ON course_enrollments.student_id = users.id").
		Where("course_enrollments.course_id = ?", courseID).
		Find(&students)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to get enrolled students: %w", result.Error)
	}
	return students, nil
}

func (r *CourseRepository) IsEnrolled(courseID, studentID uuid.UUID) (bool, error) {
	var count int64
	result := r.db.Model(&domain.CourseEnrollment{}).
		Where("course_id = ? AND student_id = ?", courseID, studentID).
		Count(&count)

	if result.Error != nil {
		return false, fmt.Errorf("failed to check enrollment: %w", result.Error)
	}
	return count > 0, nil
}
