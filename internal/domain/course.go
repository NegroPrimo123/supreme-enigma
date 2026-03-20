package domain

import (
	"time"

	"github.com/google/uuid"
)

type Course struct {
	ID          uuid.UUID  `json:"id" gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	Title       string     `json:"title" gorm:"not null"`
	Description string     `json:"description"`
	TeacherID   uuid.UUID  `json:"teacher_id" gorm:"type:uuid;column:teacher_id;not null"`
	Teacher     *User      `json:"teacher,omitempty" gorm:"foreignKey:TeacherID"`
	Code        string     `json:"code" gorm:"uniqueIndex;not null"`
	CreatedAt   time.Time  `json:"created_at" gorm:"column:created_at"`
	UpdatedAt   time.Time  `json:"updated_at" gorm:"column:updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" gorm:"column:deleted_at;index"`
}

type CourseEnrollment struct {
	ID         uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	CourseID   uuid.UUID `json:"course_id" gorm:"type:uuid;column:course_id;not null"`
	Course     *Course   `json:"course,omitempty" gorm:"foreignKey:CourseID"`
	StudentID  uuid.UUID `json:"student_id" gorm:"type:uuid;column:student_id;not null"`
	Student    *User     `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	EnrolledAt time.Time `json:"enrolled_at" gorm:"column:enrolled_at"`
}

type CourseRepository interface {
	Create(course *Course) error
	GetByID(id uuid.UUID) (*Course, error)
	GetByCode(code string) (*Course, error)
	GetTeacherCourses(teacherID uuid.UUID) ([]*Course, error)
	GetStudentCourses(studentID uuid.UUID) ([]*Course, error)
	Update(course *Course) error
	Delete(id uuid.UUID) error
	EnrollStudent(courseID, studentID uuid.UUID) error
	GetEnrolledStudents(courseID uuid.UUID) ([]*User, error)
	IsEnrolled(courseID, studentID uuid.UUID) (bool, error)
}

type CourseUsecase interface {
	Create(req *CreateCourseRequest, teacherID uuid.UUID) (*Course, error)
	GetByID(id uuid.UUID, userID uuid.UUID, role UserRole) (*Course, error)
	Update(id uuid.UUID, req *UpdateCourseRequest, teacherID uuid.UUID) (*Course, error)
	Delete(id uuid.UUID, teacherID uuid.UUID) error
	JoinCourse(code string, studentID uuid.UUID) error
	GetTeacherCourses(teacherID uuid.UUID) ([]*Course, error)
	GetStudentCourses(studentID uuid.UUID) ([]*Course, error)
	GetEnrolledStudents(courseID uuid.UUID, teacherID uuid.UUID) ([]*User, error)
}

type CreateCourseRequest struct {
	Title       string `json:"title" validate:"required,min=3,max=255"`
	Description string `json:"description" validate:"max=1000"`
}

type UpdateCourseRequest struct {
	Title       string `json:"title" validate:"omitempty,min=3,max=255"`
	Description string `json:"description" validate:"max=1000"`
}
