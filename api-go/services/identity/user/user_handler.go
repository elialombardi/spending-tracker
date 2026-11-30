package user

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

// UserHandler handles user HTTP requests
type UserHandler struct {
	userService  UserService
	authService  AuthService
	validator    *validator.Validate
	secondFactor SecondFactor
}

func (h *UserHandler) WithSecondFactor(secondFactor SecondFactor) *UserHandler {
	h.secondFactor = secondFactor
	return h
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService UserService, authService AuthService) *UserHandler {
	return &UserHandler{
		userService: userService,
		authService: authService,
		validator:   validator.New(),
	}
}

// Login handles POST /api/auth/login
func (h *UserHandler) Login(c fiber.Ctx) error {
	var req LoginRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate request
	if err := h.validator.Struct(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Authenticate user
	account, err := h.userService.Authenticate(req.Username, req.Password)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	if h.secondFactor != nil {
		if err := h.secondFactor.VerifyPasswordSecondFactor(c.Context(), account, req.Code); err != nil {
			return RespondSecondFactorError(c, err, fiber.StatusUnauthorized)
		}
	}

	// Generate token
	tokenResponse, err := h.authService.GenerateToken(account)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate token",
		})
	}

	return c.Status(http.StatusOK).JSON(tokenResponse)
}

// CreateUser handles POST /api/users
func (h *UserHandler) CreateUser(c fiber.Ctx) error {
	var req CreateUserRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	req.Username = strings.TrimSpace(req.Username)
	// Validate request
	if err := h.validator.Struct(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	user, err := h.userService.Create(&req)
	if err != nil {
		return respondManagementError(c, err)
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "User created successfully",
		"data":    user,
	})
}

// GetUser handles GET /api/users/:id
func (h *UserHandler) GetUser(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user ID",
		})
	}

	user, err := h.userService.GetByID(uint(id))
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data": user,
	})
}

// GetUserByUsername handles GET /api/users/username/:username
func (h *UserHandler) GetUserByUsername(c fiber.Ctx) error {
	username := c.Params("username")
	if username == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Username is required",
		})
	}

	user, err := h.userService.GetByUsername(username)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data": user,
	})
}

// GetAllUsers handles GET /api/users
func (h *UserHandler) GetAllUsers(c fiber.Ctx) error {
	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(c.Query("limit", "10"))
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

	users, total, err := h.userService.GetAll(page, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data": users,
		"meta": fiber.Map{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

// UpdateUser handles PUT /api/users/:id
func (h *UserHandler) UpdateUser(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user ID",
		})
	}

	var req UpdateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Username != "" {
		req.Username = strings.TrimSpace(req.Username)
		if req.Username == "" {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Username cannot be blank"})
		}
	}
	// Validate request
	if err := h.validator.Struct(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	actorID, _ := c.Locals(UserIDKey).(uint)
	user, err := h.userService.Update(actorID, uint(id), &req)
	if err != nil {
		return respondManagementError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "User updated successfully",
		"data":    user,
	})
}

// DeleteUser handles DELETE /api/users/:id
func (h *UserHandler) DeleteUser(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user ID",
		})
	}

	actorID, _ := c.Locals(UserIDKey).(uint)
	if err := h.userService.Delete(actorID, uint(id)); err != nil {
		return respondManagementError(c, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "User deleted successfully",
	})
}

func respondManagementError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, errSelfManagement), errors.Is(err, errAdminRequired):
		return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, errUserNotFound):
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, errUsernameTaken), errors.Is(err, errPasswordHash):
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	default:
		log.Printf("Manage users: %v", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Unable to update user accounts"})
	}
}
