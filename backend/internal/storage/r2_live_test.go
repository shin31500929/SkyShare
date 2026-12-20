package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

// TestR2Live は実際のR2バケットに接続して、アップロード → 確認 → 取得 → 削除 を試す。
// 通常のテストでは実行しない：R2_LIVE_TEST=1 go test ./internal/storage -run TestR2Live -count=1 -v
func TestR2Live(t *testing.T) {
	if os.Getenv("R2_LIVE_TEST") != "1" {
		t.Skip("set R2_LIVE_TEST=1 to test against the real bucket")
	}
	if err := godotenv.Load("../../.env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		// 詳細には .env の中身が含まれることがあるため出力しない
		t.Fatal("backend/.env could not be parsed")
	}
	env := func(name string) string { return strings.TrimSpace(os.Getenv(name)) }

	store, err := NewR2Storage(R2Config{
		AccountID:       env("R2_ACCOUNT_ID"),
		AccessKeyID:     env("R2_ACCESS_KEY_ID"),
		SecretAccessKey: env("R2_SECRET_ACCESS_KEY"),
		Bucket:          env("R2_BUCKET"),
		PublicBaseURL:   env("R2_PUBLIC_BASE_URL"),
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	key := "posts/" + uuid.NewString() + "/" + uuid.NewString() + ".jpg"
	body := []byte("skyshare r2 connection test")

	upload, err := store.PresignUpload(ctx, key, "image/jpeg", int64(len(body)), time.Minute)
	if err != nil {
		t.Fatalf("presign: %v", err)
	}
	// 途中で失敗してもテスト用オブジェクトを残さない
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := store.Delete(cleanupCtx, key); err != nil {
			t.Errorf("cleanup: %v", err)
		}
	})

	req, err := http.NewRequestWithContext(ctx, upload.Method, upload.URL, bytes.NewReader(body))
	if err != nil {
		t.Fatal("could not build the upload request")
	}
	for name, value := range upload.Headers {
		req.Header.Set(name, value)
	}
	doR2Request(t, "upload", req)

	info, err := store.Stat(ctx, key)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Size != int64(len(body)) {
		t.Fatalf("size = %d, want %d", info.Size, len(body))
	}

	imageURL, err := store.URL(ctx, key)
	if err != nil {
		t.Fatalf("url: %v", err)
	}
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		t.Fatal("could not build the download request")
	}
	if got := doR2Request(t, "download", req); !bytes.Equal(got, body) {
		t.Fatal("downloaded content differs from the upload")
	}

	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := store.Stat(ctx, key); !errors.Is(err, ErrObjectNotFound) {
		t.Fatalf("stat after delete: got %v, want ErrObjectNotFound", err)
	}
}

// doR2Request はリクエストを送り、2xx でなければ失敗にする（署名付きURLはログに出さない）
func doR2Request(t *testing.T, step string, req *http.Request) []byte {
	t.Helper()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s: could not reach %s", step, req.URL.Host)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		t.Fatalf("%s: could not read the response", step)
	}
	if resp.StatusCode/100 != 2 {
		t.Fatalf("%s: status %d", step, resp.StatusCode)
	}
	return data
}
