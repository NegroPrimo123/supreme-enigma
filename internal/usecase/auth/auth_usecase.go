package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"code-learning-platform/internal/domain"
	"code-learning-platform/internal/pkg/jwt"
	"code-learning-platform/internal/pkg/logger"
)

type AuthUsecase struct {
	userRepo   domain.UserRepository
	jwtService *jwt.JWTService
	logger     *logger.Logger
}

func NewAuthUsecase(userRepo domain.UserRepository, jwtService *jwt.JWTService, logger *logger.Logger) domain.UserUsecase {
	return &AuthUsecase{
		userRepo:   userRepo,
		jwtService: jwtService,
		logger:     logger,
	}
}

func (u *AuthUsecase) Register(req *domain.RegisterRequest) (*domain.AuthResponse, error) {
	// Check if user already exists
	existingUser, err := u.userRepo.GetByEmail(req.Email)
	if err == nil && existingUser != nil {
		return nil, domain.ErrUserAlreadyExists
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		u.logger.Errorf("Failed to hash password: %v", err)
		return nil, fmt.Errorf("failed to create user")
	}

	// Create user
	user := &domain.User{
		ID:           uuid.New(),
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		Role:         domain.UserRole(req.Role),
		FullName:     req.FullName,
	}

	if err := u.userRepo.Create(user); err != nil {
		u.logger.Errorf("Failed to create user: %v", err)
		return nil, fmt.Errorf("failed to create user")
	}

	// Generate tokens
	accessToken, refreshToken, err := u.jwtService.GenerateTokens(user.ID, user.Email, string(user.Role))
	if err != nil {
		u.logger.Errorf("Failed to generate tokens: %v", err)
		return nil, fmt.Errorf("failed to generate tokens")
	}

	return &domain.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user,
	}, nil
}

func (u *AuthUsecase) Login(req *domain.LoginRequest) (*domain.AuthResponse, error) {
	// Get user by email
	user, err := u.userRepo.GetByEmail(req.Email)
	if err != nil {
		if err == domain.ErrUserNotFound {
			return nil, domain.ErrInvalidPassword
		}
		u.logger.Errorf("Failed to get user: %v", err)
		return nil, fmt.Errorf("failed to login")
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, domain.ErrInvalidPassword
	}

	// Generate tokens
	accessToken, refreshToken, err := u.jwtService.GenerateTokens(user.ID, user.Email, string(user.Role))
	if err != nil {
		u.logger.Errorf("Failed to generate tokens: %v", err)
		return nil, fmt.Errorf("failed to generate tokens")
	}

	return &domain.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user,
	}, nil
}

func (u *AuthUsecase) RefreshToken(refreshToken string) (*domain.AuthResponse, error) {
	// Validate refresh token
	claims, err := u.jwtService.ValidateToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token")
	}

	// Get user
	user, err := u.userRepo.GetByID(claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Generate new tokens
	accessToken, newRefreshToken, err := u.jwtService.GenerateTokens(user.ID, user.Email, string(user.Role))
	if err != nil {
		u.logger.Errorf("Failed to generate tokens: %v", err)
		return nil, fmt.Errorf("failed to generate tokens")
	}

	return &domain.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		User:         user,
	}, nil
}

func (u *AuthUsecase) GetProfile(userID uuid.UUID) (*domain.User, error) {
	return u.userRepo.GetByID(userID)
}

func generateCourseCode() string {
	bytes := make([]byte, 4)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
