package app

import (
	"ieat-backend/internal/platform/postgres"
	"time"

	"ieat-backend/internal/config"

	"github.com/gofiber/contrib/v3/swagger"
	"github.com/gofiber/fiber/v3"

	"ieat-backend/docs"
	v1 "ieat-backend/internal/controller/restapi/v1"
	userrepo "ieat-backend/internal/repo/persistent/user"
	useruc "ieat-backend/internal/usecase/user"
)

func Run(cfg config.Config) error {
	db, err := postgres.New(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	server := fiber.New(fiber.Config{
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	})

	server.Use(swagger.New(swagger.Config{
		BasePath:    "/",
		FilePath:    "swagger.json", // ใช้เป็น URL ของ spec: /swagger.json
		FileContent: []byte(docs.SwaggerInfo.ReadDoc()),
		Path:        "swagger",
		Title:       "IEAT Backend API",
	}))

	userUseCase := useruc.New(userrepo.New(db)) // repo → usecase
	v1.NewUserRoutes(server.Group("/v1"), userUseCase)

	return server.Listen(":8080")
}
