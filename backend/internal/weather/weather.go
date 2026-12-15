// Package weather は撮影地・撮影時刻の天気を外部APIから取得する
package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Weather は投稿に付ける天気
type Weather struct {
	Code         int     // WMO天気コード（0:快晴 1:晴れ 2:一部曇り 3:曇り 45:霧 61:雨 71:雪 95:雷雨 など）
	TemperatureC float64 // 気温（℃）
	CloudCover   int     // 雲量（%）
}

// Client は天気を取得する
type Client interface {
	// At は緯度・経度・時刻の天気を返す（時刻は過去24時間〜現在）
	At(ctx context.Context, latitude, longitude float64, at time.Time) (*Weather, error)
}

// ErrNoData は指定時刻のデータが無いとき
var ErrNoData = errors.New("weather data is not available for the time")

// DefaultOpenMeteoBaseURL は Open-Meteo（APIキー不要。無料枠は非商用利用のみ）
const DefaultOpenMeteoBaseURL = "https://api.open-meteo.com"

// OpenMeteo は Open-Meteo の Forecast API を使う Client
type OpenMeteo struct {
	baseURL    string
	httpClient *http.Client
}

func NewOpenMeteo(baseURL string, httpClient *http.Client) *OpenMeteo {
	if baseURL == "" {
		baseURL = DefaultOpenMeteoBaseURL
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 5 * time.Second}
	}
	return &OpenMeteo{baseURL: strings.TrimRight(baseURL, "/"), httpClient: httpClient}
}

type openMeteoResponse struct {
	Hourly struct {
		Time        []int64    `json:"time"`
		WeatherCode []*float64 `json:"weather_code"`
		Temperature []*float64 `json:"temperature_2m"`
		CloudCover  []*float64 `json:"cloud_cover"`
	} `json:"hourly"`
}

func (c *OpenMeteo) At(ctx context.Context, latitude, longitude float64, at time.Time) (*Weather, error) {
	q := url.Values{}
	q.Set("latitude", strconv.FormatFloat(latitude, 'f', 4, 64))
	q.Set("longitude", strconv.FormatFloat(longitude, 'f', 4, 64))
	q.Set("hourly", "weather_code,temperature_2m,cloud_cover")
	q.Set("timeformat", "unixtime")
	q.Set("past_days", "1")
	q.Set("forecast_days", "1")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/v1/forecast?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("weather request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather API returned %d", resp.StatusCode)
	}

	var body openMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("invalid weather response: %w", err)
	}
	h := body.Hourly
	if len(h.WeatherCode) != len(h.Time) || len(h.Temperature) != len(h.Time) || len(h.CloudCover) != len(h.Time) {
		return nil, errors.New("invalid weather response: arrays differ in length")
	}

	// 撮影時刻にいちばん近い1時間ごとのデータを使う（30分以内）
	best := -1
	bestDiff := math.MaxFloat64
	for i, ts := range h.Time {
		if h.WeatherCode[i] == nil || h.Temperature[i] == nil || h.CloudCover[i] == nil {
			continue
		}
		diff := math.Abs(float64(at.Unix() - ts))
		if diff < bestDiff {
			best, bestDiff = i, diff
		}
	}
	if best < 0 || bestDiff > 30*60 {
		return nil, ErrNoData
	}

	return &Weather{
		Code:         int(*h.WeatherCode[best]),
		TemperatureC: math.Round(*h.Temperature[best]*10) / 10,
		CloudCover:   int(math.Round(*h.CloudCover[best])),
	}, nil
}
