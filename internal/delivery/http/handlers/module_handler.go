package handlers

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"code-learning-platform/internal/domain"
	"code-learning-platform/internal/pkg/logger"
)

type ModuleHandler struct {
	moduleUsecase domain.ModuleUsecase
	logger        *logger.Logger
	validator     *validator.Validate
}

func NewModuleHandler(moduleUsecase domain.ModuleUsecase, logger *logger.Logger) *ModuleHandler {
	return &ModuleHandler{
		moduleUsecase: moduleUsecase,
		logger:        logger,
		validator:     validator.New(),
	}
}

func (h *ModuleHandler) CreateModule(c echo.Context) error {
	var req struct {
		domain.CreateModuleRequest
		CourseID string `json:"course_id" validate:"required"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	courseID, err := uuid.Parse(req.CourseID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid course_id"})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	module, err := h.moduleUsecase.Create(&req.CreateModuleRequest, courseID, teacherID)
	if err != nil {
		switch err {
		case domain.ErrCourseNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "course not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to create module: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create module"})
		}
	}

	return c.JSON(http.StatusCreated, module)
}

func (h *ModuleHandler) UpdateModule(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid module id"})
	}

	var req domain.UpdateModuleRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	module, err := h.moduleUsecase.Update(id, &req, teacherID)
	if err != nil {
		switch err {
		case domain.ErrModuleNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "module not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to update module: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to update module"})
		}
	}

	return c.JSON(http.StatusOK, module)
}

func (h *ModuleHandler) DeleteModule(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid module id"})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	if err := h.moduleUsecase.Delete(id, teacherID); err != nil {
		switch err {
		case domain.ErrModuleNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "module not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to delete module: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to delete module"})
		}
	}

	return c.JSON(http.StatusNoContent, nil)
}

func (h *ModuleHandler) GetModules(c echo.Context) error {
	courseID, err := uuid.Parse(c.Param("course_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid course id"})
	}

	userID := c.Get("user_id").(uuid.UUID)
	role := domain.UserRole(c.Get("role").(string))

	modules, err := h.moduleUsecase.GetByCourse(courseID, userID, role)
	if err != nil {
		switch err {
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to get modules: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get modules"})
		}
	}

	return c.JSON(http.StatusOK, modules)
}

func (h *ModuleHandler) GetModule(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid module id"})
	}

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	role := domain.UserRole(c.Get("role").(string))

	module, err := h.moduleUsecase.GetByID(id, userID, role)
	if err != nil {
		switch err {
		case domain.ErrModuleNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "module not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to get module: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get module"})
		}
	}

	return c.JSON(http.StatusOK, module)
}
