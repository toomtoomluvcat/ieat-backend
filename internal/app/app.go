package app

import (
	"time"

	"ieat-backend/internal/platform/postgres"
	"ieat-backend/internal/platform/session"

	"ieat-backend/internal/config"

	"github.com/gofiber/contrib/v3/swagger"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"ieat-backend/docs"
	v1 "ieat-backend/internal/controller/restapi/v1"
	salerepo "ieat-backend/internal/repo/persistent/sales"
	userrepo "ieat-backend/internal/repo/persistent/user"
	salesuc "ieat-backend/internal/usecase/sales"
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

	// ต้องอยู่ก่อน route ทั้งหมด เพื่อให้หน้าเว็บอ่านคำตอบ (รวมถึง 401) ได้
	server.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.FrontendURL},
		AllowHeaders:     []string{"Content-Type"},
		AllowCredentials: true, // ให้ส่ง cookie ข้าม origin ได้
	}))

	server.Use(swagger.New(swagger.Config{
		BasePath:    "/",
		FilePath:    "swagger.json", // ใช้เป็น URL ของ spec: /swagger.json
		FileContent: []byte(docs.SwaggerInfo.ReadDoc()),
		Path:        "swagger",
		Title:       "IEAT Backend API",
	}))

	userUseCase := useruc.New(userrepo.New(db)) // repo → usecase
	v1.NewUserRoutes(server.Group("/api/v1"), userUseCase)

	salesUseCase := salesuc.New(salerepo.New(db))
	v1.NewSaleRoutes(server.Group("api/v1"), salesUseCase)
	topMenusUseCase := salesuc.New(salerepo.New(db))
	v1.NewSaleRoutes(server.Group("api/v1"), topMenusUseCase)

	oauthCfg := &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.GoogleRedirectURL,
		Scopes:       []string{"openid", "email"},
		Endpoint:     google.Endpoint,
	}
	v1.NewAuthRoutes(server.Group("/v1"), oauthCfg, userUseCase, session.New(cfg.SessionSecret), cfg.FrontendURL)

	return server.Listen(":8080")
}
