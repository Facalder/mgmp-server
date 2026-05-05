package infrastructure

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
)

func RunServer() {
	app := fiber.New(
		fiber.Config{
			AppName:       "MGMP Server",
			ServerHeader:  "mgmp-server",
			CaseSensitive: true,
		},
	)

	if err := app.Listen(":" + "8080"); err != nil {
		fmt.Print("Server failed to start")
	}
}
