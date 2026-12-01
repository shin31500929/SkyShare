package auth

import (
	"testing" //Goの単体テスト機能
	"time"    //時間や時間感覚を扱う

	"github.com/golang-jwt/jwt/v5"
)

// JWTを生成し、そのJWTを正常に検証できるか確認する
func TestJWTManagerGenerateAndValidate(t *testing.T) {

	//JWTを管理するための構造体を生成する
	manager, err := NewJWTManager(
		"01234567890123456789012345678901",
		"skyshare-api",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	//ユーザーIDを渡し、JWTを生成する
	token, err := manager.GenerateAccessToken("test-user-id")
	if err != nil {
		t.Fatal(err)
	}

	//JWTの検証
	userID, err := manager.ValidateAccessToken(token)
	if err != nil {
		t.Fatal(err)
	}

	//JWTから取り出したユーザーIDがm最初に渡した値と一致するか確認する
	if userID != "test-user-id" {
		t.Fatalf("expected test-user-id, got %s", userID)
	}
}

// 不正なJWTを拒否できるか確認する
func TestJWTManagerRejectsInvalidToken(t *testing.T) {

	//JWTManagerの生成
	manager, err := NewJWTManager(
		"01234567890123456789012345678901",
		"skyshare-api",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	//不正な文字列をわたしてJWTの検証を行う
	_, err = manager.ValidateAccessToken("invalid-token")
	if err == nil {
		t.Fatal("expected invalid token error")
	}
}

// 異なる秘密鍵で検証した場合、JWTが拒否されることを確認する
func TestJWTManagerRejectsWrongSecret(t *testing.T) {

	//秘密鍵Aを使用するJWTManager
	manager1, err := NewJWTManager(
		"01234567890123456789012345678901",
		"skyshare-api",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	//秘密鍵Bを使用するJWTManager
	manager2, err := NewJWTManager(
		"abcdefghijklmnopqrstuvwxyz123456",
		"skyshare-api",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	//manager1でJWTを生成
	token, err := manager1.GenerateAccessToken("test-user-id")
	if err != nil {
		t.Fatal(err)
	}

	//manager2でJWTを生成
	_, err = manager2.ValidateAccessToken(token)
	if err == nil {
		t.Fatal("expected token validation to fail")
	}
}

// 短すぎる秘密鍵を拒否できるか確認する
func TestJWTManagerRejectsShortSecret(t *testing.T) {

	//短い秘密鍵を指定する
	_, err := NewJWTManager(
		"short",
		"skyshare-api",
		"skyshare-api",
		15*time.Minute,
	)

	//短い秘密鍵を受け入れてしまった場合、テストを失敗させる
	if err == nil {
		t.Fatal("expected short secret to be rejected")
	}
}

func TestJWTManagerRejectsFutureIssuedAt(t *testing.T) {
	manager, err := NewJWTManager(
		"01234567890123456789012345678901",
		"skyshare-api",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	// 発行時刻を未来に設定したJWTを作成
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "skyshare-api",
			Subject:   "test-user-id",
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(manager.secret)
	if err != nil {
		t.Fatal(err)
	}

	// 未来の発行時刻を持つJWTが拒否されることを確認
	_, err = manager.ValidateAccessToken(signedToken)
	if err == nil {
		t.Fatal("expected future issued-at token to be rejected")
	}
}

func TestJWTManagerRejectsWrongAudience(t *testing.T) {
	manager, err := NewJWTManager(
		"01234567890123456789012345678901",
		"skyshare-api",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "skyshare-api",
			Subject:   "test-user-id",
			Audience:  jwt.ClaimStrings{"another-service"},
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(manager.secret)
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.ValidateAccessToken(signedToken)
	if err == nil {
		t.Fatal("expected wrong audience token to be rejected")
	}
}
