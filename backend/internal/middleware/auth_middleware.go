package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin" //HTTPリクエストやContextを管理する
	"github.com/google/uuid"

	"skyshare/internal/auth" //JWTの生成・検証を担当する
)

const UserIDContextKey = "userID"

// gin.HandlerFuncを返す
func AuthRequired(jwtManager *auth.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Authorizationヘッダーを取得
		authorization := c.GetHeader("Authorization")

		// Bearerトークンの形式を確認
		parts := strings.Fields(authorization)

		//Bearerトークンの形式が正しいか確認
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized", //unauthorized：401を返し、後続のHandlerを実行しない
			})
			return
		}

		tokenString := parts[1]

		// JWTを検証
		userID, err := jwtManager.ValidateAccessToken(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		// UserIDがUUIDとして有効か確認
		if _, err := uuid.Parse(userID); err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		// GinのContextにUser IDを保存
		c.Set(UserIDContextKey, userID)

		// 次のHandlerへ処理を渡す
		c.Next()
	}
}
