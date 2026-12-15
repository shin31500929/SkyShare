package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"skyshare/internal/storage"
)

// LocalUploadHandler は STORAGE_DRIVER=local のとき、画像のアップロードと配信を受け持つ
// （R2の署名付きURLの代わり。開発用）
type LocalUploadHandler struct {
	store *storage.LocalStorage
}

func NewLocalUploadHandler(store *storage.LocalStorage) *LocalUploadHandler {
	return &LocalUploadHandler{store: store}
}

// PUT /uploads/local/*key
func (h *LocalUploadHandler) Upload(c *gin.Context) {
	key := strings.TrimPrefix(c.Param("key"), "/")

	size, err := h.store.VerifyUpload(key, c.Request.URL.Query(), c.GetHeader("Content-Type"))
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "invalid or expired upload URL"})
		return
	}
	if c.Request.ContentLength >= 0 && c.Request.ContentLength != size {
		c.JSON(http.StatusBadRequest, gin.H{"error": "content length does not match the upload URL"})
		return
	}

	body := http.MaxBytesReader(c.Writer, c.Request.Body, size)
	if err := h.store.Write(key, body, size); err != nil {
		var maxBytesErr *http.MaxBytesError
		switch {
		case errors.Is(err, storage.ErrUploadMismatch), errors.As(err, &maxBytesErr):
			c.JSON(http.StatusBadRequest, gin.H{"error": "content length does not match the upload URL"})
		default:
			log.Printf("local upload failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	c.Status(http.StatusOK)
}

// GET /uploads/local/*key
func (h *LocalUploadHandler) Serve(c *gin.Context) {
	key := strings.TrimPrefix(c.Param("key"), "/")

	path, err := h.store.FilePath(key)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.Header("Content-Type", storage.ContentTypeOfKey(key))
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	c.File(path)
}
