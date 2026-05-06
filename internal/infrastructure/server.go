package infrastructure

import (
	"mgmp-server/utils"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
)

func Run() {
	app := fiber.New(
		fiber.Config{
			AppName:       "MGMP Server",
			ServerHeader:  "mgmp-server",
			CaseSensitive: true,
		},
	)

	db := InitDB()
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	app.Use(utils.RequestLogger())

	port := utils.GetEnv("APP_PORT", "8080")

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello World")
	})

	app.All("/health", healthcheck.New())

	utils.Log.Info().Str("port", port).Msg("Server is starting...")

	utils.Must(app.Listen(":"+port), "Server gagal memulai")
}
