package domain

import (
	"time"

	"github.com/google/uuid"
)

type Lesson struct {
	ID          uuid.UUID    `json:"id" gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	ModuleID    uuid.UUID    `json:"module_id" gorm:"type:uuid;column:module_id;not null"`
	Module      *Module      `json:"module,omitempty" gorm:"foreignKey:ModuleID"`
	Title       string       `json:"title" gorm:"not null"`
	ContentText string       `json:"content_text" gorm:"column:content_text"`
	ContentType string       `json:"content_type" gorm:"column:content_type;default:'text'"`
	OrderIndex  int          `json:"order_index" gorm:"column:order_index;not null"`
	CreatedAt   time.Time    `json:"created_at" gorm:"column:created_at"`
	UpdatedAt   time.Time    `json:"updated_at" gorm:"column:updated_at"`
	Assignments []Assignment `json:"assignments,omitempty" gorm:"foreignKey:LessonID"`
}

type LessonRepository interface {
	Create(lesson *Lesson) error
	GetByID(id uuid.UUID) (*Lesson, error)
	GetByModule(moduleID uuid.UUID) ([]*Lesson, error)
	Update(lesson *Lesson) error
	Delete(id uuid.UUID) error
	UpdateOrder(lessonID uuid.UUID, newOrder int) error
}

type LessonUsecase interface {
	Create(req *CreateLessonRequest, moduleID uuid.UUID, teacherID uuid.UUID) (*Lesson, error)
	Update(id uuid.UUID, req *UpdateLessonRequest, teacherID uuid.UUID) (*Lesson, error)
	Delete(id uuid.UUID, teacherID uuid.UUID) error
	GetByModule(moduleID uuid.UUID, userID uuid.UUID, role UserRole) ([]*Lesson, error)
	GetByID(id uuid.UUID, userID uuid.UUID, role UserRole) (*Lesson, error)
}

type CreateLessonRequest struct {
	Title       string `json:"title" validate:"required,min=3,max=255"`
	ContentText string `json:"content_text"`
	ContentType string `json:"content_type" validate:"omitempty,oneof=text video pdf"`
	OrderIndex  int    `json:"order_index" validate:"min=0"`
}

type UpdateLessonRequest struct {
	Title       string `json:"title" validate:"omitempty,min=3,max=255"`
	ContentText string `json:"content_text"`
	ContentType string `json:"content_type" validate:"omitempty,oneof=text video pdf"`
	OrderIndex  *int   `json:"order_index" validate:"omitempty,min=0"`
}
