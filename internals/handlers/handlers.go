package handlers

import (
	"strconv"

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

//expense

func (h *ExpenseHandler) CreateExpense(c fiber.Ctx) error {
	var expense []models.Expense

	if err := c.Bind().Body(&expense); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Bad request",
		})
	}

	if err := h.DB.Create(&expense).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create expense",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(expense)

}

func (h *ExpenseHandler) GetExpense(c fiber.Ctx) error {
	var expenses []models.Expense

	if err := h.DB.Find(&expenses).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get expenses",
		})
	}

	return c.JSON(expenses)
}

func (h *ExpenseHandler) GetExpenseByID(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid ID",
		})
	}

	var expense models.Expense

	result := h.DB.First(&expense, id)

	if result.Error != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Expense not found",
		})
	}
	return c.JSON(expense)

}

func (h *ExpenseHandler) GetSummary(c fiber.Ctx) error {
	var totalExpenses float64
	var categoryCount int64
	var expenseCount int64
	var lowestExpense float64
	var highestExpense float64

	h.DB.Model(&models.Expense{}).Select("SUM(amount)").Scan(&totalExpenses)
	h.DB.Model(&models.Category{}).Count(&categoryCount)
	h.DB.Model(&models.Expense{}).Count(&expenseCount)
	h.DB.Model(&models.Expense{}).Select("MIN(amount)").Scan(&lowestExpense)
	h.DB.Model(&models.Expense{}).Select("MAX(amount)").Scan(&highestExpense)

	return c.JSON(fiber.Map{
		"total_expenses":  totalExpenses,
		"category_count":  categoryCount,
		"expense_count":   expenseCount,
		"lowest_expense":  lowestExpense,
		"highest_expense": highestExpense,
	})
}

func (h *ExpenseHandler) GetExpensesByCategory(c fiber.Ctx) error {
	categoryID, err := strconv.Atoi(c.Params("category_id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid category ID",
		})
	}

	var expenses []models.Expense
	if err := h.DB.Where("category_id = ?", categoryID).Find(&expenses).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get expenses",
		})
	}

	return c.JSON(expenses)
}
