package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"skyshare/internal/handler/dto"
	"skyshare/internal/model"
	"skyshare/internal/service"
)

type FollowService interface {
	Follow(ctx context.Context, viewerID, targetID string) (*model.UserProfile, error)
	Unfollow(ctx context.Context, viewerID, targetID string) (*model.UserProfile, error)
	GetProfile(ctx context.Context, viewerID, userID string) (*model.UserProfile, error)
	ListFollowers(ctx context.Context, viewerID, userID, cursor string, limit int) (*service.FollowPage, error)
	ListFollowing(ctx context.Context, viewerID, userID, cursor string, limit int) (*service.FollowPage, error)
	SearchUsers(ctx context.Context, viewerID, query string, limit int) ([]*model.UserSearchItem, error)
}

type FollowHandler struct {
	followService FollowService
}

func NewFollowHandler(followService FollowService) *FollowHandler {
	return &FollowHandler{followService: followService}
}

// GET /users/:id/profile
func (h *FollowHandler) GetProfile(c *gin.Context) {
	viewerID, _ := currentUserID(c)
	id, ok := userIDParam(c)
	if !ok {
		return
	}

	profile, err := h.followService.GetProfile(c.Request.Context(), viewerID, id)
	if err != nil {
		writeFollowError(c, err)
		return
	}
	c.JSON(http.StatusOK, toUserProfileResponse(profile, viewerID))
}

// PUT /users/:id/follow（フォロー済みでも 200）
func (h *FollowHandler) Follow(c *gin.Context) {
	h.changeFollow(c, h.followService.Follow)
}

// DELETE /users/:id/follow（フォローしていなくても 200）
func (h *FollowHandler) Unfollow(c *gin.Context) {
	h.changeFollow(c, h.followService.Unfollow)
}

func (h *FollowHandler) changeFollow(
	c *gin.Context,
	action func(ctx context.Context, viewerID, targetID string) (*model.UserProfile, error),
) {
	viewerID, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	id, ok := userIDParam(c)
	if !ok {
		return
	}

	profile, err := action(c.Request.Context(), viewerID, id)
	if err != nil {
		writeFollowError(c, err)
		return
	}
	c.JSON(http.StatusOK, toUserProfileResponse(profile, viewerID))
}

// GET /users/:id/followers
func (h *FollowHandler) ListFollowers(c *gin.Context) {
	h.list(c, h.followService.ListFollowers)
}

// GET /users/:id/following
func (h *FollowHandler) ListFollowing(c *gin.Context) {
	h.list(c, h.followService.ListFollowing)
}

func (h *FollowHandler) list(
	c *gin.Context,
	fetch func(ctx context.Context, viewerID, userID, cursor string, limit int) (*service.FollowPage, error),
) {
	viewerID, _ := currentUserID(c)
	id, ok := userIDParam(c)
	if !ok {
		return
	}

	limit := 0
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
			return
		}
		limit = n
	}

	page, err := fetch(c.Request.Context(), viewerID, id, c.Query("cursor"), limit)
	if err != nil {
		writeFollowError(c, err)
		return
	}

	res := dto.FollowListResponse{Users: make([]dto.FollowUserResponse, 0, len(page.Users))}
	for _, item := range page.Users {
		res.Users = append(res.Users, dto.FollowUserResponse{
			ID:          item.User.ID,
			Username:    item.User.Username,
			DisplayName: item.User.DisplayName,
			Bio:         item.User.Bio,
			AvatarKey:   item.User.AvatarKey,
			FollowedAt:  item.FollowedAt,
			IsMe:        sameUser(viewerID, item.User.ID),
			IsFollowing: item.IsFollowing,
		})
	}
	if page.NextCursor != "" {
		res.NextCursor = &page.NextCursor
	}
	c.JSON(http.StatusOK, res)
}

// GET /search/users?q=...&limit=20
func (h *FollowHandler) SearchUsers(c *gin.Context) {
	viewerID, _ := currentUserID(c)

	limit := 0
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
			return
		}
		limit = n
	}

	items, err := h.followService.SearchUsers(c.Request.Context(), viewerID, c.Query("q"), limit)
	if err != nil {
		writeFollowError(c, err)
		return
	}

	res := dto.UserSearchResponse{Users: make([]dto.UserSearchResultResponse, 0, len(items))}
	for _, item := range items {
		res.Users = append(res.Users, dto.UserSearchResultResponse{
			ID:           item.User.ID,
			Username:     item.User.Username,
			DisplayName:  item.User.DisplayName,
			Bio:          item.User.Bio,
			AvatarKey:    item.User.AvatarKey,
			IsMe:         sameUser(viewerID, item.User.ID),
			IsFollowing:  item.IsFollowing,
			IsFollowedBy: item.IsFollowedBy,
		})
	}
	c.JSON(http.StatusOK, res)
}

func userIDParam(c *gin.Context) (string, bool) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return "", false
	}
	return id, true
}

func sameUser(a, b string) bool {
	return a != "" && strings.EqualFold(a, b)
}

func writeFollowError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrCannotFollowSelf):
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot follow yourself"})
	case errors.Is(err, service.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

func toUserProfileResponse(p *model.UserProfile, viewerID string) dto.UserProfileResponse {
	return dto.UserProfileResponse{
		ID:             p.User.ID,
		Username:       p.User.Username,
		DisplayName:    p.User.DisplayName,
		Bio:            p.User.Bio,
		AvatarKey:      p.User.AvatarKey,
		CreatedAt:      p.User.CreatedAt,
		FollowerCount:  p.FollowerCount,
		FollowingCount: p.FollowingCount,
		IsMe:           sameUser(viewerID, p.User.ID),
		IsFollowing:    p.IsFollowing,
		IsFollowedBy:   p.IsFollowedBy,
	}
}
