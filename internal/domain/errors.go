package domain

import "errors"

var (
	// User errors
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrInvalidPassword   = errors.New("invalid password")

	// Course errors
	ErrCourseNotFound    = errors.New("course not found")
	ErrCourseCodeExists  = errors.New("course code already exists")
	ErrAlreadyEnrolled   = errors.New("already enrolled in this course")
	ErrNotEnrolled       = errors.New("not enrolled in this course")
	ErrInvalidCourseCode = errors.New("invalid course code")

	// Module errors
	ErrModuleNotFound = errors.New("module not found")

	// Lesson errors
	ErrLessonNotFound = errors.New("lesson not found")

	// Assignment errors
	ErrAssignmentNotFound = errors.New("assignment not found")

	// Submission errors
	ErrSubmissionNotFound = errors.New("submission not found")
	ErrAlreadyGraded      = errors.New("submission already graded")

	// Permission errors
	ErrForbidden    = errors.New("access forbidden")
	ErrUnauthorized = errors.New("unauthorized")

	// Validation errors
	ErrInvalidInput = errors.New("invalid input")
)
