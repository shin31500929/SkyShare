package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"skyshare/internal/handler/dto"
	"skyshare/internal/model"
	"skyshare/internal/service"
)

type NotificationService interface {
	GetSettings(ctx context.Context, userID string) (model.NotificationSettings, error)
	UpdateSettings(ctx context.Context, userID string, input service.UpdateNotificationSettingsInput) (model.NotificationSettings, error)
}

type NotificationHandler struct {
	service NotificationService
}

func NewNotificationHandler(s NotificationService) *NotificationHandler {
	return &NotificationHandler{service: s}
}

// GET /settings/notifications
func (h *NotificationHandler) GetSettings(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	settings, err := h.service.GetSettings(c.Request.Context(), userID)
	if err != nil {
		writeNotificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, toNotificationSettingsResponse(settings))
}

// PATCH /settings/notifications
func (h *NotificationHandler) UpdateSettings(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req dto.UpdateNotificationSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	settings, err := h.service.UpdateSettings(c.Request.Context(), userID, service.UpdateNotificationSettingsInput{
		TimeSlots:  req.TimeSlots,
		Osusowake:  req.Osusowake,
		Memories:   req.Memories,
		QuietHours: req.QuietHours,
	})
	if err != nil {
		writeNotificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, toNotificationSettingsResponse(settings))
}

func toNotificationSettingsResponse(s model.NotificationSettings) dto.NotificationSettingsResponse {
	return dto.NotificationSettingsResponse{
		TimeSlots:  s.TimeSlots,
		Osusowake:  s.Osusowake,
		Memories:   s.Memories,
		QuietHours: s.QuietHours,
	}
}

func writeNotificationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
