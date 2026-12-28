package storage

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// LocalPathPrefix はローカル保存時に画像を配信・受け付けるAPIのパス
const LocalPathPrefix = "/uploads/local/"

var (
	ErrInvalidSignature = errors.New("invalid or expired upload signature")
	ErrUploadMismatch   = errors.New("uploaded content does not match the signed request")
)

// LocalStorage は開発用に画像をAPIサーバーのディスクへ保存する。
// R2の署名付きURLと同じ流れ（URLを発行 → クライアントがPUT）で試せるようにしている。
type LocalStorage struct {
	dir     string
	baseURL string // 例: http://localhost:8080
	secret  []byte
	now     func() time.Time
}

func NewLocalStorage(dir, baseURL string) (*LocalStorage, error) {
	if dir == "" {
		return nil, errors.New("local storage directory is required")
	}
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("invalid public base URL: %q", baseURL)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create local storage directory: %w", err)
	}

	// 署名用の鍵は起動ごとに生成する（URLの有効期限は短いので再起動で無効になっても問題ない）
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}

	return &LocalStorage{
		dir:     dir,
		baseURL: strings.TrimRight(baseURL, "/"),
		secret:  secret,
		now:     time.Now,
	}, nil
}

func (s *LocalStorage) path(key string) (string, error) {
	if !ValidKey(key) {
		return "", ErrInvalidKey
	}
	return filepath.Join(s.dir, filepath.FromSlash(key)), nil
}

func (s *LocalStorage) sign(key, contentType string, size, expires int64) string {
	mac := hmac.New(sha256.New, s.secret)
	fmt.Fprintf(mac, "%s\n%s\n%d\n%d", key, contentType, size, expires)
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *LocalStorage) PresignUpload(_ context.Context, key, contentType string, size int64, expires time.Duration) (*PresignedUpload, error) {
	if !ValidKey(key) {
		return nil, ErrInvalidKey
	}
	expiresAt := s.now().Add(expires)
	q := url.Values{}
	q.Set("size", strconv.FormatInt(size, 10))
	q.Set("expires", strconv.FormatInt(expiresAt.Unix(), 10))
	q.Set("signature", s.sign(key, contentType, size, expiresAt.Unix()))

	return &PresignedUpload{
		URL:       s.baseURL + LocalPathPrefix + key + "?" + q.Encode(),
		Method:    "PUT",
		Headers:   map[string]string{"Content-Type": contentType},
		ExpiresAt: expiresAt,
	}, nil
}

// VerifyUpload は PUT /uploads/local/* のクエリとContent-Typeを検証し、許可されたサイズを返す
func (s *LocalStorage) VerifyUpload(key string, query url.Values, contentType string) (int64, error) {
	if !ValidKey(key) {
		return 0, ErrInvalidKey
	}
	size, err := strconv.ParseInt(query.Get("size"), 10, 64)
	if err != nil || size <= 0 {
		return 0, ErrInvalidSignature
	}
	expires, err := strconv.ParseInt(query.Get("expires"), 10, 64)
	if err != nil || s.now().Unix() > expires {
		return 0, ErrInvalidSignature
	}
	want := s.sign(key, contentType, size, expires)
	if !hmac.Equal([]byte(want), []byte(query.Get("signature"))) {
		return 0, ErrInvalidSignature
	}
	return size, nil
}

// Write は署名で許可されたサイズちょうどの画像を保存する
func (s *LocalStorage) Write(key string, r io.Reader, size int64) error {
	p, err := s.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(p), ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // rename後は何もしない

	// 1バイト多く読めたらサイズ超過
	n, err := io.Copy(tmp, io.LimitReader(r, size+1))
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if n != size {
		return ErrUploadMismatch
	}
	return os.Rename(tmp.Name(), p)
}

// FilePath は配信用にファイルのパスを返す
func (s *LocalStorage) FilePath(key string) (string, error) {
	p, err := s.path(key)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(p); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", ErrObjectNotFound
		}
		return "", err
	}
	return p, nil
}

func (s *LocalStorage) Stat(_ context.Context, key string) (*ObjectInfo, error) {
	p, err := s.path(key)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(p)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, ErrObjectNotFound
		}
		return nil, err
	}
	return &ObjectInfo{Size: info.Size()}, nil
}

func (s *LocalStorage) Read(_ context.Context, key string, maxBytes int64) ([]byte, error) {
	p, err := s.FilePath(key)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readLimited(f, maxBytes)
}

func (s *LocalStorage) Delete(_ context.Context, key string) error {
	p, err := s.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func (s *LocalStorage) URL(_ context.Context, key string) (string, error) {
	if !ValidKey(key) {
		return "", ErrInvalidKey
	}
	return s.baseURL + LocalPathPrefix + key, nil
}
