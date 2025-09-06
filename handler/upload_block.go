package handler

import (
	"fmt"
	"github.com/gofiber/fiber/v2"
	"os"
	"path/filepath"
)

type UploadBlocksHandler struct{}

func NewUploadBlocksHandler() *UploadBlocksHandler {
	return &UploadBlocksHandler{}
}

func (h *UploadBlocksHandler) Handle(ctx *fiber.Ctx) error {
	blockID := ctx.Query("block_id")
	fileName := ctx.Query("file_name")

	dirPath := filepath.Join("./storage", fileName+"_blocks")
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		err := os.MkdirAll(dirPath, os.ModePerm)
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(map[string]string{"status": "error", "detail": "failed to create directory"})
		}
	}

	blockData := ctx.Body()

	blockPath := filepath.Join(dirPath, fmt.Sprintf("block_%s", blockID))
	err := os.WriteFile(blockPath, blockData, os.ModePerm)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(map[string]string{"status": "error", "detail": "failed to write block"})
	}

	return ctx.JSON(map[string]string{"status": "ok", "detail": "block successfully received and saved"})
}
