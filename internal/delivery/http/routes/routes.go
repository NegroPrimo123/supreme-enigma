package routes

import (
	"time"

	"github.com/labstack/echo/v4"

	"code-learning-platform/internal/config"
	"code-learning-platform/internal/delivery/http/handlers"
	"code-learning-platform/internal/delivery/http/middleware"
	"code-learning-platform/internal/pkg/database"
	"code-learning-platform/internal/pkg/docker"
	"code-learning-platform/internal/pkg/jwt"
	"code-learning-platform/internal/pkg/logger"
	"code-learning-platform/internal/repository/postgres"
	"code-learning-platform/internal/usecase/assignment"
	"code-learning-platform/internal/usecase/auth"
	"code-learning-platform/internal/usecase/course"
	"code-learning-platform/internal/usecase/lesson"
	"code-learning-platform/internal/usecase/module"
	"code-learning-platform/internal/usecase/submission"
)

func SetupRoutes(e *echo.Echo, db *database.Database, redis *database.RedisClient, cfg *config.Config, log *logger.Logger) {
	// Initialize services
	jwtService := jwt.NewJWTService(cfg.JWTSecret, cfg.JWTExpiration, cfg.JWTRefreshExpiration)

	// Initialize repositories
	userRepo := postgres.NewUserRepository(db.GormDB)
	courseRepo := postgres.NewCourseRepository(db.GormDB)

	// Initialize usecases
	authUsecase := auth.NewAuthUsecase(userRepo, jwtService, log)
	courseUsecase := course.NewCourseUsecase(courseRepo, userRepo, log)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authUsecase, log)
	courseHandler := handlers.NewCourseHandler(courseUsecase, log)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtService)

	// API v1 group
	api := e.Group("/api")

	// Public routes
	authGroup := api.Group("/auth")
	authGroup.POST("/register", authHandler.Register)
	authGroup.POST("/login", authHandler.Login)
	authGroup.POST("/refresh", authHandler.Refresh)

	// Protected routes (require authentication)
	protected := api.Group("")
	protected.Use(authMiddleware.Authenticate)

	// Course routes
	courses := protected.Group("/courses")
	courses.POST("", courseHandler.CreateCourse, authMiddleware.RequireTeacher)
	courses.GET("/my", courseHandler.GetMyCourses)
	courses.GET("/:id", courseHandler.GetCourse)
	courses.PUT("/:id", courseHandler.UpdateCourse, authMiddleware.RequireTeacher)
	courses.DELETE("/:id", courseHandler.DeleteCourse, authMiddleware.RequireTeacher)
	courses.GET("/:id/students", courseHandler.GetEnrolledStudents, authMiddleware.RequireTeacher)

	// Student specific routes
	studentGroup := protected.Group("/student")
	studentGroup.POST("/courses/:code/join", courseHandler.JoinCourse, authMiddleware.RequireStudent)

	// Initialize new repositories
	moduleRepo := postgres.NewModuleRepository(db.GormDB)
	lessonRepo := postgres.NewLessonRepository(db.GormDB)
	assignmentRepo := postgres.NewAssignmentRepository(db.GormDB)

	// Initialize new usecases
	moduleUsecase := module.NewModuleUsecase(moduleRepo, courseRepo, log)
	lessonUsecase := lesson.NewLessonUsecase(lessonRepo, moduleRepo, courseRepo, log)
	assignmentUsecase := assignment.NewAssignmentUsecase(assignmentRepo, lessonRepo, courseRepo, log)

	// Initialize new handlers
	moduleHandler := handlers.NewModuleHandler(moduleUsecase, log)
	lessonHandler := handlers.NewLessonHandler(lessonUsecase, log)
	assignmentHandler := handlers.NewAssignmentHandler(assignmentUsecase, log)

	// Module routes (teacher only) - FIXED: removed trailing slash
	modules := protected.Group("/modules")
	modules.POST("", moduleHandler.CreateModule, authMiddleware.RequireTeacher)
	modules.PUT("/:id", moduleHandler.UpdateModule, authMiddleware.RequireTeacher)
	modules.DELETE("/:id", moduleHandler.DeleteModule, authMiddleware.RequireTeacher)

	// Lesson routes - FIXED: removed trailing slash
	lessons := protected.Group("/lessons")
	lessons.POST("", lessonHandler.CreateLesson, authMiddleware.RequireTeacher)
	lessons.PUT("/:id", lessonHandler.UpdateLesson, authMiddleware.RequireTeacher)
	lessons.DELETE("/:id", lessonHandler.DeleteLesson, authMiddleware.RequireTeacher)

	// Assignment routes - FIXED: removed trailing slash
	assignments := protected.Group("/assignments")
	assignments.POST("", assignmentHandler.CreateAssignment, authMiddleware.RequireTeacher)
	assignments.GET("/:id", assignmentHandler.GetAssignment)
	assignments.PUT("/:id", assignmentHandler.UpdateAssignment, authMiddleware.RequireTeacher)
	assignments.DELETE("/:id", assignmentHandler.DeleteAssignment, authMiddleware.RequireTeacher)
	assignments.POST("/:id/files", assignmentHandler.AddFile, authMiddleware.RequireTeacher)

	// Public routes for getting content (with authentication)
	api.GET("/courses/:course_id/modules", moduleHandler.GetModules, authMiddleware.Authenticate)
	api.GET("/modules/:module_id/lessons", lessonHandler.GetLessons, authMiddleware.Authenticate)

	// Initialize submission components
	submissionRepo := postgres.NewSubmissionRepository(db.GormDB)
	submissionLogRepo := postgres.NewSubmissionLogRepository(db.GormDB)
	gradeRepo := postgres.NewGradeRepository(db.GormDB)

	// Initialize Docker runner
	codeRunner, err := docker.NewCodeRunner(log)
	if err != nil {
		log.Fatalf("Failed to create code runner: %v", err)
	}

	submissionUsecase := submission.NewSubmissionUsecase(
		submissionRepo,
		submissionLogRepo,
		gradeRepo,
		assignmentRepo,
		courseRepo,
		codeRunner,
		log,
	)

	submissionHandler := handlers.NewSubmissionHandler(submissionUsecase, log)

	// Submission routes
	submissions := protected.Group("/submissions")
	submissions.GET("/my", submissionHandler.GetMySubmissions, authMiddleware.RequireStudent)
	submissions.GET("/:id", submissionHandler.GetSubmission)
	submissions.POST("/:id/grade", submissionHandler.GradeSubmission, authMiddleware.RequireTeacher)

	// Assignment routes (additional)
	assignments.POST("/:id/submit", submissionHandler.SubmitAssignment, authMiddleware.RequireStudent)
	assignments.POST("/:id/run-tests", submissionHandler.RunTests)
	assignments.GET("/:id/submissions", submissionHandler.GetAssignmentSubmissions, authMiddleware.RequireTeacher)

	// Student assignment list
	studentGroup.GET("/assignments", submissionHandler.GetMySubmissions, authMiddleware.RequireStudent)

	lessons.GET("/:id", lessonHandler.GetLesson, authMiddleware.Authenticate)

	// Get single module
	modules.GET("/:id", moduleHandler.GetModule, authMiddleware.Authenticate)

	// Get assignments by lesson
	api.GET("/assignments/lesson/:lesson_id", assignmentHandler.GetAssignmentsByLesson, authMiddleware.Authenticate)

	// Get student submissions for assignment
	assignments.GET("/:id/submissions/my", submissionHandler.GetMySubmissionsForAssignment, authMiddleware.RequireStudent)

	// Health check
	api.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{
			"status":    "ok",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})
}
