package main

import (
	"log"

	"github.com/geoffowuor/go-expense/internals/handlers"
	"github.com/geoffowuor/go-expense/internals/models"
	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	//db config

	db, err := gorm.Open(sqlite.Open("expense.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	db.AutoMigrate(&models.Category{}, &models.Expense{})
	expenseHandler := handlers.NewExpenseHandler(db)

	app := fiber.New()

	app.Post("/api/categories", expenseHandler.CreateCategory)
	app.Get("/api/categories", expenseHandler.GetCategory)
	app.Post("/api/expenses", expenseHandler.CreateExpense)
	app.Get("/api/expenses", expenseHandler.GetExpense)
	app.Get("/api/expenses/summary", expenseHandler.GetSummary)

	app.Get("/api/expenses/:id", expenseHandler.GetExpenseByID)
	app.Get("/api/expenses/category/:category_id", expenseHandler.GetExpensesByCategory)

	log.Fatal(app.Listen(":3000"))

}
