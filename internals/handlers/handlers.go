package handlers

import (
	"github.com/geoffowuor/go-expense/internals/models"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type ExpenseHandler struct {
	DB *gorm.DB
}

func NewExpenseHandler(db *gorm.DB) *ExpenseHandler {
	return &ExpenseHandler{
		DB: db,
	}
}

func (h *ExpenseHandler) CreateCategory(c fiber.Ctx) error {
	var category models.Category
	if err := c.Bind().Body(&category); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Bad request",
		})

	}

	if err := h.DB.Create(&category).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"Error": "failed to create category",
		})
	}
	return c.Status(fiber.StatusCreated).JSON(category)

}

func (h *ExpenseHandler) GetCategory(c fiber.Ctx) error {
	var category []models.Category
	if err := h.DB.Find(&category).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"Error": "Failed to get category",
		})
	}

	return c.JSON(category)
}
