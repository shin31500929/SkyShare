package service

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"skyshare/internal/model"
)

// Expoのプッシュトークン（ExponentPushToken[xxxx] / ExpoPushToken[xxxx]）
var expoPushTokenPattern = regexp.MustCompile(`^Expo(nent)?PushToken\[[A-Za-z0-9_\-]{1,200}\]$`)

type PushDeviceRepository interface {
	Upsert(ctx context.Context, d *model.PushDevice) error
	DeleteForUser(ctx context.Context, userID, token string) error
}

// RegisterPushDeviceInput は端末の登録内容
type RegisterPushDeviceInput struct {
	Token     string
	Platform  string
	TimeZone  string
	Latitude  *float64
	Longitude *float64
}

type PushDeviceService struct {
	repo PushDeviceRepository
}

func NewPushDeviceService(repo PushDeviceRepository) *PushDeviceService {
	return &PushDeviceService{repo: repo}
}

// Register は通知を受け取る端末を登録・更新する。位置は小数2桁（約1km）に丸めて保存する
func (s *PushDeviceService) Register(ctx context.Context, userID string, input RegisterPushDeviceInput) error {
	if _, err := uuid.Parse(userID); err != nil {
		return fmt.Errorf("%w: invalid user ID", ErrInvalidInput)
	}
	token := strings.TrimSpace(input.Token)
	if !expoPushTokenPattern.MatchString(token) {
		return fmt.Errorf("%w: invalid push token", ErrInvalidInput)
	}
	platform := strings.ToLower(strings.TrimSpace(input.Platform))
	if platform != "ios" && platform != "android" {
		return fmt.Errorf("%w: platform must be ios or android", ErrInvalidInput)
	}
	if err := validateLocation(input.Latitude, input.Longitude); err != nil {
		return err
	}
	_, tzName, err := loadTimeZone(input.TimeZone)
	if err != nil {
		return err
	}

	device := &model.PushDevice{
		UserID:   userID,
		Token:    token,
		Platform: platform,
		TimeZone: tzName,
	}
	if input.Latitude != nil {
		lat, lng := round2(*input.Latitude), round2(*input.Longitude)
		device.Latitude, device.Longitude = &lat, &lng
	}
	if err := s.repo.Upsert(ctx, device); err != nil {
		return fmt.Errorf("could not register push device: %w", err)
	}
	return nil
}

// Unregister はログアウトした端末に通知を送らないようにする
func (s *PushDeviceService) Unregister(ctx context.Context, userID, token string) error {
	if _, err := uuid.Parse(userID); err != nil {
		return fmt.Errorf("%w: invalid user ID", ErrInvalidInput)
	}
	token = strings.TrimSpace(token)
	if !expoPushTokenPattern.MatchString(token) {
		return fmt.Errorf("%w: invalid push token", ErrInvalidInput)
	}
	if err := s.repo.DeleteForUser(ctx, userID, token); err != nil {
		return fmt.Errorf("could not unregister push device: %w", err)
	}
	return nil
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
