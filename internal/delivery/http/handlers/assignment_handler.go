package handlers

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"code-learning-platform/internal/domain"
	"code-learning-platform/internal/pkg/logger"
)

type AssignmentHandler struct {
	assignmentUsecase domain.AssignmentUsecase
	logger            *logger.Logger
	validator         *validator.Validate
}

func NewAssignmentHandler(assignmentUsecase domain.AssignmentUsecase, logger *logger.Logger) *AssignmentHandler {
	return &AssignmentHandler{
		assignmentUsecase: assignmentUsecase,
		logger:            logger,
		validator:         validator.New(),
	}
}

func (h *AssignmentHandler) CreateAssignment(c echo.Context) error {
	var req struct {
		domain.CreateAssignmentRequest
		LessonID string `json:"lesson_id" validate:"required"`
	}

	if err := c.Bind(&req); err != nil {
		h.logger.Errorf("Failed to bind request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	// Валидация
	if err := h.validator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	lessonID, err := uuid.Parse(req.LessonID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid lesson_id"})
	}

	teacherID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	// Создаем DTO для usecase
	createReq := &domain.CreateAssignmentRequest{
		Title:       req.Title,
		Description: req.Description,
		Language:    req.Language,
		TestsJSON:   req.TestsJSON,
		MaxScore:    req.MaxScore,
		TimeLimit:   req.TimeLimit,
		MemoryLimit: req.MemoryLimit,
	}

	assignment, err := h.assignmentUsecase.Create(createReq, lessonID, teacherID)
	if err != nil {
		switch err {
		case domain.ErrLessonNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "lesson not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to create assignment: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create assignment"})
		}
	}

	return c.JSON(http.StatusCreated, assignment)
}

func (h *AssignmentHandler) GetAssignment(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid assignment id"})
	}

	userID := c.Get("user_id").(uuid.UUID)
	role := domain.UserRole(c.Get("role").(string))

	assignment, err := h.assignmentUsecase.GetByID(id, userID, role)
	if err != nil {
		switch err {
		case domain.ErrAssignmentNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "assignment not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to get assignment: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get assignment"})
		}
	}

	return c.JSON(http.StatusOK, assignment)
}

func (h *AssignmentHandler) UpdateAssignment(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid assignment id"})
	}

	var req domain.UpdateAssignmentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	assignment, err := h.assignmentUsecase.Update(id, &req, teacherID)
	if err != nil {
		switch err {
		case domain.ErrAssignmentNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "assignment not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to update assignment: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to update assignment"})
		}
	}

	return c.JSON(http.StatusOK, assignment)
}

func (h *AssignmentHandler) DeleteAssignment(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid assignment id"})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	if err := h.assignmentUsecase.Delete(id, teacherID); err != nil {
		switch err {
		case domain.ErrAssignmentNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "assignment not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to delete assignment: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to delete assignment"})
		}
	}

	return c.JSON(http.StatusNoContent, nil)
}

func (h *AssignmentHandler) AddFile(c echo.Context) error {
	assignmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid assignment id"})
	}

	var req domain.AddFileRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if err := h.validator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	file, err := h.assignmentUsecase.AddFile(assignmentID, &req, teacherID)
	if err != nil {
		switch err {
		case domain.ErrAssignmentNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "assignment not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to add file: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to add file"})
		}
	}

	return c.JSON(http.StatusCreated, file)
}

func (h *AssignmentHandler) GetAssignmentsByLesson(c echo.Context) error {
	lessonID, err := uuid.Parse(c.Param("lesson_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid lesson id"})
	}

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	role := domain.UserRole(c.Get("role").(string))

	assignments, err := h.assignmentUsecase.GetByLesson(lessonID, userID, role)
	if err != nil {
		switch err {
		case domain.ErrLessonNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "lesson not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to get assignments: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get assignments"})
		}
	}

	return c.JSON(http.StatusOK, assignments)
}
