package users

import (
	"math"
	"strconv"

	"github.com/ArkjuniorK/gofiber-boilerplate/internal/common/response"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/common/validator"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// Handler handles HTTP requests for users
type Handler struct {
	service Service
}

// NewHandler creates a new user handler
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers user routes
func (h *Handler) RegisterRoutes(router fiber.Router) {
	users := router.Group("/users")

	users.Post("/", h.Create)
	users.Get("/", h.List)
	users.Get("/:id", h.GetByID)
	users.Put("/:id", h.Update)
	users.Delete("/:id", h.Delete)
	users.Post("/:id/change-password", h.ChangePassword)
}

// Create creates a new user
// @Summary Create a new user
// @Description Create a new user with the provided information
// @Tags users
// @Accept json
// @Produce json
// @Param user body CreateUserRequest true "User creation data"
// @Success 201 {object} response.Response{data=UserResponse}
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /users [post]
func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate request
	if err := validator.Validate(&req); err != nil {
		return response.ValidationError(c, validator.FormatValidationError(err))
	}

	user, err := h.service.Create(c.Context(), &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, user, "User created successfully")
}

// GetByID gets a user by ID
// @Summary Get user by ID
// @Description Get a user by their ID
// @Tags users
// @Produce json
// @Param id path string true "User ID" format(uuid)
// @Success 200 {object} response.Response{data=UserResponse}
// @Failure 404 {object} response.Response
// @Router /users/{id} [get]
func (h *Handler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	user, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, user, "User retrieved successfully")
}

// List lists users with pagination
// @Summary List users
// @Description Get a paginated list of users
// @Tags users
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(10)
// @Success 200 {object} response.Response{data=[]UserResponse,meta=response.Meta}
// @Router /users [get]
func (h *Handler) List(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "10"))

	users, total, err := h.service.List(c.Context(), page, perPage)
	if err != nil {
		return response.Error(c, err)
	}

	meta := &response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: int(math.Ceil(float64(total) / float64(perPage))),
	}

	return response.SuccessWithMeta(c, users, meta, "Users retrieved successfully")
}

// Update updates a user
// @Summary Update user
// @Description Update a user's information
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID" format(uuid)
// @Param user body UpdateUserRequest true "User update data"
// @Success 200 {object} response.Response{data=UserResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /users/{id} [put]
func (h *Handler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	var req UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate request
	if err := validator.Validate(&req); err != nil {
		return response.ValidationError(c, validator.FormatValidationError(err))
	}

	user, err := h.service.Update(c.Context(), id, &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, user, "User updated successfully")
}

// Delete deletes a user
// @Summary Delete user
// @Description Delete a user by their ID
// @Tags users
// @Param id path string true "User ID" format(uuid)
// @Success 204
// @Failure 404 {object} response.Response
// @Router /users/{id} [delete]
func (h *Handler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	if err := h.service.Delete(c.Context(), id); err != nil {
		return response.Error(c, err)
	}

	return response.NoContent(c)
}

// ChangePassword changes a user's password
// @Summary Change user password
// @Description Change a user's password
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID" format(uuid)
// @Param password body ChangePasswordRequest true "Password change data"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /users/{id}/change-password [post]
func (h *Handler) ChangePassword(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	var req ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate request
	if err := validator.Validate(&req); err != nil {
		return response.ValidationError(c, validator.FormatValidationError(err))
	}

	if err := h.service.ChangePassword(c.Context(), id, &req); err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, nil, "Password changed successfully")
}
