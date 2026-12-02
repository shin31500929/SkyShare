package auth

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5" //JWTの生成・署名・検証
)

var (
	ErrInvalidToken = errors.New("invalid access token") //ErrInvalidToken：不正なトークン
	ErrExpiredToken = errors.New("access token expired") //ErrExpiredToken：有効期限が切れたトークン
)

type Claims struct {
	jwt.RegisteredClaims
}

type JWTManager struct {
	secret    []byte        //JWTの署名に使用する秘密鍵
	issuer    string        //JWTの発行者
	audience  string        //JWTの対象者
	accessTTL time.Duration //アクセストークンの有効期限
}

func NewJWTManager(
	secret string,
	issuer string,
	audience string,
	accessTTL time.Duration,
) (*JWTManager, error) {
	if len(secret) < 32 { //秘密鍵が32バイト未満ならエラーを返す
		return nil, errors.New("JWT secret must be at least 32 bytes")
	}

	if strings.TrimSpace(issuer) == "" {
		return nil, errors.New("JWT issuer is required")
	}

	if strings.TrimSpace(audience) == "" {
		return nil, errors.New("JWT audience is required")
	}

	if audience == "" { //対象者が空文字ならエラーを返す
		return nil, errors.New("JWT audience is required")
	}

	if accessTTL <= 0 { //有効期間が0以下ならエラーを返す
		return nil, errors.New("access token TTL must be positive")
	}

	return &JWTManager{
		secret:    []byte(secret),
		issuer:    issuer,
		audience:  audience,
		accessTTL: accessTTL,
	}, nil
}

// GenerateAccessToken関数（JWTを生成する）
func (m *JWTManager) GenerateAccessToken(userID string) (string, error) {
	if strings.TrimSpace(userID) == "" {
		return "", errors.New("user ID is required")
	}

	now := time.Now()

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,                                 //JWTの発行者を設定
			Subject:   userID,                                   //JWTの対象となるユーザーIDを設定
			Audience:  jwt.ClaimStrings{m.audience},             //JWTの対象者を設定                                  //JWTの対象となるユーザーIDを設定
			IssuedAt:  jwt.NewNumericDate(now),                  //JWTを発行した時刻
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL)), //JWTの有効期限を設定
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims) //JWTを生成

	signedToken, err := token.SignedString(m.secret) //秘密鍵を使ってJWTに署名
	if err != nil {
		return "", fmt.Errorf("failed to sign access token: %w", err)
	}

	return signedToken, nil
}

func (m *JWTManager) ValidateAccessToken(tokenString string) (string, error) {
	claims := &Claims{}

	/*JWTの解析と検証を行う*/
	//正しいアルゴリズムであれば秘密鍵を返し、ライブラリが署名を検証する
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, ErrInvalidToken
			}
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{"HS256"}), //WithValidMethods：許可する署名アルゴリズムを制限
		jwt.WithIssuer(m.issuer),                //WithIssuer：発行者が正しいか確認
		jwt.WithAudience(m.audience),            //WithAudience：対象者が正しいか確認
		jwt.WithExpirationRequired(),            //WithWxpirationRequired：有効期限の設定を必須にする
		jwt.WithIssuedAt(),                      //WithIssuedAt；発行時刻の設定を必須にする（未来に設定されたJWTを拒否する）
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return "", ErrExpiredToken
		}
		return "", fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	if !token.Valid || claims.Subject == "" {
		return "", ErrInvalidToken
	}

	return claims.Subject, nil
}
