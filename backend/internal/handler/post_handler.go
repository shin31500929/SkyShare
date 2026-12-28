package handler

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"skyshare/internal/handler/dto"
	"skyshare/internal/middleware"
	"skyshare/internal/model"
	"skyshare/internal/repository"
	"skyshare/internal/service"
	"skyshare/internal/sky"
)

type PostService interface {
	CreateUploadURL(ctx context.Context, userID, contentType string, size int64) (*service.UploadURL, error)
	CreatePost(ctx context.Context, userID string, input service.CreatePostInput) (*service.PostView, error)
	GetPost(ctx context.Context, id string) (*service.PostView, error)
	ListPosts(ctx context.Context, userID, cursor string, limit int) (*service.PostPage, error)
	ListFeed(ctx context.Context, viewerID, cursor string, limit int) (*service.PostPage, error)
	ListMapPosts(ctx context.Context, bounds repository.MapBounds) ([]service.PostView, error)
	DeletePost(ctx context.Context, userID, postID string) error
	ListSkyDays(ctx context.Context, userID, from, to string) ([]service.PostView, error)
	SetReaction(ctx context.Context, userID, postID, kind string, on bool) ([]model.ReactionSummary, error)
	ListReactions(ctx context.Context, viewerID string, postIDs []string) (map[string][]model.ReactionSummary, error)
	CurrentTimeSlot(ctx context.Context, lat, lng *float64, timeZone string) (*service.TimeSlotStatus, error)
}

type PostHandler struct {
	postService PostService
}

func NewPostHandler(postService PostService) *PostHandler {
	return &PostHandler{postService: postService}
}

// ログイン中のユーザーIDを取り出す（AuthRequiredの後で使う）
func currentUserID(c *gin.Context) (string, bool) {
	value, exists := c.Get(middleware.UserIDContextKey)
	if !exists {
		return "", false
	}
	id, ok := value.(string)
	return id, ok && id != ""
}

// POST /uploads/presigned-url
func (h *PostHandler) CreateUploadURL(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req dto.CreateUploadURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	upload, err := h.postService.CreateUploadURL(c.Request.Context(), userID, req.ContentType, req.SizeBytes)
	if err != nil {
		writePostError(c, err)
		return
	}

	c.JSON(http.StatusCreated, dto.UploadURLResponse{
		ObjectKey: upload.ObjectKey,
		UploadURL: upload.URL,
		Method:    upload.Method,
		Headers:   upload.Headers,
		ExpiresAt: upload.ExpiresAt,
	})
}

// POST /posts
func (h *PostHandler) CreatePost(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req dto.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	view, err := h.postService.CreatePost(c.Request.Context(), userID, service.CreatePostInput{
		ImageKey:   req.ImageKey,
		Caption:    req.Caption,
		CapturedAt: req.CapturedAt,
		Latitude:   req.Latitude,
		Longitude:  req.Longitude,
		TimeZone:   req.TimeZone,

		LocationSharing: req.LocationSharing,
	})
	if err != nil {
		writePostError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toPostResponse(view, userID))
}

// GET /posts/:id
func (h *PostHandler) GetPost(c *gin.Context) {
	userID, _ := currentUserID(c)

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post ID"})
		return
	}

	view, err := h.postService.GetPost(c.Request.Context(), id)
	if err != nil {
		writePostError(c, err)
		return
	}
	posts, err := h.postResponses(c, []service.PostView{*view}, userID)
	if err != nil {
		writePostError(c, err)
		return
	}
	c.JSON(http.StatusOK, posts[0])
}

// GET /posts（全員の新着）
// GET /posts?feed=following（自分とフォロー中のユーザーの新着）
func (h *PostHandler) ListPosts(c *gin.Context) {
	switch c.Query("feed") {
	case "", "all":
		h.list(c, "", false)
	case "following":
		h.list(c, "", true)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "feed must be all or following"})
	}
}

// GET /users/:id/posts
func (h *PostHandler) ListUserPosts(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}
	h.list(c, id, false)
}

// list は投稿一覧を返す。feed なら自分とフォロー中のユーザーの投稿だけ
func (h *PostHandler) list(c *gin.Context, authorID string, feed bool) {
	viewerID, _ := currentUserID(c)
	if feed && viewerID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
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

	var page *service.PostPage
	var err error
	if feed {
		page, err = h.postService.ListFeed(c.Request.Context(), viewerID, c.Query("cursor"), limit)
	} else {
		page, err = h.postService.ListPosts(c.Request.Context(), authorID, c.Query("cursor"), limit)
	}
	if err != nil {
		writePostError(c, err)
		return
	}

	posts, err := h.postResponses(c, page.Posts, viewerID)
	if err != nil {
		writePostError(c, err)
		return
	}
	res := dto.PostListResponse{Posts: posts}
	if page.NextCursor != "" {
		res.NextCursor = &page.NextCursor
	}
	c.JSON(http.StatusOK, res)
}

// DELETE /posts/:id
func (h *PostHandler) DeletePost(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post ID"})
		return
	}

	if err := h.postService.DeletePost(c.Request.Context(), userID, id); err != nil {
		writePostError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func writePostError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrOutsideTimeSlot):
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": "it is not a time slot for posting",
			"code":  "outside_time_slot",
		})
	case errors.Is(err, service.ErrTimeSlotsDisabled):
		c.JSON(http.StatusNotFound, gin.H{"error": "time slots are not enabled"})
	case errors.Is(err, service.ErrImageNotUploaded):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "image has not been uploaded"})
	case errors.Is(err, service.ErrImageKeyAlreadyUsed):
		c.JSON(http.StatusConflict, gin.H{"error": "image is already used by another post"})
	case errors.Is(err, service.ErrPostNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
	case errors.Is(err, service.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
	case errors.Is(err, service.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

func toPostResponse(view *service.PostView, viewerID string) dto.PostResponse {
	post := view.Post
	isMine := viewerID != "" && viewerID == post.UserID

	res := dto.PostResponse{
		ID:         post.ID,
		ImageURL:   view.ImageURL,
		Caption:    post.Caption,
		CapturedAt: post.CapturedAt,
		CreatedAt:  post.CreatedAt,
		Author: dto.PostAuthorResponse{
			ID:          post.Author.ID,
			Username:    post.Author.Username,
			DisplayName: post.Author.DisplayName,
			AvatarKey:   post.Author.AvatarKey,
		},
		IsMine:    isMine,
		SkyColor:  optionalString(post.SkyColor),
		Reactions: []dto.ReactionResponse{},
	}
	if isMine && post.HasLocation() {
		res.Location = &dto.LocationResponse{Latitude: *post.Latitude, Longitude: *post.Longitude}
	}
	if post.TimeSlot != "" {
		slot, date := post.TimeSlot, post.SlotDate
		res.TimeSlot, res.SlotDate = &slot, &date
	}
	if post.TimeZone != "" {
		tz := post.TimeZone
		res.TimeZone = &tz
	}
	if post.MapLatitude != nil && post.MapLongitude != nil {
		res.MapLocation = &dto.MapLocationResponse{
			Latitude:    *post.MapLatitude,
			Longitude:   *post.MapLongitude,
			Approximate: post.LocationSharing != model.LocationExact,
		}
	}
	res.SunriseAt, res.SunsetAt = post.SunriseAt, post.SunsetAt
	if !isMine {
		// 日の出・日の入りの秒まで分かると、撮影地を数百mまで絞り込めてしまう
		res.SunriseAt, res.SunsetAt = toMinute(post.SunriseAt), toMinute(post.SunsetAt)
	}
	if post.Weather != nil {
		res.Weather = &dto.WeatherResponse{
			Code:         post.Weather.Code,
			TemperatureC: post.Weather.TemperatureC,
			CloudCover:   post.Weather.CloudCover,
		}
	}
	return res
}

func toMinute(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	m := t.Truncate(time.Minute)
	return &m
}

// GET /map/posts?min_lat=..&max_lat=..&min_lng=..&max_lng=..
// 地図の範囲内にある最近1週間の投稿
func (h *PostHandler) ListMapPosts(c *gin.Context) {
	viewerID, _ := currentUserID(c)

	var bounds repository.MapBounds
	for name, dst := range map[string]*float64{
		"min_lat": &bounds.MinLat, "max_lat": &bounds.MaxLat,
		"min_lng": &bounds.MinLng, "max_lng": &bounds.MaxLng,
	} {
		v, err := optionalFloat(c.Query(name))
		if err != nil || v == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid " + name})
			return
		}
		*dst = *v
	}

	views, err := h.postService.ListMapPosts(c.Request.Context(), bounds)
	if err != nil {
		writePostError(c, err)
		return
	}
	posts, err := h.postResponses(c, views, viewerID)
	if err != nil {
		writePostError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.MapPostsResponse{Posts: posts})
}

// GET /time-slots/current?latitude=..&longitude=..&time_zone=Asia/Tokyo
// 今が投稿できる時間帯か、次はいつかを返す
func (h *PostHandler) CurrentTimeSlot(c *gin.Context) {
	lat, err := optionalFloat(c.Query("latitude"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid latitude"})
		return
	}
	lng, err := optionalFloat(c.Query("longitude"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid longitude"})
		return
	}

	status, err := h.postService.CurrentTimeSlot(c.Request.Context(), lat, lng, c.Query("time_zone"))
	if err != nil {
		writePostError(c, err)
		return
	}

	res := dto.TimeSlotStatusResponse{SunriseAt: status.Sunrise, SunsetAt: status.Sunset}
	if status.Current != nil {
		res.Current = toWindowResponse(status.Current, true)
	}
	if status.Next != nil {
		res.Next = toWindowResponse(status.Next, status.NextStartKnown)
	}
	c.JSON(http.StatusOK, res)
}

func toWindowResponse(w *sky.Window, revealTimes bool) *dto.TimeSlotWindowResponse {
	res := &dto.TimeSlotWindowResponse{Slot: string(w.Slot), Date: w.Date}
	if revealTimes {
		start, end := w.Start, w.End
		res.StartsAt, res.EndsAt = &start, &end
	}
	return res
}

func optionalFloat(v string) (*float64, error) {
	if v == "" {
		return nil, nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return nil, errors.New("invalid number")
	}
	return &f, nil
}
