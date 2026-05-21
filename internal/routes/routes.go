package routes

import (
	"api/internal/handlers"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB) {
	depHandler := handlers.NewDepartmentHandler(db)
	empHandler := handlers.NewEmployeeHandler(db)

	api := app.Group("/api/v1")
	depts := api.Group("/departments")

	depts.Post("/", depHandler.Create)
	depts.Get("/:id", depHandler.GetByID)
	depts.Patch("/:id", depHandler.Update)
	depts.Delete("/:id", depHandler.Delete)
	depts.Post("/:id/employees", empHandler.CreateForDepartment)
}
