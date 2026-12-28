// Package storage は投稿画像の保存先（Cloudflare R2 / ローカルディスク）を扱う。
// 画像本体はAPIサーバーを通さず、クライアントが署名付きURLへ直接アップロードする。
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"time"
)

var (
	ErrObjectNotFound = errors.New("object not found")
	ErrInvalidKey     = errors.New("invalid object key")
	ErrObjectTooLarge = errors.New("object is too large")
)

// PresignedUpload はクライアントが画像をアップロードするための情報
type PresignedUpload struct {
	URL       string
	Method    string
	Headers   map[string]string // アップロード時に必ず付けるヘッダー（署名に含まれる）
	ExpiresAt time.Time
}

// ObjectInfo はアップロード済みオブジェクトの情報
type ObjectInfo struct {
	Size int64
}

type Storage interface {
	// PresignUpload は key へのアップロード用URLを発行する。
	// contentType と size は署名に含まれ、異なる値ではアップロードできない。
	PresignUpload(ctx context.Context, key, contentType string, size int64, expires time.Duration) (*PresignedUpload, error)

	// Stat はオブジェクトの存在とサイズを返す（無ければ ErrObjectNotFound）
	Stat(ctx context.Context, key string) (*ObjectInfo, error)

	// Read は画像の中身を返す。maxBytes を超えるものは ErrObjectTooLarge
	Read(ctx context.Context, key string, maxBytes int64) ([]byte, error)

	// Delete はオブジェクトを削除する（無くてもエラーにしない）
	Delete(ctx context.Context, key string) error

	// URL は画像を表示するためのURLを返す
	URL(ctx context.Context, key string) (string, error)
}

// 投稿画像のキー：posts/{ユーザーID}/{ランダムUUID}.{拡張子}
var keyPattern = regexp.MustCompile(
	`^posts/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.(jpg|png|webp)$`,
)

// ValidKey はキーが投稿画像の形式か（パストラバーサル防止も兼ねる）
func ValidKey(key string) bool {
	return keyPattern.MatchString(key)
}

// 拡張子 → Content-Type
var contentTypes = map[string]string{
	"jpg":  "image/jpeg",
	"png":  "image/png",
	"webp": "image/webp",
}

func readLimited(r io.Reader, maxBytes int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("failed to read object: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, ErrObjectTooLarge
	}
	return data, nil
}

// ContentTypeOfKey はキーの拡張子からContent-Typeを返す
func ContentTypeOfKey(key string) string {
	for ext, ct := range contentTypes {
		if len(key) > len(ext)+1 && key[len(key)-len(ext)-1:] == "."+ext {
			return ct
		}
	}
	return "application/octet-stream"
}
