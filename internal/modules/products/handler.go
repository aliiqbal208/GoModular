package products

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/ArkjuniorK/gofiber-boilerplate/internal/common/errors"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/common/response"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/common/validator"
)

// Handler handles product HTTP requests
type Handler struct {
	service *Service
}

// NewHandler creates a new product handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers product routes
func (h *Handler) RegisterRoutes(router fiber.Router) {
	products := router.Group("/products")

	products.Post("/", h.Create)
	products.Get("/", h.List)
	products.Get("/:id", h.GetByID)
	products.Put("/:id", h.Update)
	products.Delete("/:id", h.Delete)
	products.Patch("/:id/stock", h.UpdateStock)
}

// Create creates a new product
// @Summary Create a new product
// @Tags products
// @Accept json
// @Produce json
// @Param product body CreateProductRequest true "Product data"
// @Success 201 {object} response.Response{data=ProductResponse}
// @Router /products [post]
func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, errors.BadRequest("invalid request body"))
	}

	if err := validator.Validate(req); err != nil {
		return response.ValidationError(c, validator.FormatValidationError(err))
	}

	product, err := h.service.Create(c.Context(), &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, product, "Product created successfully")
}

// GetByID retrieves a product by ID
// @Summary Get product by ID
// @Tags products
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} response.Response{data=ProductResponse}
// @Router /products/{id} [get]
func (h *Handler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, errors.BadRequest("invalid product ID"))
	}

	product, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, product, "Product retrieved successfully")
}

// List retrieves products with pagination
// @Summary List products
// @Tags products
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param category_id query string false "Category ID filter"
// @Param active_only query bool false "Show only active products" default(false)
// @Success 200 {object} response.Response{data=[]ProductResponse}
// @Router /products [get]
func (h *Handler) List(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "10"))

	var categoryID *uuid.UUID
	if categoryIDStr := c.Query("category_id"); categoryIDStr != "" {
		id, err := uuid.Parse(categoryIDStr)
		if err != nil {
			return response.Error(c, errors.BadRequest("invalid category ID"))
		}
		categoryID = &id
	}

	products, total, err := h.service.List(c.Context(), page, pageSize, categoryID)
	if err != nil {
		return response.Error(c, err)
	}

	meta := response.Meta{
		Page:       page,
		PerPage:    pageSize,
		Total:      total,
		TotalPages: int((total + int64(pageSize) - 1) / int64(pageSize)),
	}

	return response.SuccessWithMeta(c, products, &meta, "Products retrieved successfully")
}

// Update updates a product
// @Summary Update product
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Param product body UpdateProductRequest true "Product data"
// @Success 200 {object} response.Response{data=ProductResponse}
// @Router /products/{id} [put]
func (h *Handler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, errors.BadRequest("invalid product ID"))
	}

	var req UpdateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, errors.BadRequest("invalid request body"))
	}

	if err := validator.Validate(req); err != nil {
		return response.ValidationError(c, validator.FormatValidationError(err))
	}

	product, err := h.service.Update(c.Context(), id, &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, product, "Product updated successfully")
}

// Delete deletes a product
// @Summary Delete product
// @Tags products
// @Param id path string true "Product ID"
// @Success 200 {object} response.Response
// @Router /products/{id} [delete]
func (h *Handler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, errors.BadRequest("invalid product ID"))
	}

	if err := h.service.Delete(c.Context(), id); err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, nil, "Product deleted successfully")
}

// UpdateStock updates product stock
// @Summary Update product stock
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Param stock body object{quantity int} true "Stock quantity to add/subtract"
// @Success 200 {object} response.Response
// @Router /products/{id}/stock [patch]
func (h *Handler) UpdateStock(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, errors.BadRequest("invalid product ID"))
	}

	var req UpdateStockDTO
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, errors.BadRequest("invalid request body"))
	}

	if err := validator.Validate(req); err != nil {
		return response.ValidationError(c, validator.FormatValidationError(err))
	}

	product, err := h.service.UpdateStock(c.Context(), id, &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, product, "Stock updated successfully")
}
