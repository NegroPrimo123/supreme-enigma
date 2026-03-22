package submission

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"code-learning-platform/internal/domain"
	"code-learning-platform/internal/pkg/docker"
	"code-learning-platform/internal/pkg/logger"
)

type SubmissionUsecase struct {
	submissionRepo    domain.SubmissionRepository
	submissionLogRepo domain.SubmissionLogRepository
	gradeRepo         domain.GradeRepository
	assignmentRepo    domain.AssignmentRepository
	courseRepo        domain.CourseRepository
	codeRunner        *docker.CodeRunner
	logger            *logger.Logger
}

func NewSubmissionUsecase(
	submissionRepo domain.SubmissionRepository,
	submissionLogRepo domain.SubmissionLogRepository,
	gradeRepo domain.GradeRepository,
	assignmentRepo domain.AssignmentRepository,
	courseRepo domain.CourseRepository,
	codeRunner *docker.CodeRunner,
	logger *logger.Logger,
) domain.SubmissionUsecase {
	return &SubmissionUsecase{
		submissionRepo:    submissionRepo,
		submissionLogRepo: submissionLogRepo,
		gradeRepo:         gradeRepo,
		assignmentRepo:    assignmentRepo,
		courseRepo:        courseRepo,
		codeRunner:        codeRunner,
		logger:            logger,
	}
}

func (u *SubmissionUsecase) Submit(req *domain.SubmitRequest, assignmentID, studentID uuid.UUID, ipAddress, userAgent string) (*domain.Submission, error) {
	// Get assignment
	assignment, err := u.assignmentRepo.GetByID(assignmentID)
	if err != nil {
		return nil, err
	}

	// Check if student is enrolled in the course
	enrolled, err := u.courseRepo.IsEnrolled(assignment.Lesson.Module.CourseID, studentID)
	if err != nil {
		return nil, err
	}
	if !enrolled {
		return nil, domain.ErrForbidden
	}

	// Create submission record
	submission := &domain.Submission{
		ID:           uuid.New(),
		AssignmentID: assignmentID,
		StudentID:    studentID,
		Code:         req.Code,
		Status:       domain.StatusPending,
	}

	if err := u.submissionRepo.Create(submission); err != nil {
		u.logger.Errorf("Failed to create submission: %v", err)
		return nil, fmt.Errorf("failed to create submission")
	}

	// Save event logs
	for _, event := range req.EventLogs {
		log := &domain.SubmissionLog{
			ID:           uuid.New(),
			SubmissionID: submission.ID,
			EventType:    event.EventType,
			EventData:    event.EventData,
			IPAddress:    ipAddress,
			UserAgent:    userAgent,
			CreatedAt:    event.Timestamp,
		}

		if err := u.submissionLogRepo.Create(log); err != nil {
			u.logger.Errorf("Failed to save submission log: %v", err)
		}
	}

	// Run code in background goroutine
	go u.evaluateSubmission(submission, assignment)

	return submission, nil
}

func (u *SubmissionUsecase) evaluateSubmission(submission *domain.Submission, assignment *domain.Assignment) {
	u.logger.Infof("========== EVALUATE SUBMISSION START ==========")
	u.logger.Infof("Submission ID: %s", submission.ID)
	u.logger.Infof("Assignment ID: %s", assignment.ID)
	u.logger.Infof("Assignment Title: %s", assignment.Title)
	u.logger.Infof("Language: %s", assignment.Language)
	u.logger.Infof("Code length: %d", len(submission.Code))
	u.logger.Infof("Tests JSON: %s", string(assignment.TestsJSON))

	defer func() {
		if r := recover(); r != nil {
			u.logger.Errorf("Panic in evaluateSubmission: %v", r)
			submission.Status = domain.StatusFailed
			resultJSON, _ := json.Marshal(map[string]string{"error": fmt.Sprintf("panic: %v", r)})
			submission.ResultJSON = resultJSON
			if err := u.submissionRepo.Update(submission); err != nil {
				u.logger.Errorf("Failed to update submission after panic: %v", err)
			}
		}
	}()

	// Update status to running
	submission.Status = domain.StatusRunning
	if err := u.submissionRepo.Update(submission); err != nil {
		u.logger.Errorf("Failed to update submission status to running: %v", err)
		return
	}
	u.logger.Infof("Submission status updated to running")

	// Parse tests
	var tests []domain.TestCase
	u.logger.Infof("Attempting to parse tests JSON...")

	if err := json.Unmarshal(assignment.TestsJSON, &tests); err != nil {
		u.logger.Errorf("Failed to parse tests: %v", err)
		u.logger.Errorf("Raw TestsJSON: %s", string(assignment.TestsJSON))

		// Try to parse as string
		var testsStr string
		if err2 := json.Unmarshal(assignment.TestsJSON, &testsStr); err2 == nil {
			u.logger.Infof("TestsJSON is a string, trying to parse inner: %s", testsStr)
			if err3 := json.Unmarshal([]byte(testsStr), &tests); err3 != nil {
				u.logger.Errorf("Failed to parse string as array: %v", err3)
				submission.Status = domain.StatusFailed
				resultJSON, _ := json.Marshal(map[string]string{"error": fmt.Sprintf("invalid tests format: %v", err3)})
				submission.ResultJSON = resultJSON
				u.submissionRepo.Update(submission)
				return
			}
		} else {
			submission.Status = domain.StatusFailed
			resultJSON, _ := json.Marshal(map[string]string{"error": fmt.Sprintf("failed to parse tests: %v", err)})
			submission.ResultJSON = resultJSON
			u.submissionRepo.Update(submission)
			return
		}
	}

	u.logger.Infof("Successfully parsed %d tests", len(tests))
	for i, test := range tests {
		u.logger.Debugf("Test %d: input=%s, expected=%s, weight=%d", i, test.Input, test.Expected, test.Weight)
	}

	if len(tests) == 0 {
		u.logger.Errorf("No tests found for assignment %s", assignment.ID)
		submission.Status = domain.StatusFailed
		resultJSON, _ := json.Marshal(map[string]string{"error": "no tests found"})
		submission.ResultJSON = resultJSON
		u.submissionRepo.Update(submission)
		return
	}

	// Run code in Docker
	u.logger.Infof("Running code in Docker...")
	startTime := time.Now()

	result, err := u.codeRunner.RunCode(
		submission.Code,
		assignment.Language,
		tests,
		assignment.TimeLimit,
		assignment.MemoryLimit,
	)

	executionTime := int(time.Since(startTime).Milliseconds())
	u.logger.Infof("Code execution completed in %d ms", executionTime)

	if err != nil {
		u.logger.Errorf("Failed to run code: %v", err)
		submission.Status = domain.StatusFailed
		resultJSON, _ := json.Marshal(map[string]string{"error": err.Error()})
		submission.ResultJSON = resultJSON
		submission.ExecutionTime = &executionTime
		u.submissionRepo.Update(submission)
		return
	}

	// Save results
	u.logger.Infof("Code execution result: %+v", result)
	resultJSON, _ := json.Marshal(result)
	submission.ResultJSON = resultJSON
	submission.Status = domain.StatusCompleted
	submission.Score = &result.Score
	submission.ExecutionTime = &executionTime

	// Calculate memory used (simplified)
	memoryUsed := 0
	submission.MemoryUsed = &memoryUsed

	if err := u.submissionRepo.Update(submission); err != nil {
		u.logger.Errorf("Failed to update submission: %v", err)
	}

	u.logger.Infof("Submission %s completed with score %d", submission.ID, result.Score)
	u.logger.Infof("========== EVALUATE SUBMISSION END ==========")
}

func (u *SubmissionUsecase) GetSubmission(id uuid.UUID, userID uuid.UUID, role domain.UserRole) (*domain.Submission, error) {
	submission, err := u.submissionRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Check permissions
	if role == domain.RoleStudent && submission.StudentID != userID {
		return nil, domain.ErrForbidden
	}

	if role == domain.RoleTeacher {
		// Check if teacher owns the course
		if submission.Assignment.Lesson.Module.Course.TeacherID != userID {
			return nil, domain.ErrForbidden
		}
	}

	// Get logs - конвертируем []*domain.SubmissionLog в []domain.SubmissionLog
	logs, err := u.submissionLogRepo.GetBySubmission(id)
	if err == nil {
		// Конвертируем указатели в значения
		convertedLogs := make([]domain.SubmissionLog, len(logs))
		for i, log := range logs {
			if log != nil {
				convertedLogs[i] = *log
			}
		}
		submission.Logs = convertedLogs
	}

	// Get grade
	grade, err := u.gradeRepo.GetBySubmission(id)
	if err == nil && grade != nil {
		submission.Grade = grade
	}

	return submission, nil
}

func (u *SubmissionUsecase) GetAssignmentSubmissions(assignmentID uuid.UUID, teacherID uuid.UUID) ([]*domain.Submission, error) {
	// Check if teacher has access to this assignment
	assignment, err := u.assignmentRepo.GetByID(assignmentID)
	if err != nil {
		return nil, err
	}

	if assignment.Lesson.Module.Course.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}

	return u.submissionRepo.GetByAssignment(assignmentID, uuid.Nil)
}

func (u *SubmissionUsecase) GetStudentSubmissions(studentID uuid.UUID) ([]*domain.Submission, error) {
	return u.submissionRepo.GetStudentSubmissions(studentID)
}

func (u *SubmissionUsecase) GradeSubmission(submissionID uuid.UUID, teacherID uuid.UUID, grade int, comment string) (*domain.Grade, error) {
	submission, err := u.submissionRepo.GetByID(submissionID)
	if err != nil {
		return nil, err
	}

	// Check if teacher owns the course
	if submission.Assignment.Lesson.Module.Course.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}

	// Check if already graded
	existingGrade, err := u.gradeRepo.GetBySubmission(submissionID)
	if err == nil && existingGrade != nil {
		return nil, domain.ErrAlreadyGraded
	}

	// Create grade
	newGrade := &domain.Grade{
		ID:           uuid.New(),
		SubmissionID: submissionID,
		GradedBy:     teacherID,
		Grade:        grade,
		Comment:      comment,
		GradedAt:     time.Now(),
	}

	if err := u.gradeRepo.Create(newGrade); err != nil {
		u.logger.Errorf("Failed to create grade: %v", err)
		return nil, fmt.Errorf("failed to grade submission")
	}

	// Update submission score
	submission.Score = &grade
	u.submissionRepo.Update(submission)

	return newGrade, nil
}

func (u *SubmissionUsecase) RunTests(assignmentID uuid.UUID, code string, userID uuid.UUID, role domain.UserRole) (*domain.SubmissionResult, error) {
	// Get assignment
	assignment, err := u.assignmentRepo.GetByID(assignmentID)
	if err != nil {
		return nil, err
	}

	u.logger.Infof("=== Running tests for assignment: %s ===", assignmentID)
	u.logger.Infof("Language: %s", assignment.Language)
	u.logger.Infof("Raw TestsJSON: %s", string(assignment.TestsJSON))

	// Parse tests
	var tests []domain.TestCase

	// Пробуем распарсить как массив
	if err := json.Unmarshal(assignment.TestsJSON, &tests); err != nil {
		u.logger.Errorf("Failed to parse as array: %v", err)

		// Пробуем распарсить как строку
		var testsStr string
		if err2 := json.Unmarshal(assignment.TestsJSON, &testsStr); err2 == nil {
			u.logger.Infof("TestsJSON is a string, trying to parse: %s", testsStr)
			if err3 := json.Unmarshal([]byte(testsStr), &tests); err3 != nil {
				u.logger.Errorf("Failed to parse string as array: %v", err3)
				return nil, fmt.Errorf("failed to parse tests: %w", err3)
			}
		} else {
			return nil, fmt.Errorf("failed to parse tests: %w", err)
		}
	}

	u.logger.Infof("Successfully parsed %d tests", len(tests))
	for i, test := range tests {
		u.logger.Infof("Test %d: input=%s, expected=%s, weight=%d", i, test.Input, test.Expected, test.Weight)
	}

	if len(tests) == 0 {
		return &domain.SubmissionResult{
			Success:     false,
			TotalTests:  0,
			PassedTests: 0,
			Score:       0,
			Errors:      []string{"No tests found for this assignment"},
		}, nil
	}

	// Run code in Docker
	result, err := u.codeRunner.RunCode(
		code,
		assignment.Language,
		tests,
		assignment.TimeLimit,
		assignment.MemoryLimit,
	)

	if err != nil {
		u.logger.Errorf("Error running code: %v", err)
		return &domain.SubmissionResult{
			Success: false,
			Errors:  []string{err.Error()},
		}, nil
	}

	return result, nil
}

func (u *SubmissionUsecase) GetStudentSubmissionsForAssignment(assignmentID uuid.UUID, studentID uuid.UUID) ([]*domain.Submission, error) {
	// Check if student has access to this assignment
	assignment, err := u.assignmentRepo.GetByID(assignmentID)
	if err != nil {
		return nil, err
	}

	enrolled, err := u.courseRepo.IsEnrolled(assignment.Lesson.Module.CourseID, studentID)
	if err != nil {
		return nil, err
	}
	if !enrolled {
		return nil, domain.ErrForbidden
	}

	return u.submissionRepo.GetByAssignment(assignmentID, studentID)
}
