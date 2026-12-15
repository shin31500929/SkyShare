package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"skyshare/internal/model"
	"skyshare/internal/repository"
	"skyshare/internal/storage"
)

const (
	MaxImageBytes     = 10 << 20 // 10MB
	maxCaptionLen     = 500
	uploadURLExpiry   = 10 * time.Minute
	DefaultPostsLimit = 20
	MaxPostsLimit     = 50
	capturedAtMaxAge  = 24 * time.Hour  // 撮影から投稿までの猶予
	capturedAtMaxSkew = 5 * time.Minute // 端末の時計のずれを許容する
)

// アップロードできる画像の種類（Content-Type → 拡張子）
var imageExtensions = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
	"image/webp": "webp",
}

// UploadURL はクライアントに返す画像アップロード先
type UploadURL struct {
	ObjectKey string
	URL       string
	Method    string
	Headers   map[string]string
	ExpiresAt time.Time
}

// CreatePostInput は投稿作成の入力
type CreatePostInput struct {
	ImageKey   string
	Caption    string
	CapturedAt time.Time
	Latitude   *float64
	Longitude  *float64
}

// PostView は画面表示用の投稿（画像URL付き）
type PostView struct {
	Post     *model.Post
	ImageURL string
}

// PostPage は一覧の1ページ分
type PostPage struct {
	Posts      []PostView
	NextCursor string // 空なら続きなし
}

type PostService struct {
	postRepo PostRepository
	storage  storage.Storage
	now      func() time.Time
}

func NewPostService(postRepo PostRepository, store storage.Storage) *PostService {
	return &PostService{
		postRepo: postRepo,
		storage:  store,
		now:      time.Now,
	}
}

// CreateUploadURL は投稿画像をアップロードするための署名付きURLを発行する
func (s *PostService) CreateUploadURL(ctx context.Context, userID, contentType string, size int64) (*UploadURL, error) {
	contentType = strings.ToLower(strings.TrimSpace(contentType))
	ext, ok := imageExtensions[contentType]
	if !ok {
		return nil, fmt.Errorf("%w: content_type must be image/jpeg, image/png or image/webp", ErrInvalidInput)
	}
	if size <= 0 || size > MaxImageBytes {
		return nil, fmt.Errorf("%w: size_bytes must be between 1 and %d", ErrInvalidInput, MaxImageBytes)
	}
	if _, err := uuid.Parse(userID); err != nil {
		return nil, fmt.Errorf("%w: invalid user ID", ErrInvalidInput)
	}

	key := fmt.Sprintf("posts/%s/%s.%s", strings.ToLower(userID), uuid.NewString(), ext)
	upload, err := s.storage.PresignUpload(ctx, key, contentType, size, uploadURLExpiry)
	if err != nil {
		return nil, fmt.Errorf("could not create upload URL: %w", err)
	}

	return &UploadURL{
		ObjectKey: key,
		URL:       upload.URL,
		Method:    upload.Method,
		Headers:   upload.Headers,
		ExpiresAt: upload.ExpiresAt,
	}, nil
}

// CreatePost はアップロード済みの画像で投稿を作成する
func (s *PostService) CreatePost(ctx context.Context, userID string, input CreatePostInput) (*PostView, error) {
	imageKey := strings.TrimSpace(input.ImageKey)
	// 自分が発行したアップロードURLの画像しか使えない
	if !storage.ValidKey(imageKey) || !strings.HasPrefix(imageKey, "posts/"+strings.ToLower(userID)+"/") {
		return nil, fmt.Errorf("%w: invalid image_key", ErrInvalidInput)
	}

	caption := strings.TrimSpace(input.Caption)
	if utf8.RuneCountInString(caption) > maxCaptionLen {
		return nil, fmt.Errorf("%w: caption must be %d characters or less", ErrInvalidInput, maxCaptionLen)
	}

	now := s.now()
	if input.CapturedAt.IsZero() {
		return nil, fmt.Errorf("%w: captured_at is required", ErrInvalidInput)
	}
	if input.CapturedAt.After(now.Add(capturedAtMaxSkew)) {
		return nil, fmt.Errorf("%w: captured_at must not be in the future", ErrInvalidInput)
	}
	if input.CapturedAt.Before(now.Add(-capturedAtMaxAge)) {
		return nil, fmt.Errorf("%w: captured_at must be within the last 24 hours", ErrInvalidInput)
	}

	if (input.Latitude == nil) != (input.Longitude == nil) {
		return nil, fmt.Errorf("%w: latitude and longitude must be set together", ErrInvalidInput)
	}
	if input.Latitude != nil {
		if *input.Latitude < -90 || *input.Latitude > 90 || *input.Longitude < -180 || *input.Longitude > 180 {
			return nil, fmt.Errorf("%w: location is out of range", ErrInvalidInput)
		}
	}

	// 画像が実際にアップロードされているか確認する
	info, err := s.storage.Stat(ctx, imageKey)
	if err != nil {
		if errors.Is(err, storage.ErrObjectNotFound) {
			return nil, ErrImageNotUploaded
		}
		return nil, fmt.Errorf("could not check image: %w", err)
	}
	if info.Size > MaxImageBytes {
		return nil, fmt.Errorf("%w: image is too large", ErrInvalidInput)
	}

	post := &model.Post{
		UserID:     userID,
		ImageKey:   imageKey,
		Caption:    caption,
		CapturedAt: input.CapturedAt.UTC(),
		Latitude:   input.Latitude,
		Longitude:  input.Longitude,
	}
	if err := s.postRepo.Create(ctx, post); err != nil {
		return nil, fmt.Errorf("could not create post: %w", err)
	}

	return s.toView(ctx, post)
}

func (s *PostService) GetPost(ctx context.Context, id string) (*PostView, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid post ID", ErrInvalidInput)
	}
	post, err := s.postRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("could not get post: %w", err)
	}
	return s.toView(ctx, post)
}

// ListPosts は投稿を新しい順に返す。userID を指定するとそのユーザーの投稿だけ
func (s *PostService) ListPosts(ctx context.Context, userID, cursor string, limit int) (*PostPage, error) {
	if userID != "" {
		if _, err := uuid.Parse(userID); err != nil {
			return nil, fmt.Errorf("%w: invalid user ID", ErrInvalidInput)
		}
	}
	return s.list(ctx, repository.PostListFilter{UserID: userID}, cursor, limit)
}

// ListFeed は自分とフォロー中のユーザーの投稿を新しい順に返す（フォロー中タイムライン）
func (s *PostService) ListFeed(ctx context.Context, viewerID, cursor string, limit int) (*PostPage, error) {
	if _, err := uuid.Parse(viewerID); err != nil {
		return nil, fmt.Errorf("%w: invalid user ID", ErrInvalidInput)
	}
	return s.list(ctx, repository.PostListFilter{FeedOf: viewerID}, cursor, limit)
}

func (s *PostService) list(ctx context.Context, filter repository.PostListFilter, cursor string, limit int) (*PostPage, error) {
	if limit <= 0 {
		limit = DefaultPostsLimit
	}
	if limit > MaxPostsLimit {
		limit = MaxPostsLimit
	}

	filter.Limit = limit + 1 // 1件多く取って続きの有無を判定
	if cursor != "" {
		before, err := decodePostCursor(cursor)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid cursor", ErrInvalidInput)
		}
		filter.Before = before
	}

	posts, err := s.postRepo.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("could not list posts: %w", err)
	}

	page := &PostPage{Posts: make([]PostView, 0, limit)}
	if len(posts) > limit {
		posts = posts[:limit]
		last := posts[len(posts)-1]
		page.NextCursor = encodePostCursor(repository.PostCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	for _, post := range posts {
		view, err := s.toView(ctx, post)
		if err != nil {
			return nil, err
		}
		page.Posts = append(page.Posts, *view)
	}
	return page, nil
}

// DeletePost は本人の投稿を削除し、画像も削除する
func (s *PostService) DeletePost(ctx context.Context, userID, postID string) error {
	if _, err := uuid.Parse(postID); err != nil {
		return fmt.Errorf("%w: invalid post ID", ErrInvalidInput)
	}

	imageKey, deleted, err := s.postRepo.DeleteOwned(ctx, postID, userID)
	if err != nil {
		return fmt.Errorf("could not delete post: %w", err)
	}
	if !deleted {
		return ErrForbidden
	}

	// 画像の削除に失敗しても投稿の削除は成功扱いにする（孤立した画像は後で掃除できる）
	if err := s.storage.Delete(ctx, imageKey); err != nil {
		log.Printf("failed to delete image %q of post %s: %v", imageKey, postID, err)
	}
	return nil
}

func (s *PostService) toView(ctx context.Context, post *model.Post) (*PostView, error) {
	url, err := s.storage.URL(ctx, post.ImageKey)
	if err != nil {
		return nil, fmt.Errorf("could not build image URL: %w", err)
	}
	return &PostView{Post: post, ImageURL: url}, nil
}

// カーソルは「作成日時|ID」をURLセーフなBase64にしたもの
func encodePostCursor(c repository.PostCursor) string {
	raw := c.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + c.ID
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodePostCursor(s string) (*repository.PostCursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	createdAt, id, ok := strings.Cut(string(raw), "|")
	if !ok {
		return nil, errors.New("malformed cursor")
	}
	t, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return nil, err
	}
	if _, err := uuid.Parse(id); err != nil {
		return nil, err
	}
	return &repository.PostCursor{CreatedAt: t, ID: id}, nil
}
