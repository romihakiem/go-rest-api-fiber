package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"go-rest-api-fiber/middleware"
	"go-rest-api-fiber/models"
	"go-rest-api-fiber/utils"

	"gorm.io/gorm"
)

type ItemHandler struct {
	DB *gorm.DB
}

func NewItemHandler(db *gorm.DB) *ItemHandler {
	return &ItemHandler{DB: db}
}

type CreateItemRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	Status      string  `json:"status"`
}

// Pakai pointer di UpdateItemRequest supaya bisa membedakan
// "field tidak dikirim" vs "field dikirim dengan nilai kosong/nol".
type UpdateItemRequest struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	Category    *string  `json:"category"`
	Price       *float64 `json:"price"`
	Stock       *int     `json:"stock"`
	Status      *string  `json:"status"`
}

// Create - POST /api/items (protected)
func (h *ItemHandler) Create(c *fiber.Ctx) error {
	var req CreateItemRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "Invalid request body")
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return utils.Fail(c, fiber.StatusBadRequest, "Item name is required")
	}
	if req.Price < 0 || req.Stock < 0 {
		return utils.Fail(c, fiber.StatusBadRequest, "Price and stock cannot be negative")
	}
	if req.Category == "" {
		req.Category = "Umum"
	}

	status := models.StatusActive
	if req.Status == string(models.StatusInactive) {
		status = models.StatusInactive
	}

	item := models.Item{
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		Price:       req.Price,
		Stock:       req.Stock,
		Status:      status,
		OwnerID:     middleware.GetUserID(c),
	}

	if err := h.DB.Create(&item).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Failed to create item")
	}

	h.DB.Preload("Owner").First(&item, item.ID)
	return utils.Success(c, fiber.StatusCreated, "Item created successfully", item)
}

// List - GET /api/items (public, dengan filter & pagination)
func (h *ItemHandler) List(c *fiber.Ctx) error {
	var items []models.Item
	query := h.DB.Model(&models.Item{}).Preload("Owner")

	if category := c.Query("category"); category != "" {
		query = query.Where("category = ?", category)
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if search := c.Query("search"); search != "" {
		query = query.Where("name LIKE ?", "%"+search+"%")
	}

	// Logika pagination ada di utils.ParsePagination / utils.BuildPagination
	// supaya bisa dipakai ulang di handler list lain.
	page, limit, offset := utils.ParsePagination(c)

	var total int64
	query.Count(&total)

	if err := query.Offset(offset).Limit(limit).Order("id desc").Find(&items).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Failed to fetch items")
	}

	return utils.Success(c, fiber.StatusOK, "Items fetched successfully", fiber.Map{
		"items":      items,
		"pagination": utils.BuildPagination(page, limit, total),
	})
}

// Get - GET /api/items/:id (public)
func (h *ItemHandler) Get(c *fiber.Ctx) error {
	id := c.Params("id")

	var item models.Item
	if err := h.DB.Preload("Owner").First(&item, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Item not found")
	}

	return utils.Success(c, fiber.StatusOK, "Item fetched successfully", item)
}

// Update - PUT /api/items/:id (protected, hanya owner atau admin)
func (h *ItemHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")

	var item models.Item
	if err := h.DB.First(&item, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Item not found")
	}

	if middleware.GetRole(c) != "admin" && item.OwnerID != middleware.GetUserID(c) {
		return utils.Fail(c, fiber.StatusForbidden, "You are not allowed to update this item")
	}

	var req UpdateItemRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		item.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		item.Description = *req.Description
	}
	if req.Category != nil && *req.Category != "" {
		item.Category = *req.Category
	}
	if req.Price != nil {
		if *req.Price < 0 {
			return utils.Fail(c, fiber.StatusBadRequest, "Price cannot be negative")
		}
		item.Price = *req.Price
	}
	if req.Stock != nil {
		if *req.Stock < 0 {
			return utils.Fail(c, fiber.StatusBadRequest, "Stock cannot be negative")
		}
		item.Stock = *req.Stock
	}
	if req.Status != nil && (*req.Status == string(models.StatusActive) || *req.Status == string(models.StatusInactive)) {
		item.Status = models.Status(*req.Status)
	}

	if err := h.DB.Save(&item).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Failed to update item")
	}

	h.DB.Preload("Owner").First(&item, item.ID)
	return utils.Success(c, fiber.StatusOK, "Item updated successfully", item)
}

// Delete - DELETE /api/items/:id (protected, hanya owner atau admin)
func (h *ItemHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")

	var item models.Item
	if err := h.DB.First(&item, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Item not found")
	}

	if middleware.GetRole(c) != "admin" && item.OwnerID != middleware.GetUserID(c) {
		return utils.Fail(c, fiber.StatusForbidden, "You are not allowed to delete this item")
	}

	if err := h.DB.Delete(&item).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Failed to delete item")
	}

	return utils.Success(c, fiber.StatusOK, "Item deleted successfully", nil)
}
