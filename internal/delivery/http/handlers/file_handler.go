package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"code-learning-platform/internal/pkg/logger"
	"code-learning-platform/internal/pkg/storage"
)

type FileHandler struct {
	fileStorage *storage.FileStorage
	logger      *logger.Logger
}

func NewFileHandler(fileStorage *storage.FileStorage, logger *logger.Logger) *FileHandler {
	return &FileHandler{
		fileStorage: fileStorage,
		logger:      logger,
	}
}

func (h *FileHandler) UploadFile(c echo.Context) error {
	// Get file from request
	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "file is required"})
	}

	// Open file
	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to open file"})
	}
	defer src.Close()

	// Save file
	fileInfo, err := h.fileStorage.SaveFile(src, file)
	if err != nil {
		h.logger.Errorf("Failed to save file: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to save file"})
	}

	return c.JSON(http.StatusOK, fileInfo)
}

func (h *FileHandler) DeleteFile(c echo.Context) error {
	var req struct {
		FileURL string `json:"file_url" validate:"required"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if err := h.fileStorage.DeleteFile(req.FileURL); err != nil {
		h.logger.Errorf("Failed to delete file: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to delete file"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "file deleted successfully"})
}
