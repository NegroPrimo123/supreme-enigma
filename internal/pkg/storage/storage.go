package storage

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

type FileStorage struct {
	uploadPath  string
	maxFileSize int64
}

func NewFileStorage(uploadPath string, maxFileSize int64) *FileStorage {
	// Create upload directory if not exists
	if err := os.MkdirAll(uploadPath, 0755); err != nil {
		panic(fmt.Sprintf("failed to create upload directory: %v", err))
	}

	return &FileStorage{
		uploadPath:  uploadPath,
		maxFileSize: maxFileSize,
	}
}

type FileInfo struct {
	FileName string `json:"file_name"`
	FileURL  string `json:"file_url"`
	FileType string `json:"file_type"`
	FileSize int64  `json:"file_size"`
}

func (s *FileStorage) SaveFile(file multipart.File, header *multipart.FileHeader) (*FileInfo, error) {
	// Check file size
	if header.Size > s.maxFileSize {
		return nil, fmt.Errorf("file size exceeds maximum allowed size of %d bytes", s.maxFileSize)
	}

	// Generate unique filename
	ext := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)

	// Create year/month directory structure
	now := time.Now()
	dirPath := filepath.Join(s.uploadPath, now.Format("2006"), now.Format("01"))
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	// Full file path
	filePath := filepath.Join(dirPath, filename)

	// Save file
	dst, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	// Generate URL
	fileURL := fmt.Sprintf("/uploads/%s/%s/%s", now.Format("2006"), now.Format("01"), filename)

	// Detect file type
	fileType := s.detectFileType(header.Filename)

	return &FileInfo{
		FileName: header.Filename,
		FileURL:  fileURL,
		FileType: fileType,
		FileSize: header.Size,
	}, nil
}

func (s *FileStorage) DeleteFile(fileURL string) error {
	// Remove leading /uploads if present
	filePath := strings.TrimPrefix(fileURL, "/uploads")
	fullPath := filepath.Join(s.uploadPath, filePath)

	if err := os.Remove(fullPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

func (s *FileStorage) detectFileType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))

	switch ext {
	case ".pdf":
		return "application/pdf"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".doc", ".docx":
		return "application/msword"
	case ".ppt", ".pptx":
		return "application/vnd.ms-powerpoint"
	case ".txt":
		return "text/plain"
	case ".zip":
		return "application/zip"
	default:
		return "application/octet-stream"
	}
}
