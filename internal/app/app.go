package app

import (
	"ieat-backend/internal/platform/postgres"
	"time"

	"ieat-backend/internal/config"

	"github.com/gofiber/fiber/v3"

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

	userUseCase := useruc.New(userrepo.New(db)) // repo → usecase
	v1.NewUserRoutes(server.Group("/v1"), userUseCase)

	return server.Listen(":8080")
}
