package notification

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type NotificationType string

const (
	NotificationGrade      NotificationType = "grade"
	NotificationSubmission NotificationType = "submission"
	NotificationCourse     NotificationType = "course"
	NotificationAssignment NotificationType = "assignment"
)

type Notification struct {
	ID        uuid.UUID        `json:"id"`
	UserID    uuid.UUID        `json:"user_id"`
	Type      NotificationType `json:"type"`
	Title     string           `json:"title"`
	Message   string           `json:"message"`
	Data      interface{}      `json:"data,omitempty"`
	Read      bool             `json:"read"`
	CreatedAt time.Time        `json:"created_at"`
}

type NotificationService struct {
	redisClient *redis.Client
}

func NewNotificationService(redisClient *redis.Client) *NotificationService {
	return &NotificationService{
		redisClient: redisClient,
	}
}

func (s *NotificationService) Send(userID uuid.UUID, notifType NotificationType, title, message string, data interface{}) error {
	notification := &Notification{
		ID:        uuid.New(),
		UserID:    userID,
		Type:      notifType,
		Title:     title,
		Message:   message,
		Data:      data,
		Read:      false,
		CreatedAt: time.Now(),
	}

	// Store in Redis list for user
	key := fmt.Sprintf("notifications:%s", userID)
	dataJSON, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("failed to marshal notification: %w", err)
	}

	ctx := context.Background()
	if err := s.redisClient.LPush(ctx, key, dataJSON).Err(); err != nil {
		return fmt.Errorf("failed to store notification: %w", err)
	}

	// Trim list to last 100 notifications
	s.redisClient.LTrim(ctx, key, 0, 99)

	// Publish for real-time notifications
	s.redisClient.Publish(ctx, fmt.Sprintf("user:%s", userID), dataJSON)

	return nil
}

func (s *NotificationService) GetUserNotifications(userID uuid.UUID, limit int) ([]*Notification, error) {
	key := fmt.Sprintf("notifications:%s", userID)
	ctx := context.Background()

	results, err := s.redisClient.LRange(ctx, key, 0, int64(limit-1)).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get notifications: %w", err)
	}

	notifications := make([]*Notification, 0, len(results))
	for _, result := range results {
		var notif Notification
		if err := json.Unmarshal([]byte(result), &notif); err != nil {
			continue
		}
		notifications = append(notifications, &notif)
	}

	return notifications, nil
}

func (s *NotificationService) MarkAsRead(userID uuid.UUID, notificationID uuid.UUID) error {
	// This is a simplified version - in production, you'd want to update specific notification
	key := fmt.Sprintf("notifications:%s", userID)
	ctx := context.Background()

	notifications, err := s.GetUserNotifications(userID, 100)
	if err != nil {
		return err
	}

	for i, notif := range notifications {
		if notif.ID == notificationID {
			notif.Read = true
			dataJSON, _ := json.Marshal(notif)
			s.redisClient.LSet(ctx, key, int64(i), dataJSON)
			break
		}
	}

	return nil
}
