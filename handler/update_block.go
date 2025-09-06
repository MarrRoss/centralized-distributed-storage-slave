package handler

import (
	"fmt"
	"github.com/gofiber/fiber/v2"
	"os"
	"path/filepath"
)

type UpdateBlockHandler struct{}

func NewUpdateBlockHandler() *UpdateBlockHandler {
	return &UpdateBlockHandler{}
}

func (h *UpdateBlockHandler) Handle(ctx *fiber.Ctx) error {
	blockNumber := ctx.Query("block_id")
	filename := ctx.Query("name")
	fmt.Println(blockNumber)
	fmt.Println(filename)

	dirPath := filepath.Join("./storage", filename+"_blocks")
	blockFilePath := filepath.Join(dirPath, fmt.Sprintf("block_%s", blockNumber))

	if _, err := os.Stat(blockFilePath); os.IsNotExist(err) {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"status": "error", "detail": "block not found"})
	}

	file := ctx.Body()

	if err := os.MkdirAll(dirPath, os.ModePerm); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "detail": "failed to create directory"})
	}

	if err := os.WriteFile(blockFilePath, file, 0644); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "detail": "failed to save new block data"})
	}

	return ctx.JSON(fiber.Map{"status": "ok", "detail": "block successfully updated"})
}
