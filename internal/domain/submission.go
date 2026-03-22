package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type SubmissionStatus string

const (
	StatusPending   SubmissionStatus = "pending"
	StatusRunning   SubmissionStatus = "running"
	StatusCompleted SubmissionStatus = "completed"
	StatusFailed    SubmissionStatus = "failed"
)

type Submission struct {
	ID            uuid.UUID        `json:"id" gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	AssignmentID  uuid.UUID        `json:"assignment_id" gorm:"type:uuid;column:assignment_id;not null"`
	Assignment    *Assignment      `json:"assignment,omitempty" gorm:"foreignKey:AssignmentID"`
	StudentID     uuid.UUID        `json:"student_id" gorm:"type:uuid;column:student_id;not null"`
	Student       *User            `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	Code          string           `json:"code" gorm:"type:text;not null"`
	Status        SubmissionStatus `json:"status" gorm:"default:'pending'"`
	ResultJSON    json.RawMessage  `json:"result_json,omitempty" gorm:"type:jsonb"`
	Score         *int             `json:"score,omitempty"`
	ExecutionTime *int             `json:"execution_time,omitempty"`
	MemoryUsed    *int             `json:"memory_used,omitempty"`
	CreatedAt     time.Time        `json:"created_at" gorm:"column:created_at"`
	UpdatedAt     time.Time        `json:"updated_at" gorm:"column:updated_at"`
	Logs          []SubmissionLog  `json:"logs,omitempty" gorm:"foreignKey:SubmissionID"`
	Grade         *Grade           `json:"grade,omitempty" gorm:"foreignKey:SubmissionID"`
}

type SubmissionResult struct {
	Success     bool         `json:"success"`
	TotalTests  int          `json:"total_tests"`
	PassedTests int          `json:"passed_tests"`
	Score       int          `json:"score"`
	Output      string       `json:"output,omitempty"`
	Errors      []string     `json:"errors,omitempty"`
	TestResults []TestResult `json:"test_results,omitempty"`
}

type TestResult struct {
	TestName      string `json:"test_name"`
	Passed        bool   `json:"passed"`
	Expected      string `json:"expected"`
	Got           string `json:"got"`
	Error         string `json:"error,omitempty"`
	ExecutionTime int    `json:"execution_time,omitempty"`
}

type SubmissionLog struct {
	ID           uuid.UUID       `json:"id" gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	SubmissionID uuid.UUID       `json:"submission_id" gorm:"type:uuid;column:submission_id;not null"`
	Submission   *Submission     `json:"submission,omitempty" gorm:"foreignKey:SubmissionID"`
	EventType    string          `json:"event_type" gorm:"column:event_type;not null"`
	EventData    json.RawMessage `json:"event_data,omitempty" gorm:"type:jsonb"`
	IPAddress    string          `json:"ip_address,omitempty" gorm:"column:ip_address"`
	UserAgent    string          `json:"user_agent,omitempty" gorm:"column:user_agent"`
	CreatedAt    time.Time       `json:"created_at" gorm:"column:created_at"`
}

type Grade struct {
	ID           uuid.UUID   `json:"id" gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	SubmissionID uuid.UUID   `json:"submission_id" gorm:"type:uuid;column:submission_id;not null"`
	Submission   *Submission `json:"submission,omitempty" gorm:"foreignKey:SubmissionID"`
	GradedBy     uuid.UUID   `json:"graded_by" gorm:"type:uuid;column:graded_by;not null"`
	GradedByUser *User       `json:"graded_by_user,omitempty" gorm:"foreignKey:GradedBy"`
	Grade        int         `json:"grade" gorm:"not null"`
	Comment      string      `json:"comment,omitempty"`
	GradedAt     time.Time   `json:"graded_at" gorm:"column:graded_at"`
}

type SubmissionRepository interface {
	Create(submission *Submission) error
	GetByID(id uuid.UUID) (*Submission, error)
	GetByAssignment(assignmentID uuid.UUID, studentID uuid.UUID) ([]*Submission, error)
	GetStudentSubmissions(studentID uuid.UUID) ([]*Submission, error)
	Update(submission *Submission) error
	Delete(id uuid.UUID) error
}

type SubmissionLogRepository interface {
	Create(log *SubmissionLog) error
	GetBySubmission(submissionID uuid.UUID) ([]*SubmissionLog, error)
}

type GradeRepository interface {
	Create(grade *Grade) error
	GetBySubmission(submissionID uuid.UUID) (*Grade, error)
	Update(grade *Grade) error
}

type SubmitRequest struct {
	Code      string          `json:"code" validate:"required"`
	EventLogs []EventLogEntry `json:"event_logs,omitempty"`
	IPAddress string          `json:"ip_address,omitempty"`
	UserAgent string          `json:"user_agent,omitempty"`
}

type EventLogEntry struct {
	EventType string          `json:"event_type"`
	EventData json.RawMessage `json:"event_data"`
	Timestamp time.Time       `json:"timestamp"`
}

type SubmissionUsecase interface {
	Submit(req *SubmitRequest, assignmentID, studentID uuid.UUID, ipAddress, userAgent string) (*Submission, error)
	GetSubmission(id uuid.UUID, userID uuid.UUID, role UserRole) (*Submission, error)
	GetAssignmentSubmissions(assignmentID uuid.UUID, teacherID uuid.UUID) ([]*Submission, error)
	GetStudentSubmissions(studentID uuid.UUID) ([]*Submission, error)
	GetStudentSubmissionsForAssignment(assignmentID uuid.UUID, studentID uuid.UUID) ([]*Submission, error)
	GradeSubmission(submissionID uuid.UUID, teacherID uuid.UUID, grade int, comment string) (*Grade, error)
	RunTests(assignmentID uuid.UUID, code string, userID uuid.UUID, role UserRole) (*SubmissionResult, error)
}
