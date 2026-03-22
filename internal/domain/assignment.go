package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Language string

const (
	Python     Language = "python"
	Java       Language = "java"
	JavaScript Language = "javascript"
	Go         Language = "go"
)

type TestCase struct {
	Input    string `json:"input"`
	Expected string `json:"expected"`
	Weight   int    `json:"weight,omitempty"`
	Timeout  int    `json:"timeout,omitempty"`
}

type Assignment struct {
	ID          uuid.UUID        `json:"id" gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	LessonID    uuid.UUID        `json:"lesson_id" gorm:"type:uuid;column:lesson_id;not null"`
	Lesson      *Lesson          `json:"lesson,omitempty" gorm:"foreignKey:LessonID"`
	Title       string           `json:"title" gorm:"not null"`
	Description string           `json:"description" gorm:"not null"`
	Language    Language         `json:"language" gorm:"not null"`
	TestsJSON   json.RawMessage  `json:"tests_json" gorm:"column:tests_json;type:jsonb;not null"`
	MaxScore    int              `json:"max_score" gorm:"column:max_score;default:100"`
	TimeLimit   int              `json:"time_limit" gorm:"column:time_limit;default:5"`
	MemoryLimit int              `json:"memory_limit" gorm:"column:memory_limit;default:256"`
	CreatedAt   time.Time        `json:"created_at" gorm:"column:created_at"`
	UpdatedAt   time.Time        `json:"updated_at" gorm:"column:updated_at"`
	Files       []AssignmentFile `json:"files,omitempty" gorm:"foreignKey:AssignmentID"`
}

type AssignmentFile struct {
	ID           uuid.UUID   `json:"id" gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	AssignmentID uuid.UUID   `json:"assignment_id" gorm:"type:uuid;column:assignment_id;not null"`
	Assignment   *Assignment `json:"assignment,omitempty" gorm:"foreignKey:AssignmentID"`
	FileName     string      `json:"file_name" gorm:"column:file_name;not null"`
	FileURL      string      `json:"file_url" gorm:"column:file_url;not null"`
	FileType     string      `json:"file_type" gorm:"column:file_type"`
	CreatedAt    time.Time   `json:"created_at" gorm:"column:created_at"`
}

type AssignmentRepository interface {
	Create(assignment *Assignment) error
	GetByID(id uuid.UUID) (*Assignment, error)
	GetByLesson(lessonID uuid.UUID) ([]*Assignment, error)
	Update(assignment *Assignment) error
	Delete(id uuid.UUID) error
	AddFile(file *AssignmentFile) error
	GetFiles(assignmentID uuid.UUID) ([]*AssignmentFile, error)
}

type AssignmentUsecase interface {
	Create(req *CreateAssignmentRequest, lessonID uuid.UUID, teacherID uuid.UUID) (*Assignment, error)
	Update(id uuid.UUID, req *UpdateAssignmentRequest, teacherID uuid.UUID) (*Assignment, error)
	Delete(id uuid.UUID, teacherID uuid.UUID) error
	GetByID(id uuid.UUID, userID uuid.UUID, role UserRole) (*Assignment, error)
	GetByLesson(lessonID uuid.UUID, userID uuid.UUID, role UserRole) ([]*Assignment, error)
	AddFile(assignmentID uuid.UUID, req *AddFileRequest, teacherID uuid.UUID) (*AssignmentFile, error)
}

type CreateAssignmentRequest struct {
	Title       string          `json:"title" validate:"required,min=3,max=255"`
	Description string          `json:"description" validate:"required"`
	Language    string          `json:"language" validate:"required,oneof=python java javascript go"`
	TestsJSON   json.RawMessage `json:"tests_json" validate:"required"`
	MaxScore    int             `json:"max_score" validate:"min=1,max=1000"`
	TimeLimit   int             `json:"time_limit" validate:"min=1,max=60"`
	MemoryLimit int             `json:"memory_limit" validate:"min=64,max=1024"`
}

type UpdateAssignmentRequest struct {
	Title       string          `json:"title" validate:"omitempty,min=3,max=255"`
	Description string          `json:"description"`
	Language    string          `json:"language" validate:"omitempty,oneof=python java javascript go"`
	TestsJSON   json.RawMessage `json:"tests_json"`
	MaxScore    int             `json:"max_score" validate:"omitempty,min=1,max=1000"`
	TimeLimit   int             `json:"time_limit" validate:"omitempty,min=1,max=60"`
	MemoryLimit int             `json:"memory_limit" validate:"omitempty,min=64,max=1024"`
}

type AddFileRequest struct {
	FileName string `json:"file_name" validate:"required"`
	FileURL  string `json:"file_url" validate:"required,url"`
	FileType string `json:"file_type"`
}
