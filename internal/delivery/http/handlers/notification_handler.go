package handlers

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"code-learning-platform/internal/pkg/logger"
	"code-learning-platform/internal/pkg/notification"
)

type NotificationHandler struct {
	notificationService *notification.NotificationService
	logger              *logger.Logger
}

func NewNotificationHandler(notificationService *notification.NotificationService, logger *logger.Logger) *NotificationHandler {
	return &NotificationHandler{
		notificationService: notificationService,
		logger:              logger,
	}
}

func (h *NotificationHandler) GetNotifications(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)

	limit := 50
	if limitParam := c.QueryParam("limit"); limitParam != "" {
		if l, err := strconv.Atoi(limitParam); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	notifications, err := h.notificationService.GetUserNotifications(userID, limit)
	if err != nil {
		h.logger.Errorf("Failed to get notifications: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get notifications"})
	}

	return c.JSON(http.StatusOK, notifications)
}

func (h *NotificationHandler) MarkAsRead(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)

	notificationID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid notification id"})
	}

	if err := h.notificationService.MarkAsRead(userID, notificationID); err != nil {
		h.logger.Errorf("Failed to mark notification as read: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to update notification"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "notification marked as read"})
}
