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

	"skyshare/internal/geo"
	"skyshare/internal/model"
	"skyshare/internal/repository"
	"skyshare/internal/sky"
	"skyshare/internal/storage"
	"skyshare/internal/weather"
)

const (
	MaxImageBytes     = 10 << 20 // 10MB
	maxCaptionLen     = 500
	uploadURLExpiry   = 10 * time.Minute
	DefaultPostsLimit = 20
	MaxPostsLimit     = 50
	capturedAtMaxAge  = 24 * time.Hour  // 撮影から投稿までの猶予
	capturedAtMaxSkew = 5 * time.Minute // 端末の時計のずれを許容する
	// 時間帯が終わってから投稿（アップロード）を終えるまでの猶予
	timeSlotPostGrace = 30 * time.Minute
	weatherTimeout    = 5 * time.Second
	// 地図に出す投稿の期間と件数
	mapPostsMaxAge = 7 * 24 * time.Hour
	maxMapPosts    = 200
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
	TimeZone   string // 端末のタイムゾーン（IANA名。空なら Asia/Tokyo）
	// 位置をほかの人にどこまで見せるか（private / approximate / exact。空なら private）
	LocationSharing string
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
	schedule *sky.Schedule  // nil なら時間帯を判定しない（投稿の時刻を制限しない）
	weather  weather.Client // nil なら天気を付けない
	blurrer  *geo.Blurrer   // nil なら approximate を受け付けない
	notifier PostNotifier   // nil なら知らせない
}

// PostNotifier は投稿が作られたことを知らせる（待たせない）
type PostNotifier interface {
	PostCreated(post *model.Post)
}

// PostServiceOption は PostService の任意の設定
type PostServiceOption func(*PostService)

// WithTimeSlots は時間帯の判定と投稿時刻の制限を有効にする
func WithTimeSlots(schedule *sky.Schedule) PostServiceOption {
	return func(s *PostService) { s.schedule = schedule }
}

// WithWeather は投稿に天気を付ける
func WithWeather(client weather.Client) PostServiceOption {
	return func(s *PostService) { s.weather = client }
}

// WithBlurrer は地図に出す位置をぼかせるようにする
func WithBlurrer(b *geo.Blurrer) PostServiceOption {
	return func(s *PostService) { s.blurrer = b }
}

// WithPostNotifier は投稿が作られたら知らせる
func WithPostNotifier(n PostNotifier) PostServiceOption {
	return func(s *PostService) { s.notifier = n }
}

func NewPostService(postRepo PostRepository, store storage.Storage, opts ...PostServiceOption) *PostService {
	s := &PostService{
		postRepo: postRepo,
		storage:  store,
		now:      time.Now,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// TimeSlotStatus は「今どの時間帯か」の判定結果（投稿画面の表示用）
type TimeSlotStatus struct {
	Current *sky.Window
	// 次の時間帯。昼・夜（ランダムな時刻）は始まるまで時刻を伏せる（NextStartKnown=false）
	Next           *sky.Window
	NextStartKnown bool
	Sunrise        *time.Time
	Sunset         *time.Time
}

// loadTimeZone は端末から送られたタイムゾーン名を読み込む（空なら日本時間）
func loadTimeZone(name string) (*time.Location, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = sky.DefaultTimeZone
	}
	// "Local" は サーバーのタイムゾーンになってしまうので受け付けない
	if name == "Local" || len(name) > 64 {
		return nil, "", fmt.Errorf("%w: invalid time_zone", ErrInvalidInput)
	}
	tz, err := time.LoadLocation(name)
	if err != nil {
		return nil, "", fmt.Errorf("%w: invalid time_zone", ErrInvalidInput)
	}
	return tz, name, nil
}

func validateLocation(lat, lng *float64) error {
	if (lat == nil) != (lng == nil) {
		return fmt.Errorf("%w: latitude and longitude must be set together", ErrInvalidInput)
	}
	if lat != nil && (*lat < -90 || *lat > 90 || *lng < -180 || *lng > 180) {
		return fmt.Errorf("%w: location is out of range", ErrInvalidInput)
	}
	return nil
}

func toSkyLocation(lat, lng *float64) *sky.Location {
	if lat == nil || lng == nil {
		return nil
	}
	return &sky.Location{Latitude: *lat, Longitude: *lng}
}

// CurrentTimeSlot は今の時間帯と次の時間帯を返す
func (s *PostService) CurrentTimeSlot(ctx context.Context, lat, lng *float64, timeZone string) (*TimeSlotStatus, error) {
	if err := validateLocation(lat, lng); err != nil {
		return nil, err
	}
	tz, _, err := loadTimeZone(timeZone)
	if err != nil {
		return nil, err
	}
	if s.schedule == nil {
		return nil, ErrTimeSlotsDisabled
	}

	res := sky.Resolve(s.now(), toSkyLocation(lat, lng), tz, s.schedule)
	status := &TimeSlotStatus{
		Current: res.Current,
		Next:    res.Next,
		Sunrise: res.Sunrise,
		Sunset:  res.Sunset,
	}
	if res.Next != nil {
		status.NextStartKnown = res.Next.IsSunBased()
	}
	return status, nil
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

	if err := validateLocation(input.Latitude, input.Longitude); err != nil {
		return nil, err
	}
	sharing, mapLat, mapLng, err := s.mapLocation(userID, input)
	if err != nil {
		return nil, err
	}
	tz, tzName, err := loadTimeZone(input.TimeZone)
	if err != nil {
		return nil, err
	}

	// 撮影時刻が時間帯の中か（早朝・夕方は日の出・日の入りの前後15分、昼・夜は通知から2時間）
	var slot sky.Resolution
	if s.schedule != nil {
		slot = sky.Resolve(input.CapturedAt, toSkyLocation(input.Latitude, input.Longitude), tz, s.schedule)
		if slot.Current == nil || now.After(slot.Current.End.Add(timeSlotPostGrace)) {
			return nil, ErrOutsideTimeSlot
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
		TimeZone:   tzName,

		LocationSharing: sharing,
		MapLatitude:     mapLat,
		MapLongitude:    mapLng,
	}
	if slot.Current != nil {
		post.TimeSlot = string(slot.Current.Slot)
		post.SlotDate = slot.Current.Date
		post.SunriseAt = slot.Sunrise
		post.SunsetAt = slot.Sunset
	}
	// 天気と空の色は同時に調べる（どちらも失敗したら付けないだけ）
	skyColor := make(chan string, 1)
	go func() { skyColor <- s.extractSkyColor(ctx, imageKey) }()
	post.Weather = s.fetchWeather(ctx, post)
	post.SkyColor = <-skyColor

	if err := s.postRepo.Create(ctx, post); err != nil {
		return nil, fmt.Errorf("could not create post: %w", err)
	}
	if s.notifier != nil {
		s.notifier.PostCreated(post)
	}

	return s.toView(ctx, post)
}

// mapLocation は公開範囲の設定から、地図に出す位置を決める
func (s *PostService) mapLocation(userID string, input CreatePostInput) (sharing string, lat, lng *float64, err error) {
	switch input.LocationSharing {
	case "", model.LocationPrivate:
		return model.LocationPrivate, nil, nil, nil
	case model.LocationApproximate, model.LocationExact:
	default:
		return "", nil, nil, fmt.Errorf("%w: location_sharing must be private, approximate or exact", ErrInvalidInput)
	}
	if input.Latitude == nil {
		return "", nil, nil, fmt.Errorf("%w: location_sharing needs a location", ErrInvalidInput)
	}
	outLat, outLng := *input.Latitude, *input.Longitude
	if input.LocationSharing == model.LocationApproximate {
		if s.blurrer == nil {
			return "", nil, nil, errors.New("location blurring is not configured")
		}
		outLat, outLng = s.blurrer.Blur(strings.ToLower(userID), outLat, outLng)
	}
	return input.LocationSharing, &outLat, &outLng, nil
}

// ListMapPosts は地図の範囲内にある、最近1週間の投稿を返す
func (s *PostService) ListMapPosts(ctx context.Context, b repository.MapBounds) ([]PostView, error) {
	if b.MinLat < -90 || b.MaxLat > 90 || b.MinLat > b.MaxLat ||
		b.MinLng < -180 || b.MinLng > 180 || b.MaxLng < -180 || b.MaxLng > 180 {
		return nil, fmt.Errorf("%w: map bounds are out of range", ErrInvalidInput)
	}
	posts, err := s.postRepo.ListOnMap(ctx, b, s.now().Add(-mapPostsMaxAge), maxMapPosts)
	if err != nil {
		return nil, fmt.Errorf("could not list map posts: %w", err)
	}
	views := make([]PostView, 0, len(posts))
	for _, post := range posts {
		view, err := s.toView(ctx, post)
		if err != nil {
			return nil, err
		}
		views = append(views, *view)
	}
	return views, nil
}

// fetchWeather は撮影地・撮影時刻の天気を取る。失敗しても投稿はできるようにする
func (s *PostService) fetchWeather(ctx context.Context, post *model.Post) *model.PostWeather {
	if s.weather == nil || !post.HasLocation() {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, weatherTimeout)
	defer cancel()

	w, err := s.weather.At(ctx, *post.Latitude, *post.Longitude, post.CapturedAt)
	if err != nil {
		log.Printf("could not get weather for a new post: %v", err)
		return nil
	}
	return &model.PostWeather{Code: w.Code, TemperatureC: w.TemperatureC, CloudCover: w.CloudCover}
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
