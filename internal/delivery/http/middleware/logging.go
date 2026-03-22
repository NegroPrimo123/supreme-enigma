package middleware

import (
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"code-learning-platform/internal/pkg/logger"
)

func LoggingMiddleware(log *logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			// Generate request ID if not present
			requestID := c.Request().Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = uuid.New().String()
				c.Request().Header.Set("X-Request-ID", requestID)
			}
			c.Set("request_id", requestID)

			// Log request
			log.Infof("Started %s %s (request_id: %s)",
				c.Request().Method,
				c.Request().URL.Path,
				requestID,
			)

			// Process request
			err := next(c)

			// Log response
			log.Infof("Completed %s %s with status %d in %v (request_id: %s)",
				c.Request().Method,
				c.Request().URL.Path,
				c.Response().Status,
				time.Since(start),
				requestID,
			)

			return err
		}
	}
}

func RecoveryMiddleware(log *logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			defer func() {
				if r := recover(); r != nil {
					log.Errorf("Panic recovered: %v", r)
					c.JSON(500, map[string]string{"error": "internal server error"})
				}
			}()
			return next(c)
		}
	}
}
