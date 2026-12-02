package auth

import (
	"crypto/rand"     //乱数生成
	"crypto/sha256"   //SHA-256によるハッシュ化
	"encoding/base64" //Bas64形式への変換
	"errors"          //エラーの生成
)

var ErrInvalidRefreshToken = errors.New("invalid refresh token")

// GenerateRefreshToken generates a cryptographically secure refresh token.
func GenerateRefreshToken() (string, error) {
	//RefreshTokenの生成
	randomBytes := make([]byte, 32) //32バイトの乱数

	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	//Base64 URL-safe変換
	return base64.RawURLEncoding.EncodeToString(randomBytes), nil
}

// RefreshTokenの検証とハッシュ化
func HashRefreshToken(rawToken string) ([]byte, error) {

	//入力されたトークンをデコードし、32バイトであることを確認
	decoded, err := base64.RawURLEncoding.DecodeString(rawToken)
	if err != nil || len(decoded) != 32 {
		return nil, ErrInvalidRefreshToken
	}

	//SHA-256でハッシュ化
	hash := sha256.Sum256(decoded)

	return hash[:], nil
}
