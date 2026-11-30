package user

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// UserService defines the user service interface
type UserService interface {
	Create(userReq *CreateUserRequest) (*UserResponse, error)
	GetByID(id uint) (*UserResponse, error)
	GetByUsername(username string) (*UserResponse, error)
	GetAll(page, limit int) ([]UserResponse, int64, error)
	Update(actorID, id uint, updateReq *UpdateUserRequest) (*UserResponse, error)
	Delete(actorID, id uint) error
	Authenticate(username, password string) (*User, error)
	SeedDefaultUsers() error
}

// userService implements UserService
type userService struct {
	db *gorm.DB
}

// NewUserService creates a new user service instance
func NewUserService(database *gorm.DB) UserService {
	return &userService{
		db: database,
	}
}

// Create creates a new user
func (s *userService) Create(userReq *CreateUserRequest) (*UserResponse, error) {
	// Check if username already exists
	var existingUser User
	if err := s.db.Unscoped().Where("LOWER(username) = LOWER(?)", userReq.Username).First(&existingUser).Error; err == nil {
		return nil, errUsernameTaken
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(userReq.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errPasswordHash
	}

	// Create user
	user := &User{
		Username:       userReq.Username,
		Password:       string(hashedPassword),
		Role:           userReq.Role,
		SessionVersion: 1,
	}

	// Set default role if not provided
	if user.Role == "" {
		user.Role = "Writer"
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, err
	}

	response := user.ToResponse()
	return &response, nil
}

// GetByID retrieves a user by ID
func (s *userService) GetByID(id uint) (*UserResponse, error) {
	var user User
	if err := s.db.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	response := user.ToResponse()
	return &response, nil
}

// GetByUsername retrieves a user by username
func (s *userService) GetByUsername(username string) (*UserResponse, error) {
	var user User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	response := user.ToResponse()
	return &response, nil
}

// GetAll retrieves all users with pagination
func (s *userService) GetAll(page, limit int) ([]UserResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	var users []User
	var total int64

	// Count total records
	if err := s.db.Model(&User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	if err := s.db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, 0, err
	}

	// Convert to response
	responses := make([]UserResponse, len(users))
	for i, user := range users {
		responses[i] = user.ToResponse()
	}

	return responses, total, nil
}

// Update updates a user
func (s *userService) Update(actorID, id uint, updateReq *UpdateUserRequest) (*UserResponse, error) {
	if actorID == id && ((updateReq.Disabled != nil && *updateReq.Disabled) || (updateReq.Role != "" && updateReq.Role != AdminRole)) {
		return nil, errSelfManagement
	}
	var response *UserResponse
	err := s.withAdminAccounts(actorID, id, func(tx *gorm.DB, account User) error {
		var err error
		response, err = updateAccount(tx, account, updateReq)
		return err
	})
	return response, err
}

var (
	errSelfManagement = errors.New("you cannot disable, delete, or remove administrator access from your own account")
	errAdminRequired  = errors.New("an active administrator account is required")
	errUserNotFound   = errors.New("user not found")
	errUsernameTaken  = errors.New("username already taken")
	errPasswordHash   = errors.New("password exceeds the supported length")
)

func (s *userService) withAdminAccounts(actorID, id uint, change func(*gorm.DB, User) error) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var accounts []User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id IN ?", []uint{actorID, id}).Order("id").Find(&accounts).Error; err != nil {
			return err
		}
		var target User
		authorized := false
		for _, account := range accounts {
			if account.ID == actorID {
				authorized = !account.Disabled && account.Role == AdminRole
			}
			if account.ID == id {
				target = account
			}
		}
		if !authorized {
			return errAdminRequired
		}
		if target.ID == 0 {
			return errUserNotFound
		}
		return change(tx, target)
	})
}

func updateAccount(db *gorm.DB, user User, updateReq *UpdateUserRequest) (*UserResponse, error) {
	// Prepare update data
	updateData := make(map[string]interface{})

	if updateReq.Username != "" && updateReq.Username != user.Username {
		// Check if new username is already taken
		var existingUser User
		if err := db.Unscoped().Where("LOWER(username) = LOWER(?) AND id != ?", updateReq.Username, user.ID).First(&existingUser).Error; err == nil {
			return nil, errUsernameTaken
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		updateData["username"] = updateReq.Username
	}

	if updateReq.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(updateReq.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, errPasswordHash
		}
		updateData["password"] = string(hashedPassword)
	}

	if updateReq.Role != "" && updateReq.Role != user.Role {
		updateData["role"] = updateReq.Role
	}
	if updateReq.Disabled != nil && *updateReq.Disabled != user.Disabled {
		updateData["disabled"] = *updateReq.Disabled
	}
	if updateData["disabled"] == true || updateData["username"] != nil || updateData["password"] != nil {
		updateData["session_version"] = user.SessionVersion + 1
	}

	// Perform update
	if len(updateData) > 0 {
		if err := db.Model(&user).Updates(updateData).Error; err != nil {
			return nil, err
		}
	}

	// Refresh user data
	if err := db.First(&user, user.ID).Error; err != nil {
		return nil, err
	}

	response := user.ToResponse()
	return &response, nil
}

// Delete deletes a user (soft delete)
func (s *userService) Delete(actorID, id uint) error {
	if actorID == id {
		return errSelfManagement
	}
	return s.withAdminAccounts(actorID, id, func(tx *gorm.DB, account User) error {
		return tx.Delete(&account).Error
	})
}

func (s *userService) Authenticate(username, password string) (*User, error) {
	var user User
	if err := s.db.Where("LOWER(username) = ?", strings.ToLower(strings.TrimSpace(username))).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid credentials")
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil || user.Disabled {
		return nil, errors.New("invalid credentials")
	}

	return &user, nil
}

// SeedDefaultUsers initializes an empty installation without overwriting managed accounts.
func (s *userService) SeedDefaultUsers() error {
	defaultUsers := []struct {
		Username string
		Password string
		Role     string
	}{
		{
			Username: getEnv("SPENDING_TRACKER_ADMIN_USERNAME", "admin"),
			Password: getEnv("SPENDING_TRACKER_ADMIN_PASSWORD", "dev-password-change-me"),
			Role:     "Admin",
		},
		{
			Username: getEnv("SPENDING_TRACKER_WRITER_USERNAME", "user"),
			Password: getEnv("SPENDING_TRACKER_WRITER_PASSWORD", "dev-password-change-me"),
			Role:     "Writer",
		},
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Unscoped().Model(&User{}).Count(&count).Error; err != nil {
			return err
		}
		if count != 0 {
			return nil
		}
		for _, defaultUser := range defaultUsers {
			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(defaultUser.Password), bcrypt.DefaultCost)
			if err != nil {
				return fmt.Errorf("failed to hash password for %s: %w", defaultUser.Username, err)
			}
			account := &User{Username: defaultUser.Username, Password: string(hashedPassword), Role: defaultUser.Role, SessionVersion: 1}
			if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "username"}}, DoNothing: true}).Create(account).Error; err != nil {
				return fmt.Errorf("failed to create default user %s: %w", defaultUser.Username, err)
			}
		}
		return nil
	})
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
