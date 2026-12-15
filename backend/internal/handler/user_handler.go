package handler

import (
	"context"
	"errors"
	"net/http" //HTTPステータスコードを利用する

	"github.com/gin-gonic/gin" //HTPサーバー・リクエスト処理
	"github.com/google/uuid"   //UUID形式を検証する

	"skyshare/internal/handler/dto"
	"skyshare/internal/middleware"
	"skyshare/internal/model"
	"skyshare/internal/service"
)

// UserServiceインターフェース
type UserService interface {
	CreateUser(ctx context.Context, user *model.User) error
	GetUser(ctx context.Context, id string) (*model.User, error)
	UpdateProfile(ctx context.Context, id string, input service.UpdateProfileInput) (*model.User, error)
}

// UserHandler構造体
type UserHandler struct {
	userService UserService
}

// UserHandlerを生成する
func NewUserHandler(userService UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

//ユーザー登録
/*
h：UserHandler自身を参照するためのレシーバ
c：GinのContext
*gin.Context：リクエストやレスポンスなどの情報を扱う
*/
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req dto.CreateUserRequest

	//JSONを解析する
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	user := &model.User{
		Username:    req.Username,
		DisplayName: req.DisplayName,
		Bio:         req.Bio,
		AvatarKey:   req.AvatarKey,
	}

	//Serviceにユーザー登録を依頼する
	err := h.userService.CreateUser(c.Request.Context(), user)
	//エラーの種類に応じてHTTPステータスコードを返す
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, service.ErrUsernameAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{
				"error": "username already exists",
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
		}
		return
	}

	c.JSON(http.StatusCreated, toUserResponse(user))
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")

	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid user ID",
		})
		return
	}

	user, err := h.userService.GetUser(c.Request.Context(), id)
	if err != nil {
		//エラーの種類に応じてHTTPステータスコードを返す
		switch {
		case errors.Is(err, service.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "user not found",
			})

		case errors.Is(err, service.ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
		}
		return
	}

	c.JSON(http.StatusOK, toUserResponse(user))
}

func toUserResponse(user *model.User) dto.UserResponse {
	return dto.UserResponse{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		Bio:         user.Bio,
		AvatarKey:   user.AvatarKey,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}
}

func (h *UserHandler) Me(c *gin.Context) {
	//ContextからユーザーIDを取得
	userID, exists := c.Get(middleware.UserIDContextKey) //c.GetでContextに保存された値を取得する
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{ //http.StatusUnauthorized：HTTP 401
			"error": "unauthorized",
		})
		return
	}

	//ユーザーIDの型を確認
	id, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	//Serviceを使ってユーザー情報を取得
	user, err := h.userService.GetUser(c.Request.Context(), id)

	//エラー処理
	if err != nil {
		switch {

		//ユーザーが存在しない
		case errors.Is(err, service.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "user not found",
			})

			//その他のエラー
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
		}
		return
	}

	//正常狩猟時のレスポンス
	c.JSON(http.StatusOK, toUserResponse(user))
}

// UpdateMe は PATCH /auth/me：ログイン中のユーザー自身のプロフィールを更新する
func (h *UserHandler) UpdateMe(c *gin.Context) {
	id, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	user, err := h.userService.UpdateProfile(c.Request.Context(), id, service.UpdateProfileInput{
		Username:    req.Username,
		DisplayName: req.DisplayName,
		Bio:         req.Bio,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, service.ErrUsernameAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{
				"error": "username already exists",
			})

		case errors.Is(err, service.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "user not found",
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
		}
		return
	}

	c.JSON(http.StatusOK, toUserResponse(user))
}
