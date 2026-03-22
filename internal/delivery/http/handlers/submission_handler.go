package handlers

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"code-learning-platform/internal/domain"
	"code-learning-platform/internal/pkg/logger"
)

type SubmissionHandler struct {
	submissionUsecase domain.SubmissionUsecase
	logger            *logger.Logger
	validator         *validator.Validate
}

func NewSubmissionHandler(submissionUsecase domain.SubmissionUsecase, logger *logger.Logger) *SubmissionHandler {
	return &SubmissionHandler{
		submissionUsecase: submissionUsecase,
		logger:            logger,
		validator:         validator.New(),
	}
}

func (h *SubmissionHandler) SubmitAssignment(c echo.Context) error {
	assignmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid assignment id"})
	}

	var req domain.SubmitRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if err := h.validator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	studentID := c.Get("user_id").(uuid.UUID)
	ipAddress := c.RealIP()
	userAgent := c.Request().UserAgent()

	submission, err := h.submissionUsecase.Submit(&req, assignmentID, studentID, ipAddress, userAgent)
	if err != nil {
		switch err {
		case domain.ErrAssignmentNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "assignment not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to submit assignment: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to submit assignment"})
		}
	}

	return c.JSON(http.StatusAccepted, submission)
}

func (h *SubmissionHandler) GetSubmission(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid submission id"})
	}

	userID := c.Get("user_id").(uuid.UUID)
	role := domain.UserRole(c.Get("role").(string))

	submission, err := h.submissionUsecase.GetSubmission(id, userID, role)
	if err != nil {
		switch err {
		case domain.ErrSubmissionNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "submission not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to get submission: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get submission"})
		}
	}

	return c.JSON(http.StatusOK, submission)
}

func (h *SubmissionHandler) GetAssignmentSubmissions(c echo.Context) error {
	assignmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid assignment id"})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	submissions, err := h.submissionUsecase.GetAssignmentSubmissions(assignmentID, teacherID)
	if err != nil {
		switch err {
		case domain.ErrAssignmentNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "assignment not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to get submissions: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get submissions"})
		}
	}

	return c.JSON(http.StatusOK, submissions)
}

func (h *SubmissionHandler) GetMySubmissions(c echo.Context) error {
	studentID := c.Get("user_id").(uuid.UUID)

	submissions, err := h.submissionUsecase.GetStudentSubmissions(studentID)
	if err != nil {
		h.logger.Errorf("Failed to get my submissions: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get submissions"})
	}

	return c.JSON(http.StatusOK, submissions)
}

func (h *SubmissionHandler) GradeSubmission(c echo.Context) error {
	submissionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid submission id"})
	}

	var req struct {
		Grade   int    `json:"grade" validate:"min=0,max=100"`
		Comment string `json:"comment"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if err := h.validator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	teacherID := c.Get("user_id").(uuid.UUID)

	grade, err := h.submissionUsecase.GradeSubmission(submissionID, teacherID, req.Grade, req.Comment)
	if err != nil {
		switch err {
		case domain.ErrSubmissionNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "submission not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		case domain.ErrAlreadyGraded:
			return c.JSON(http.StatusConflict, map[string]string{"error": "submission already graded"})
		default:
			h.logger.Errorf("Failed to grade submission: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to grade submission"})
		}
	}

	return c.JSON(http.StatusOK, grade)
}

func (h *SubmissionHandler) RunTests(c echo.Context) error {
	assignmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid assignment id"})
	}

	var req struct {
		Code string `json:"code" validate:"required"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if err := h.validator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	userID := c.Get("user_id").(uuid.UUID)
	role := domain.UserRole(c.Get("role").(string))

	result, err := h.submissionUsecase.RunTests(assignmentID, req.Code, userID, role)
	if err != nil {
		switch err {
		case domain.ErrAssignmentNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{"error": "assignment not found"})
		case domain.ErrForbidden:
			return c.JSON(http.StatusForbidden, map[string]string{"error": "access denied"})
		default:
			h.logger.Errorf("Failed to run tests: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to run tests"})
		}
	}

	return c.JSON(http.StatusOK, result)
}

func (h *SubmissionHandler) GetMySubmissionsForAssignment(c echo.Context) error {
	assignmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid assignment id"})
	}

	studentID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	role := domain.UserRole(c.Get("role").(string))

	if role != domain.RoleStudent {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "student access required"})
	}

	submissions, err := h.submissionUsecase.GetStudentSubmissionsForAssignment(assignmentID, studentID)
	if err != nil {
		h.logger.Errorf("Failed to get submissions: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get submissions"})
	}

	return c.JSON(http.StatusOK, submissions)
}
