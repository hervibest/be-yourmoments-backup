package http

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/hervibest/be-yourmoments-backup/photo-svc/internal/delivery/http/middleware"
	"github.com/hervibest/be-yourmoments-backup/photo-svc/internal/helper"
	"github.com/hervibest/be-yourmoments-backup/photo-svc/internal/helper/logger"
	"github.com/hervibest/be-yourmoments-backup/photo-svc/internal/model"
	"github.com/hervibest/be-yourmoments-backup/photo-svc/internal/usecase"
	"github.com/oklog/ulid/v2"

	"github.com/gofiber/fiber/v2"
)

type PhotoController interface {
	GetBulkPhotoDetail(ctx *fiber.Ctx) error
	GetPhotoFile(ctx *fiber.Ctx) error
	DownloadOriginal(ctx *fiber.Ctx) error
}
type photoController struct {
	photoUseCase    usecase.PhotoUseCase
	customValidator helper.CustomValidator
	logs            *logger.Log
}

func NewPhotoController(photoUseCase usecase.PhotoUseCase, customValidator helper.CustomValidator, logs *logger.Log) PhotoController {
	return &photoController{photoUseCase: photoUseCase, customValidator: customValidator, logs: logs}
}

// TODO doesnt implemented
func (c *photoController) GetBulkPhotoDetail(ctx *fiber.Ctx) error {
	auth := middleware.GetUser(ctx)
	request := new(model.GetBulkPhotoDetailRequest)
	request.CreatorId = auth.CreatorId
	request.BulkPhotoId = ctx.Params("bulkPhotoId")

	if _, err := ulid.Parse(request.BulkPhotoId); err != nil {
		return fiber.NewError(http.StatusBadRequest, "The provided photo ID is not valid")
	}

	if validatonErrs := c.customValidator.ValidateUseCase(request); validatonErrs != nil {
		return helper.ErrValidationResponseJSON(ctx, validatonErrs)
	}

	response, err := c.photoUseCase.GetBulkPhotoDetail(ctx.Context(), request)
	if err != nil {
		return helper.ErrUseCaseResponseJSON(ctx, "Get all explore similar error : ", err, c.logs)
	}

	return ctx.Status(http.StatusOK).JSON(model.WebResponse[*model.GetBulkPhotoDetailResponse]{
		Success: true,
		Data:    response,
	})
}

// Public: serves watermarked previews only (exposed for CDN / <img src>).
func (c *photoController) GetPhotoFile(ctx *fiber.Ctx) error {
	fileKey := ctx.Query("fileKey")
	if !validFileKey(fileKey) {
		return fiber.NewError(http.StatusBadRequest, "Invalid file key")
	}

	object, err := c.photoUseCase.GetPhotoFile(ctx.Context(), fileKey)
	if err != nil {
		return helper.ErrUseCaseResponseJSON(ctx, "Get photo file error : ", err, c.logs)
	}

	// Optional: deteksi tipe file dari extensi
	contentType := "image/jpeg"
	if ext := filepath.Ext(fileKey); ext == ".png" {
		contentType = "image/png"
	}

	ctx.Set("Content-Type", contentType)
	ctx.Set("Cache-Control", "public, max-age=3600")
	return ctx.SendStream(object)
}

// Authenticated: returns a short-lived presigned URL for the original, owner or creator only.
func (c *photoController) DownloadOriginal(ctx *fiber.Ctx) error {
	photoID := ctx.Params("photoId")
	if _, err := ulid.Parse(photoID); err != nil {
		return fiber.NewError(http.StatusBadRequest, "The provided photo ID is not valid")
	}

	auth := middleware.GetUser(ctx)
	url, expiresAt, err := c.photoUseCase.GetOriginalDownloadURL(ctx.Context(), photoID, auth.UserId, auth.CreatorId)
	if err != nil {
		return helper.ErrUseCaseResponseJSON(ctx, "Download original photo error : ", err, c.logs)
	}

	ctx.Set("Cache-Control", "private, no-store")
	return ctx.Status(http.StatusOK).JSON(model.WebResponse[*model.PhotoDownloadResponse]{
		Success: true,
		Data:    &model.PhotoDownloadResponse{URL: url, ExpiresAt: expiresAt},
	})
}

func validFileKey(key string) bool {
	return key != "" && len(key) <= 1024 && !strings.Contains(key, "..") && !strings.HasPrefix(key, "/")
}
