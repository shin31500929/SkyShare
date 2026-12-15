package handler

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"skyshare/internal/handler/dto"
	"skyshare/internal/oauth"
	"skyshare/internal/service"
)

type OAuthService interface {
	Login(
		ctx context.Context,
		provider string,
		credential oauth.Credential,
		displayName string,
	) (*service.LoginResult, error)
}

type OAuthHandler struct {
	oauthService OAuthService
}

func NewOAuthHandler(oauthService OAuthService) *OAuthHandler {
	return &OAuthHandler{oauthService: oauthService}
}

// POST /auth/oauth/:provider
// Google：{"id_token": "...", "nonce": "...(任意)", "display_name": "...(任意)"}
// X           ：{"code": "...", "code_verifier": "...", "redirect_uri": "..."}
func (h *OAuthHandler) Login(c *gin.Context) {
	var req dto.OAuthLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	result, err := h.oauthService.Login(
		c.Request.Context(),
		c.Param("provider"),
		oauth.Credential{
			IDToken:      req.IDToken,
			Nonce:        req.Nonce,
			Code:         req.Code,
			CodeVerifier: req.CodeVerifier,
			RedirectURI:  req.RedirectURI,
		},
		req.DisplayName,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUnsupportedProvider):
			c.JSON(http.StatusNotFound, gin.H{"error": "unsupported provider"})
		case errors.Is(err, oauth.ErrInvalidCredential):
			// 原因（期限切れ・aud不一致・nonce不一致・コード交換の拒否など）をサーバーログにだけ残す
			log.Printf("oauth login rejected (%s): %v", c.Param("provider"), err)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		case errors.Is(err, oauth.ErrProviderUnavailable):
			log.Printf("oauth login: %v", err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "identity provider unavailable"})
		default:
			log.Printf("oauth login: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, dto.LoginResponse{
		AccessToken:  result.Tokens.AccessToken,
		RefreshToken: result.Tokens.RefreshToken,
		User:         toUserResponse(result.User),
		IsNewUser:    result.IsNewUser,
	})
}
