package handler

import (
	"github.com/gofiber/fiber/v2"
	"os"
	"path/filepath"
)

type DeleteBlocksHandler struct{}

func NewDeleteBlocksHandler() *DeleteBlocksHandler {
	return &DeleteBlocksHandler{}
}

type DeleteFileRequest struct {
	Name string `json:"name" query:"name"`
}

func (h *DeleteBlocksHandler) Handle(ctx *fiber.Ctx) error {
	var request DeleteFileRequest
	if err := ctx.QueryParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "error", "detail": "failed to parse query parameters"})
	}

	dirPath := filepath.Join("./storage", request.Name+"_blocks")

	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok", "detail": "directory successfully deleted"})
	}

	if err := os.RemoveAll(dirPath); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "detail": "failed to delete directory"})
	}

	return ctx.JSON(fiber.Map{"status": "ok", "detail": "directory successfully deleted"})
}
