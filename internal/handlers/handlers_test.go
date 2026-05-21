package handlers

import (
	"bytes"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// Тестируем самый простой сценарий: передачу пустого имени в POST /departments
func TestCreateDepartment_ValidationError(t *testing.T) {
	app := fiber.New()

	//Инициализируем хендлер. Передаем nil вместо реальной базы gorm.DB,
	h := NewDepartmentHandler(nil)

	app.Post("/api/v1/departments", h.Create)

	invalidJSON := []byte(`{"name": "   "}`)

	req := httptest.NewRequest("POST", "/api/v1/departments", bytes.NewReader(invalidJSON))
	req.Header.Set("Content-Type", "application/json")

	//Вызываем обработчик через встроенный метод тестирования Fiber (без поднятия сети)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("Не удалось выполнить тестовый запрос: %v", err)
	}

	//Проверяем, что сервер вернул статус 400 (Bad Request)
	expectedStatus := fiber.StatusBadRequest // 400
	if resp.StatusCode != expectedStatus {
		t.Errorf("Ожидался статус %d, но сервер вернул %d", expectedStatus, resp.StatusCode)
	}
}
