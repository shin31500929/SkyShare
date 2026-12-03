package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"skyshare/internal/domain"      //ドメイン層のエラーを参照
	"skyshare/internal/handler/dto" //APIレスポンス用のデータ構造
	"skyshare/internal/model"       //アプリケーション内部のユーザーモデル
	"skyshare/internal/service"     //サービス層の方やエラーを参照
)

// OAuth登録を完了するためのServiceインターフェース
type OAuthRegistrationCompleter interface {
	CompleteRegistration(
		ctx context.Context,
		rawToken string,
		username string,
	) (*model.User, error)
}

// 認証トークンを発行するためのインターフェース
type AuthTokenIssuer interface {
	IssueTokens(
		ctx context.Context, //処理の事項状況を管理
		userID string,
	) (*service.TokenPair, error)
}

// Handlerの構造体
type OAuthRegistrationHandler struct {
	registrationService OAuthRegistrationCompleter
	authService         AuthTokenIssuer
}

// コンストラクタ関数
func NewOAuthRegistrationHandler(
	registrationService OAuthRegistrationCompleter,
	authService AuthTokenIssuer,
) *OAuthRegistrationHandler {
	return &OAuthRegistrationHandler{
		registrationService: registrationService,
		authService:         authService,
	}
}

// リクエスト用構造体（FEから送られてくるJSONを受け取る）
type completeOAuthRegistrationRequest struct {
	RegistrationToken string `json:"registration_token"`
	Username          string `json:"username"`
}

// レスポンス用構造体（登録完了後にFEに返すJSONの形式）
type completeOAuthRegistrationResponse struct {
	User         dto.UserResponse `json:"user"`
	AccessToken  string           `json:"access_token"`
	RefreshToken string           `json:"refresh_token"`
}

// HTTPリクエストを受け取って処理するメソッド
func (h *OAuthRegistrationHandler) Complete(c *gin.Context) {
	//リクエストを受け取る
	var req completeOAuthRegistrationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// 登録セッションを使用してユーザーを作成する
	user, err := h.registrationService.CompleteRegistration(
		c.Request.Context(),
		req.RegistrationToken,
		req.Username,
	)
	if err != nil {
		switch {
		//400
		case errors.Is(err, service.ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid registration input",
			})

		//409
		case errors.Is(err, service.ErrUsernameAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{
				"error": "username already exists",
			})

		//401
		case errors.Is(err, domain.ErrOAuthRegistrationSessionNotFound),
			errors.Is(err, domain.ErrOAuthRegistrationSessionExpired),
			errors.Is(err, domain.ErrOAuthRegistrationSessionConsumed):
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired registration session",
			})

		//409
		case errors.Is(err, domain.ErrOAuthIdentityAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{
				"error": "OAuth identity already exists",
			})

		//500
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
		}
		return
	}

	// ユーザー作成後、既存のAuthServiceでトークンを発行する
	tokens, err := h.authService.IssueTokens(
		c.Request.Context(),
		user.ID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to issue authentication tokens",
		})
		return
	}

	// ユーザー情報と認証トークンを返す
	c.JSON(http.StatusCreated, completeOAuthRegistrationResponse{
		User:         toUserResponse(user),
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	})
}
