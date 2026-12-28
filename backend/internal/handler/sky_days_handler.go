package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"skyshare/internal/handler/dto"
	"skyshare/internal/model"
	"skyshare/internal/service"
)

// GET /users/:id/sky-days?from=2026-12-01&to=2026-12-31
// 1日ごとの4枠（早朝・昼・夕方・夜）の空。投稿の無い日は含めない
func (h *PostHandler) ListSkyDays(c *gin.Context) {
	views, err := h.postService.ListSkyDays(c.Request.Context(), c.Param("id"), c.Query("from"), c.Query("to"))
	if err != nil {
		writePostError(c, err)
		return
	}
	res := dto.SkyDaysResponse{Days: []dto.SkyDayResponse{}}
	for _, v := range views {
		if n := len(res.Days); n == 0 || res.Days[n-1].Date != v.Post.SlotDate {
			res.Days = append(res.Days, dto.SkyDayResponse{Date: v.Post.SlotDate})
		}
		day := &res.Days[len(res.Days)-1]
		day.Slots = append(day.Slots, dto.SkySlotResponse{
			Slot:     v.Post.TimeSlot,
			PostID:   v.Post.ID,
			ImageURL: v.ImageURL,
			Color:    optionalString(v.Post.SkyColor),
		})
	}
	c.JSON(http.StatusOK, res)
}

// PUT /posts/:id/reactions/:kind
func (h *PostHandler) AddReaction(c *gin.Context) { h.setReaction(c, true) }

// DELETE /posts/:id/reactions/:kind
func (h *PostHandler) RemoveReaction(c *gin.Context) { h.setReaction(c, false) }

func (h *PostHandler) setReaction(c *gin.Context, on bool) {
	userID, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post ID"})
		return
	}
	reactions, err := h.postService.SetReaction(c.Request.Context(), userID, id.String(), strings.ToLower(c.Param("kind")), on)
	if err != nil {
		writePostError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ReactionsResponse{Reactions: toReactionResponses(reactions)})
}

// postResponses は投稿をリアクション付きのレスポンスにする
func (h *PostHandler) postResponses(c *gin.Context, views []service.PostView, viewerID string) ([]dto.PostResponse, error) {
	ids := make([]string, len(views))
	for i, v := range views {
		ids[i] = v.Post.ID
	}
	reactions, err := h.postService.ListReactions(c.Request.Context(), viewerID, ids)
	if err != nil {
		return nil, err
	}
	res := make([]dto.PostResponse, len(views))
	for i := range views {
		res[i] = toPostResponse(&views[i], viewerID)
		res[i].Reactions = toReactionResponses(reactions[views[i].Post.ID])
	}
	return res, nil
}

// toReactionResponses は決まった順番に並べる（読み込むたびに順番が変わらないように）
func toReactionResponses(reactions []model.ReactionSummary) []dto.ReactionResponse {
	res := []dto.ReactionResponse{}
	for _, kind := range model.ReactionKinds {
		for _, r := range reactions {
			if r.Kind == kind {
				res = append(res, dto.ReactionResponse{Kind: kind, Count: r.Count, Reacted: r.Reacted})
			}
		}
	}
	return res
}

func optionalString(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}
