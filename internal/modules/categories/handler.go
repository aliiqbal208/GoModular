package categories

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/ArkjuniorK/gofiber-boilerplate/internal/common/errors"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/common/response"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/common/validator"
)

// Handler handles category HTTP requests
type Handler struct {
	service *Service
}

// NewHandler creates a new category handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers category routes
func (h *Handler) RegisterRoutes(router fiber.Router) {
	categories := router.Group("/categories")

	categories.Post("/", h.Create)
	categories.Get("/", h.List)
	categories.Get("/:id", h.GetByID)
	categories.Get("/:id/children", h.GetChildren)
	categories.Put("/:id", h.Update)
	categories.Delete("/:id", h.Delete)
}

// Create creates a new category
// @Summary Create a new category
// @Tags categories
// @Accept json
// @Produce json
// @Param category body CreateCategoryRequest true "Category data"
// @Success 201 {object} response.Response{data=CategoryResponse}
// @Router /categories [post]
func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateCategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, errors.BadRequest("invalid request body"))
	}

	if err := validator.Validate(req); err != nil {
		return response.ValidationError(c, validator.FormatValidationError(err))
	}

	category, err := h.service.Create(c.Context(), req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, category.ToResponse(), "Category created successfully")
}

// GetByID retrieves a category by ID
// @Summary Get category by ID
// @Tags categories
// @Produce json
// @Param id path string true "Category ID"
// @Success 200 {object} response.Response{data=CategoryResponse}
// @Router /categories/{id} [get]
func (h *Handler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, errors.BadRequest("invalid category ID"))
	}

	category, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, category.ToResponse(), "Category retrieved successfully")
}

// List retrieves categories
// @Summary List categories
// @Tags categories
// @Produce json
// @Param parent_id query string false "Parent category ID (empty for root categories)"
// @Param active_only query bool false "Show only active categories" default(false)
// @Success 200 {object} response.Response{data=[]CategoryResponse}
// @Router /categories [get]
func (h *Handler) List(c *fiber.Ctx) error {
	var parentID *uuid.UUID
	if parentIDStr := c.Query("parent_id"); parentIDStr != "" {
		id, err := uuid.Parse(parentIDStr)
		if err != nil {
			return response.Error(c, errors.BadRequest("invalid parent ID"))
		}
		parentID = &id
	}

	activeOnly := c.Query("active_only", "false") == "true"

	categories, err := h.service.List(c.Context(), parentID, activeOnly)
	if err != nil {
		return response.Error(c, err)
	}

	categoryResponses := make([]CategoryResponse, len(categories))
	for i, category := range categories {
		categoryResponses[i] = category.ToResponse()
	}

	return response.Success(c, categoryResponses, "Categories retrieved successfully")
}

// GetChildren retrieves child categories
// @Summary Get child categories
// @Tags categories
// @Produce json
// @Param id path string true "Parent Category ID"
// @Success 200 {object} response.Response{data=[]CategoryResponse}
// @Router /categories/{id}/children [get]
func (h *Handler) GetChildren(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, errors.BadRequest("invalid category ID"))
	}

	children, err := h.service.GetChildren(c.Context(), id)
	if err != nil {
		return response.Error(c, err)
	}

	childResponses := make([]CategoryResponse, len(children))
	for i, child := range children {
		childResponses[i] = child.ToResponse()
	}

	return response.Success(c, childResponses, "Child categories retrieved successfully")
}

// Update updates a category
// @Summary Update category
// @Tags categories
// @Accept json
// @Produce json
// @Param id path string true "Category ID"
// @Param category body UpdateCategoryRequest true "Category data"
// @Success 200 {object} response.Response{data=CategoryResponse}
// @Router /categories/{id} [put]
func (h *Handler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, errors.BadRequest("invalid category ID"))
	}

	var req UpdateCategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, errors.BadRequest("invalid request body"))
	}

	if err := validator.Validate(req); err != nil {
		return response.ValidationError(c, validator.FormatValidationError(err))
	}

	category, err := h.service.Update(c.Context(), id, req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, category.ToResponse(), "Category updated successfully")
}

// Delete deletes a category
// @Summary Delete category
// @Tags categories
// @Param id path string true "Category ID"
// @Success 200 {object} response.Response
// @Router /categories/{id} [delete]
func (h *Handler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, errors.BadRequest("invalid category ID"))
	}

	if err := h.service.Delete(c.Context(), id); err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, nil, "Category deleted successfully")
}
