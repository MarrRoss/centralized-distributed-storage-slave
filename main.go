package main

import (
	"DistributedLab3Client1/handler"
	"fmt"
	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	uploadBlocksHandler := handler.NewUploadBlocksHandler()
	getBlockHandler := handler.NewGetBlockHandler()
	updateBlockHandler := handler.NewUpdateBlockHandler()
	deleteBlocksHandler := handler.NewDeleteBlocksHandler()

	app.Post("/block", uploadBlocksHandler.Handle)
	app.Get("/block", getBlockHandler.Handle)
	app.Patch("/block", updateBlockHandler.Handle)
	app.Delete("/block", deleteBlocksHandler.Handle)

	err := app.Listen("127.0.0.1:3001")
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
