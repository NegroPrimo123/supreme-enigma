package handlers

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"code-learning-platform/internal/domain"
	"code-learning-platform/internal/pkg/logger"
)

type CourseHandler struct {
	courseUsecase domain.CourseUsecase
	logger        *logger.Logger
	validator     *validator.Validate
}

func NewCourseHandler(courseUsecase domain.CourseUsecase, logger *logger.Logger) *CourseHandler {
	return &CourseHandler{
		courseUsecase: courseUsecase,
		logger:        logger,
		validator:     validator.New(),
	}
}

func (h *CourseHandler) CreateCourse(c echo.Context) error {
	var req domain.CreateCourseRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if err := h.validator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	course, err := h.courseUsecase.Create(&req, teacherID)
	if err != nil {
		h.logger.Errorf("Failed to create course: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create course"})
	}

	return c.JSON(http.StatusCreated, course)
}

func (h *CourseHandler) GetCourse(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid course id"})
	}

	userID := c.Get("user_id").(uuid.UUID)
	role := domain.UserRole(c.Get("role").(string))

	course, err := h.courseUsecase.GetByID(id, userID, role)
	if err != nil {
		switch err {
		case domain.ErrCourseNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "course not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to get course: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get course"})
		}
	}

	return c.JSON(http.StatusOK, course)
}

func (h *CourseHandler) UpdateCourse(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid course id"})
	}

	var req domain.UpdateCourseRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	course, err := h.courseUsecase.Update(id, &req, teacherID)
	if err != nil {
		switch err {
		case domain.ErrCourseNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "course not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to update course: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to update course"})
		}
	}

	return c.JSON(http.StatusOK, course)
}

func (h *CourseHandler) DeleteCourse(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid course id"})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	if err := h.courseUsecase.Delete(id, teacherID); err != nil {
		switch err {
		case domain.ErrCourseNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "course not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to delete course: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to delete course"})
		}
	}

	return c.JSON(http.StatusNoContent, nil)
}

func (h *CourseHandler) JoinCourse(c echo.Context) error {
	code := c.Param("code")
	studentID := c.Get("user_id").(uuid.UUID)

	if err := h.courseUsecase.JoinCourse(code, studentID); err != nil {
		switch err {
		case domain.ErrInvalidCourseCode:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "invalid course code"})
		case domain.ErrAlreadyEnrolled:
			return c.JSON(http.StatusConflict, map[string]string{"error": "already enrolled"})
		default:
			h.logger.Errorf("Failed to join course: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to join course"})
		}
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "successfully joined course"})
}

func (h *CourseHandler) GetMyCourses(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)
	role := domain.UserRole(c.Get("role").(string))

	var courses []*domain.Course
	var err error

	if role == domain.RoleTeacher {
		courses, err = h.courseUsecase.GetTeacherCourses(userID)
	} else {
		courses, err = h.courseUsecase.GetStudentCourses(userID)
	}

	if err != nil {
		h.logger.Errorf("Failed to get courses: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get courses"})
	}

	return c.JSON(http.StatusOK, courses)
}

func (h *CourseHandler) GetEnrolledStudents(c echo.Context) error {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid course id"})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	students, err := h.courseUsecase.GetEnrolledStudents(courseID, teacherID)
	if err != nil {
		switch err {
		case domain.ErrCourseNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "course not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to get enrolled students: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get students"})
		}
	}

	return c.JSON(http.StatusOK, students)
}
