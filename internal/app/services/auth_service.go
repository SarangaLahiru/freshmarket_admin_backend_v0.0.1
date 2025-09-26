package services

import (
	"errors"
	"fmt"
	"os"

	"time"

	"freshmarket-backend/internal/domain/entities"
	"freshmarket-backend/internal/domain/repositories"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	authRepo repositories.AuthRepository
	userRepo repositories.UserRepository
	orgRepo  repositories.OrganizationRepository
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token        string                 `json:"token"`
	User         *entities.User         `json:"user"`
	Organization *entities.Organization `json:"organization"`
	Role         *RoleInfo              `json:"role"`
	Permissions  []string               `json:"permissions"`
}

type RoleInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Claims struct {
	UserID         string   `json:"user_id"`
	OrganizationID string   `json:"organization_id"`
	Role           string   `json:"role"`
	Permissions    []string `json:"permissions"`
	jwt.RegisteredClaims
}

func NewAuthService(authRepo repositories.AuthRepository, userRepo repositories.UserRepository, orgRepo repositories.OrganizationRepository) *AuthService {
	return &AuthService{
		authRepo: authRepo,
		userRepo: userRepo,
		orgRepo:  orgRepo,
	}
}
func (s *AuthService) Login(request LoginRequest, orgID string) (*AuthResponse, error) {
	var user *entities.User
	var err error

	if orgID != "" {
		// Normal path: tenant was provided
		user, err = s.authRepo.FindUserByEmail(request.Email, orgID)
		if err != nil {
			return nil, fmt.Errorf("invalid credentials")
		}
	} else {
		// Discovery path: no tenant header → resolve org by email
		user, err = s.authRepo.FindUserByEmailAnyOrg(request.Email)
		if err != nil {
			return nil, fmt.Errorf("invalid credentials")
		}
		if user.OrganizationID == nil || *user.OrganizationID == "" {
			return nil, fmt.Errorf("user has no organization")
		}
		orgID = *user.OrganizationID
	}

	// Password check
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Load roles & org
	userWithRoles, err := s.authRepo.FindUserWithRoles(user.ID, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to load user roles")
	}

	org, err := s.orgRepo.GetByID(orgID)
	if err != nil {
		return nil, fmt.Errorf("organization not found")
	}

	// Permissions
	permissions, err := s.authRepo.GetUserPermissions(user.ID, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to load permissions")
	}

	// Primary role
	role := &RoleInfo{
		ID:          "role-admin",
		Name:        "admin",
		Description: "Administrator with full access",
	}
	if len(userWithRoles.UserRoles) > 0 && userWithRoles.UserRoles[0].Role != nil {
		role.ID = userWithRoles.UserRoles[0].Role.ID.String()
		role.Name = userWithRoles.UserRoles[0].Role.Name
		if userWithRoles.UserRoles[0].Role.Description != nil {
			role.Description = *userWithRoles.UserRoles[0].Role.Description
		}
	}

	// Token
	token, err := s.generateToken(user.ID.String(), orgID, role.Name, permissions)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token")
	}

	// scrub
	userWithRoles.PasswordHash = ""

	return &AuthResponse{
		Token:        token,
		User:         userWithRoles,
		Organization: org, // includes slug
		Role:         role,
		Permissions:  permissions,
	}, nil
}

// func (s *AuthService) Login(request LoginRequest, orgID string) (*AuthResponse, error) {
// 	// Find user by email
// 	user, err := s.authRepo.FindUserByEmail(request.Email, orgID)
// 	if err != nil {
// 		return nil, fmt.Errorf("invalid credentials")
// 	}

// 	// Verify password
// 	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)); err != nil {
// 		return nil, fmt.Errorf("invalid credentials")
// 	}

// 	// Get user with roles
// 	userWithRoles, err := s.authRepo.FindUserWithRoles(user.ID, orgID)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to load user roles")
// 	}

// 	// Get organization
// 	org, err := s.orgRepo.GetByID(orgID)
// 	if err != nil {
// 		return nil, fmt.Errorf("organization not found")
// 	}

// 	// Get permissions
// 	permissions, err := s.authRepo.GetUserPermissions(user.ID, orgID)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to load permissions")
// 	}

// 	// Determine primary role
// 	role := &RoleInfo{
// 		ID:          "role-admin",
// 		Name:        "admin",
// 		Description: "Administrator with full access",
// 	}
// 	if len(userWithRoles.UserRoles) > 0 && userWithRoles.UserRoles[0].Role != nil {
// 		role.ID = userWithRoles.UserRoles[0].Role.ID.String()
// 		role.Name = userWithRoles.UserRoles[0].Role.Name
// 		if userWithRoles.UserRoles[0].Role.Description != nil {
// 			role.Description = *userWithRoles.UserRoles[0].Role.Description
// 		}
// 	}
// 	// Generate JWT token
// 	token, err := s.generateToken(user.ID.String(), orgID, role.Name, permissions)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to generate token")
// 	}

// 	// Remove password hash before returning
// 	userWithRoles.PasswordHash = ""

// 	return &AuthResponse{
// 		Token:        token,
// 		User:         userWithRoles,
// 		Organization: org,
// 		Role:         role,
// 		Permissions:  permissions,
// 	}, nil
// }

func (s *AuthService) generateToken(userID, orgID, role string, permissions []string) (string, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "your-secret-key"
	}

	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		UserID:         userID,
		OrganizationID: orgID,
		Role:           role,
		Permissions:    permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "your-secret-key"
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

func (s *AuthService) CreateUser(request *entities.User) (*entities.User, error) {
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("defaultPassword123"), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password")
	}

	request.PasswordHash = string(hashedPassword)
	request.ID = uuid.New()

	if err := s.authRepo.CreateUser(request); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Remove password hash before returning
	request.PasswordHash = ""
	return request, nil
}
