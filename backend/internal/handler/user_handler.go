package handler

import (
	"errors"
	"net/http"//HTTPステータスコードを利用する

	"github.com/gin-gonic/gin"//HTPサーバー・リクエスト処理
	"github.com/google/uuid"//UUID形式を検証する
	"github.com/jackc/pgx/v5"//PostgreSQL関連のエラーを扱う

	"skyshare/internal/model"
	"skyshare/internal/repository"
	"skyshare/internal/service"
)

//UserHandler構造体
type UserHandler struct {
	userService *service.UserService
}

//UserHandlerを生成する
func NewUserHandler(userService *service.UserService) *UserHandler {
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
	var user model.User

	//JSONを解析する
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	//Serviceにユーザー登録を依頼する
	err := h.userService.CreateUser(c.Request.Context(), &user)
	if err != nil {
		//入力内容に問題がある場合のエラーを返す
		if errors.Is(err, service.ErrInvalidInput) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		//ユーザー名が重複している場合のエラーを返す
		if errors.Is(err, repository.ErrUsernameAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{
				"error": "username already exists",
			})
			return
		}

		//その他のエラーを返す
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}

	//ユーザー登録成功時のレスポンスを返す
	c.JSON(http.StatusCreated, user)
}

//GetUser関数

//Ginから呼び出されるHandler（ユーザーIDを使った情報取得を行う）
func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")//URLパラメータからユーザーIDを取得する

	// UUID形式の検証（IDがUUIDとして正しい形式か確認）
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid user ID",
		})
		return
	}

	//Serviceにユーザー情報の取得を依頼する
	user, err := h.userService.GetUser(c.Request.Context(), id)
	if err != nil {
		//ユーザーが存在しない場合
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "user not found",
			})
			return
		}

		//その他のエラー
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}

	c.JSON(http.StatusOK, user)
}
