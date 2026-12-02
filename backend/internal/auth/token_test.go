package auth

import (
	"bytes"   //バイト列を比較する
	"testing" //Goのテスト機能を提供する
)

// RefreshTokenが正しく生成されるかを確認するテスト
func TestGenerateRefreshToken(t *testing.T) {
	//GenerateRefreshToken()でトークンを生成
	token1, err := GenerateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}

	token2, err := GenerateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}

	if token1 == token2 { //token1とtoken2が同じ場合、テスト失敗
		t.Fatal("refresh tokens must be unique")
	}

	//生成したトークンをハッシュ化
	hash, err := HashRefreshToken(token1)
	if err != nil {
		t.Fatal(err)
	}

	//ハッシュの長さを確認
	if len(hash) != 32 {
		t.Fatalf("expected 32-byte hash, got %d", len(hash))
	}
}

// 同じTokenをハッシュ化した場合、同じハッシュ値になるかを確認するテスト
func TestHashRefreshToken(t *testing.T) {
	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}

	hash1, err := HashRefreshToken(token)
	if err != nil {
		t.Fatal(err)
	}

	hash2, err := HashRefreshToken(token)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(hash1, hash2) {
		t.Fatal("same token must produce the same hash")
	}
}

// 不正なRefreshTokenを渡したとき、正しくエラーになるかを確認するテスト
func TestHashRefreshTokenRejectsInvalidInput(t *testing.T) {
	_, err := HashRefreshToken("invalid-token") //不正なトークンを渡す

	if err == nil {
		t.Fatal("expected invalid refresh token error")
	}
}
