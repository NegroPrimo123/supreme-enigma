package handlers

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"code-learning-platform/internal/domain"
	"code-learning-platform/internal/pkg/logger"
)

type LessonHandler struct {
	lessonUsecase domain.LessonUsecase
	logger        *logger.Logger
	validator     *validator.Validate
}

func NewLessonHandler(lessonUsecase domain.LessonUsecase, logger *logger.Logger) *LessonHandler {
	return &LessonHandler{
		lessonUsecase: lessonUsecase,
		logger:        logger,
		validator:     validator.New(),
	}
}

func (h *LessonHandler) CreateLesson(c echo.Context) error {
	var req struct {
		domain.CreateLessonRequest
		ModuleID string `json:"module_id" validate:"required"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	moduleID, err := uuid.Parse(req.ModuleID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid module_id"})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	lesson, err := h.lessonUsecase.Create(&req.CreateLessonRequest, moduleID, teacherID)
	if err != nil {
		switch err {
		case domain.ErrModuleNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "module not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to create lesson: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create lesson"})
		}
	}

	return c.JSON(http.StatusCreated, lesson)
}

func (h *LessonHandler) UpdateLesson(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid lesson id"})
	}

	var req domain.UpdateLessonRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	lesson, err := h.lessonUsecase.Update(id, &req, teacherID)
	if err != nil {
		switch err {
		case domain.ErrLessonNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "lesson not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to update lesson: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to update lesson"})
		}
	}

	return c.JSON(http.StatusOK, lesson)
}

func (h *LessonHandler) DeleteLesson(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid lesson id"})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	if err := h.lessonUsecase.Delete(id, teacherID); err != nil {
		switch err {
		case domain.ErrLessonNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "lesson not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to delete lesson: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to delete lesson"})
		}
	}

	return c.JSON(http.StatusNoContent, nil)
}

func (h *LessonHandler) GetLessons(c echo.Context) error {
	moduleID, err := uuid.Parse(c.Param("module_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid module id"})
	}

	userID := c.Get("user_id").(uuid.UUID)
	role := domain.UserRole(c.Get("role").(string))

	lessons, err := h.lessonUsecase.GetByModule(moduleID, userID, role)
	if err != nil {
		switch err {
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to get lessons: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get lessons"})
		}
	}

	return c.JSON(http.StatusOK, lessons)
}

func (h *LessonHandler) GetLesson(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid lesson id"})
	}

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	role := domain.UserRole(c.Get("role").(string))

	lesson, err := h.lessonUsecase.GetByID(id, userID, role)
	if err != nil {
		switch err {
		case domain.ErrLessonNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "lesson not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to get lesson: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get lesson"})
		}
	}

	return c.JSON(http.StatusOK, lesson)
}
