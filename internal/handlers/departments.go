package handlers

import (
	"strings"

	"api/internal/models"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

var validate = validator.New()

type DepartmentHandler struct {
	DB *gorm.DB
}

func NewDepartmentHandler(db *gorm.DB) *DepartmentHandler {
	return &DepartmentHandler{DB: db}
}

func (h *DepartmentHandler) Create(c *fiber.Ctx) error {
	dep := new(models.Department)
	if err := c.BodyParser(dep); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный формат JSON"})
	}

	dep.Name = strings.TrimSpace(dep.Name)
	if err := validate.Struct(dep); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Валидация не пройдена"})
	}

	// Уникальность названия ВНУТРИ одного родителя
	var count int64
	query := h.DB.Model(&models.Department{}).Where("name = ?", dep.Name)
	if dep.ParentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", dep.ParentID)
	}
	query.Count(&count)
	if count > 0 {
		return c.Status(400).JSON(fiber.Map{"error": "В этом подразделении уже есть дочерний отдел с таким названием"})
	}

	if err := h.DB.Create(&dep).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Ошибка сохранения"})
	}
	return c.Status(201).JSON(dep)
}

func (h *DepartmentHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	depth := c.QueryInt("depth", 1)
	if depth > 5 {
		depth = 5
	}
	includeEmployees := c.QueryBool("include_employees", true)

	query := h.DB.Model(&models.Department{})

	// Динамический Preload для вложенности
	currentPreload := "Children"
	for i := 1; i < depth; i++ {
		query = query.Preload(currentPreload)
		currentPreload += ".Children"
	}

	if includeEmployees {
		query = query.Preload("Employees", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		})
	}

	var dep models.Department
	if err := query.First(&dep, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Подразделение не найдено"})
	}

	return c.JSON(dep)
}

func (h *DepartmentHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var input struct {
		Name     *string `json:"name"`
		ParentID *uint   `json:"parent_id"`
	}
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Bad JSON"})
	}

	var dep models.Department
	if err := h.DB.First(&dep, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Не найдено"})
	}

	if input.ParentID != nil {
		// 1. Нельзя сделать родителем самого себя
		if *input.ParentID == dep.ID {
			return c.Status(400).JSON(fiber.Map{"error": "Нельзя сделать отдел родителем самого себя"})
		}
		// 2. Проверка на циклы (нельзя переместить внутрь своих детей)
		if h.isDescendant(dep.ID, *input.ParentID) {
			return c.Status(409).JSON(fiber.Map{"error": "Цикл в структуре: нельзя переместить отдел внутрь его дочернего отдела"})
		}
		dep.ParentID = input.ParentID
	}

	if input.Name != nil {
		dep.Name = strings.TrimSpace(*input.Name)
	}

	h.DB.Save(&dep)
	return c.JSON(dep)
}

// Рекурсивная проверка: является ли targetID потомком rootID
func (h *DepartmentHandler) isDescendant(rootID, targetID uint) bool {
	var childrenIDs []uint
	h.DB.Model(&models.Department{}).Where("parent_id = ?", rootID).Pluck("id", &childrenIDs)
	for _, id := range childrenIDs {
		if id == targetID || h.isDescendant(id, targetID) {
			return true
		}
	}
	return false
}

func (h *DepartmentHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	mode := c.Query("mode", "cascade")

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if mode == "reassign" {
			targetID := c.QueryInt("reassign_to_department_id", 0)
			if targetID == 0 {
				// Возвращаем стандартную ошибку для отката транзакции
				return gorm.ErrInvalidData
			}
			tx.Model(&models.Employee{}).Where("department_id = ?", id).Update("department_id", targetID)
		} else {
			tx.Where("department_id = ?", id).Delete(&models.Employee{})

			var children []models.Department
			tx.Where("parent_id = ?", id).Find(&children)
			for _, child := range children {
				tx.Where("parent_id = ?", child.ID).Delete(&models.Department{})
			}
			tx.Where("parent_id = ?", id).Delete(&models.Department{})
		}

		if err := tx.Delete(&models.Department{}, id).Error; err != nil {
			return err
		}
		return nil // Транзакция успешна
	})

	// Обработка результата транзакции на уровне HTTP
	if err != nil {
		if err == gorm.ErrInvalidData {
			return c.Status(400).JSON(fiber.Map{"error": "Нужен reassign_to_department_id"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Ошибка удаления"})
	}

	return c.SendStatus(204)
}
