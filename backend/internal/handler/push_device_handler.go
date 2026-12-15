package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"skyshare/internal/handler/dto"
	"skyshare/internal/service"
)

type PushDeviceService interface {
	Register(ctx context.Context, userID string, input service.RegisterPushDeviceInput) error
	Unregister(ctx context.Context, userID, token string) error
}

type PushDeviceHandler struct {
	service PushDeviceService
}

func NewPushDeviceHandler(s PushDeviceService) *PushDeviceHandler {
	return &PushDeviceHandler{service: s}
}

// PUT /devices/push-token：この端末に通知を送れるようにする（アプリを開くたびに呼んでよい）
func (h *PushDeviceHandler) Register(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req dto.RegisterPushTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	err := h.service.Register(c.Request.Context(), userID, service.RegisterPushDeviceInput{
		Token:     req.Token,
		Platform:  req.Platform,
		TimeZone:  req.TimeZone,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
	})
	if err != nil {
		writeNotificationError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /devices/push-token：ログアウトした端末に通知を送らないようにする
func (h *PushDeviceHandler) Unregister(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req dto.UnregisterPushTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if err := h.service.Unregister(c.Request.Context(), userID, req.Token); err != nil {
		writeNotificationError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
