package models

import (
	"gorm.io/gorm"
)

type Category struct {
	gorm.Model
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Expense struct {
	gorm.Model

	ID          uint    `json:"id"`
	Title       string  `json:"title"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
	CategoryID  uint    `json:"category_id"`
	Date        string  `json:"date"`
}
