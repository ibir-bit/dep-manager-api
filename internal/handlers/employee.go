package handlers

import (
	"api/internal/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type EmployeeHandler struct {
	DB *gorm.DB
}

func NewEmployeeHandler(db *gorm.DB) *EmployeeHandler {
	return &EmployeeHandler{DB: db}
}

func (h *EmployeeHandler) CreateForDepartment(c *fiber.Ctx) error {
	depID := c.Params("id")

	var dep models.Department
	if err := h.DB.First(&dep, depID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Подразделение не найдено"})
	}

	emp := new(models.Employee)
	if err := c.BodyParser(emp); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Bad JSON"})
	}

	if err := validate.Struct(emp); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Поля full_name и position обязательны"})
	}

	emp.DepartmentID = dep.ID
	if err := h.DB.Create(&emp).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Ошибка БД"})
	}

	return c.Status(201).JSON(emp)
}
