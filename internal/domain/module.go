package domain

import (
	"time"

	"github.com/google/uuid"
)

type Module struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	CourseID    uuid.UUID `json:"course_id" gorm:"type:uuid;column:course_id;not null"`
	Course      *Course   `json:"course,omitempty" gorm:"foreignKey:CourseID"`
	Title       string    `json:"title" gorm:"not null"`
	Description string    `json:"description"`
	OrderIndex  int       `json:"order_index" gorm:"column:order_index;not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"column:updated_at"`
	Lessons     []Lesson  `json:"lessons,omitempty" gorm:"foreignKey:ModuleID"`
}

type ModuleRepository interface {
	Create(module *Module) error
	GetByID(id uuid.UUID) (*Module, error)
	GetByCourse(courseID uuid.UUID) ([]*Module, error)
	Update(module *Module) error
	Delete(id uuid.UUID) error
	UpdateOrder(moduleID uuid.UUID, newOrder int) error
}

type ModuleUsecase interface {
	Create(req *CreateModuleRequest, courseID uuid.UUID, teacherID uuid.UUID) (*Module, error)
	Update(id uuid.UUID, req *UpdateModuleRequest, teacherID uuid.UUID) (*Module, error)
	Delete(id uuid.UUID, teacherID uuid.UUID) error
	GetByCourse(courseID uuid.UUID, userID uuid.UUID, role UserRole) ([]*Module, error)
	GetByID(id uuid.UUID, userID uuid.UUID, role UserRole) (*Module, error)
}

type CreateModuleRequest struct {
	Title       string `json:"title" validate:"required,min=3,max=255"`
	Description string `json:"description" validate:"max=1000"`
	OrderIndex  int    `json:"order_index" validate:"min=0"`
}

type UpdateModuleRequest struct {
	Title       string `json:"title" validate:"omitempty,min=3,max=255"`
	Description string `json:"description" validate:"max=1000"`
	OrderIndex  int    `json:"order_index" validate:"min=0"`
}
