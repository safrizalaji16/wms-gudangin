package main

import (
	"backend/internal/app"
	"log"
)

func main() {
	application := app.New()
	defer application.DB.Close()

	address := application.Config.Server.Host + ":" + application.Config.Server.Port
	if err := application.Fiber.Listen(address); err != nil {
		log.Fatal(err)
	}
}
