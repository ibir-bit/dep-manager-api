package main

import (
	"log"

	"api/internal/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := "host=db user=myuser password=mypassword dbname=myappdb port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}
	log.Println("Успешное подключение к БД через GORM")

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Ошибка получения sql.DB: %v", err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("Ошибка установки диалекта goose: %v", err)
	}

	log.Println("🔄 Запуск миграций Goose...")
	if err := goose.Up(sqlDB, "/app/migrations"); err != nil {
		log.Fatalf("Ошибка выполнения миграций: %v", err)
	}
	log.Println("Миграции успешно применены!")

	app := fiber.New()
	routes.SetupRoutes(app, db)

	log.Println("⚡ Сервер запускается на порту :3000...")
	log.Fatal(app.Listen(":3000"))
}
