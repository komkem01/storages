package storage

import (
	"errors"
	"io"
	"net/http"
	"time"

	"storage/app/utils"
	"storage/app/utils/base"

	"github.com/gin-gonic/gin"
)

type UploadResponse struct {
	ID           string `json:"id"`
	ShortCode    string `json:"short_code"`
	PresignedURL string `json:"presigned_url"`
	ExpiresIn    int64  `json:"expires_in"`
}

func (c *Controller) Upload(ctx *gin.Context) {
	_, log := utils.LogSpanFromGin(ctx)

	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, c.svc.Val.MaxUploadBytes)

	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			base.JSON(ctx, http.StatusRequestEntityTooLarge, "file too large", nil, nil)
			return
		}
		base.BadRequest(ctx, "file is required", nil)
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		base.InternalServerError(ctx, "cannot open file", nil)
		return
	}
	defer file.Close()

	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		base.InternalServerError(ctx, "cannot read file", nil)
		return
	}
	contentType := SafeContentType(head[:n])

	storage, err := c.svc.Upload(ctx.Request.Context(), fileHeader.Filename, contentType, fileHeader.Size, file)
	if err != nil {
		log.Errf("storage.upload.error: %v", err)
		base.InternalServerError(ctx, "upload failed", nil)
		return
	}

	expiresIn := c.svc.Val.PresignExpireSeconds
	presignedURL, _, err := c.svc.Presign(ctx.Request.Context(), storage.ID, time.Duration(expiresIn)*time.Second)
	if err != nil {
		log.Errf("storage.upload.presign.error: %v", err)
		base.InternalServerError(ctx, "upload success but cannot create presign", nil)
		return
	}

	base.Success(ctx, UploadResponse{
		ID:           storage.ID.String(),
		ShortCode:    storage.ShortCode,
		PresignedURL: presignedURL,
		ExpiresIn:    expiresIn,
	})
}
