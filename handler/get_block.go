package handler

import (
	"fmt"
	"github.com/gofiber/fiber/v2"
	"os"
	"path/filepath"
)

type GetBlockHandler struct{}

func NewGetBlockHandler() *GetBlockHandler {
	return &GetBlockHandler{}
}

func (h *GetBlockHandler) Handle(ctx *fiber.Ctx) error {
	filename := ctx.Query("filename")
	blockNumber := ctx.Query("block_number")

	dirPath := filepath.Join("./storage", filename+"_blocks")
	blockFilePath := filepath.Join(dirPath, fmt.Sprintf("block_%s", blockNumber))
	if _, err := os.Stat(blockFilePath); os.IsNotExist(err) {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"status": "error", "detail": "block not found"})
	}

	blockData, err := os.ReadFile(blockFilePath)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "detail": "failed to read block file"})
	}

	ctx.Set("Content-Disposition", fmt.Sprintf("attachment; filename=block_%s", blockNumber))

	return ctx.Status(fiber.StatusOK).Send(blockData)
}
