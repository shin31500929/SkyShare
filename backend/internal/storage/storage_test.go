package storage

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"
)

const (
	testUserID = "11111111-1111-1111-1111-111111111111"
	testKey    = "posts/" + testUserID + "/22222222-2222-2222-2222-222222222222.jpg"
)

func TestValidKey(t *testing.T) {
	valid := []string{testKey, strings.Replace(testKey, ".jpg", ".png", 1), strings.Replace(testKey, ".jpg", ".webp", 1)}
	for _, k := range valid {
		if !ValidKey(k) {
			t.Errorf("expected valid: %q", k)
		}
	}
	invalid := []string{
		"",
		"posts/../../etc/passwd",
		"posts/" + testUserID + "/../x.jpg",
		strings.Replace(testKey, ".jpg", ".gif", 1),
		"/" + testKey,
		testKey + "/x",
		strings.ToUpper(testKey),
	}
	for _, k := range invalid {
		if ValidKey(k) {
			t.Errorf("expected invalid: %q", k)
		}
	}
}

func TestContentTypeOfKey(t *testing.T) {
	if got := ContentTypeOfKey(testKey); got != "image/jpeg" {
		t.Fatalf("got %q", got)
	}
	if got := ContentTypeOfKey("a.webp"); got != "image/webp" {
		t.Fatalf("got %q", got)
	}
}

func TestLocalStorage_UploadFlow(t *testing.T) {
	store, err := NewLocalStorage(t.TempDir(), "http://localhost:8080/")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	data := []byte("fake-jpeg-bytes")

	up, err := store.PresignUpload(ctx, testKey, "image/jpeg", int64(len(data)), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if up.Method != "PUT" || up.Headers["Content-Type"] != "image/jpeg" {
		t.Fatalf("unexpected upload: %+v", up)
	}
	u, err := url.Parse(up.URL)
	if err != nil {
		t.Fatal(err)
	}
	if u.Path != LocalPathPrefix+testKey {
		t.Fatalf("unexpected path %q", u.Path)
	}

	// 署名と違うContent-Typeは拒否
	if _, err := store.VerifyUpload(testKey, u.Query(), "image/png"); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected signature error, got %v", err)
	}
	// 別のキーには使えない
	otherKey := strings.Replace(testKey, "22222222-2222", "33333333-3333", 1)
	if _, err := store.VerifyUpload(otherKey, u.Query(), "image/jpeg"); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected signature error, got %v", err)
	}

	size, err := store.VerifyUpload(testKey, u.Query(), "image/jpeg")
	if err != nil || size != int64(len(data)) {
		t.Fatalf("verify: size=%d err=%v", size, err)
	}

	// サイズが違う本文は保存しない
	if err := store.Write(testKey, bytes.NewReader(append(data, 'x')), size); !errors.Is(err, ErrUploadMismatch) {
		t.Fatalf("expected mismatch, got %v", err)
	}
	if _, err := store.Stat(ctx, testKey); !errors.Is(err, ErrObjectNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}

	if err := store.Write(testKey, bytes.NewReader(data), size); err != nil {
		t.Fatal(err)
	}
	info, err := store.Stat(ctx, testKey)
	if err != nil || info.Size != int64(len(data)) {
		t.Fatalf("stat: %+v %v", info, err)
	}

	imageURL, err := store.URL(ctx, testKey)
	if err != nil || imageURL != "http://localhost:8080"+LocalPathPrefix+testKey {
		t.Fatalf("url: %q %v", imageURL, err)
	}

	if err := store.Delete(ctx, testKey); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(ctx, testKey); err != nil {
		t.Fatalf("second delete should succeed: %v", err)
	}
}

func TestLocalStorage_ExpiredURL(t *testing.T) {
	store, err := NewLocalStorage(t.TempDir(), "http://localhost:8080")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	store.now = func() time.Time { return now }
	up, err := store.PresignUpload(context.Background(), testKey, "image/jpeg", 10, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(up.URL)

	store.now = func() time.Time { return now.Add(2 * time.Minute) }
	if _, err := store.VerifyUpload(testKey, u.Query(), "image/jpeg"); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected expired, got %v", err)
	}
}

func TestR2Storage_PresignUpload(t *testing.T) {
	store, err := NewR2Storage(R2Config{
		AccountID:       "account123",
		AccessKeyID:     "AKID",
		SecretAccessKey: "SECRET",
		Bucket:          "skyshare",
	})
	if err != nil {
		t.Fatal(err)
	}

	up, err := store.PresignUpload(context.Background(), testKey, "image/jpeg", 1234, 10*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(up.URL)
	if err != nil {
		t.Fatal(err)
	}
	if u.Host != "skyshare.account123.r2.cloudflarestorage.com" && u.Host != "account123.r2.cloudflarestorage.com" {
		t.Fatalf("unexpected host %q", u.Host)
	}
	q := u.Query()
	signed := q.Get("X-Amz-SignedHeaders")
	if !strings.Contains(signed, "content-length") || !strings.Contains(signed, "content-type") {
		t.Fatalf("content-length and content-type must be signed: %q", signed)
	}
	for k := range q {
		if strings.Contains(strings.ToLower(k), "checksum") {
			t.Fatalf("presigned URL must not require a checksum: %s", up.URL)
		}
	}
	if q.Get("X-Amz-Expires") != "600" {
		t.Fatalf("unexpected expiry %q", q.Get("X-Amz-Expires"))
	}
	if up.Method != "PUT" {
		t.Fatalf("unexpected method %q", up.Method)
	}

	// 公開URLが無ければ署名付きGET URL
	getURL, err := store.URL(context.Background(), testKey)
	if err != nil || !strings.Contains(getURL, "X-Amz-Signature=") {
		t.Fatalf("expected presigned GET URL, got %q %v", getURL, err)
	}
}

func TestR2Storage_PublicURL(t *testing.T) {
	store, err := NewR2Storage(R2Config{
		AccountID: "a", AccessKeyID: "b", SecretAccessKey: "c", Bucket: "d",
		PublicBaseURL: "https://images.example.com/",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.URL(context.Background(), testKey)
	if err != nil || got != "https://images.example.com/"+testKey {
		t.Fatalf("got %q %v", got, err)
	}

	if _, err := NewR2Storage(R2Config{AccountID: "a", AccessKeyID: "b", SecretAccessKey: "c", Bucket: "d", PublicBaseURL: "http://insecure"}); err == nil {
		t.Fatal("expected error for non-https public URL")
	}
}
