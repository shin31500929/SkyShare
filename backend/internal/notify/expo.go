// Package notify は時間帯の始まりにプッシュ通知を送る
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// DefaultExpoPushURL は Expo のプッシュ通知API
const DefaultExpoPushURL = "https://exp.host/--/api/v2/push/send"

// expoBatchSize は1回のリクエストで送れる通知の数
const expoBatchSize = 100

// Message は1台の端末に送る通知
type Message struct {
	To    string         `json:"to"`
	Title string         `json:"title"`
	Body  string         `json:"body"`
	Sound string         `json:"sound,omitempty"`
	Data  map[string]any `json:"data,omitempty"`
	// 通知の期限（秒）。時間帯が終わったら届けても意味がないので短くする
	TTL       int    `json:"ttl,omitempty"`
	Priority  string `json:"priority,omitempty"`
	ChannelID string `json:"channelId,omitempty"`
}

// Result は送信結果。InvalidTokens は今後送ってはいけないトークン（アプリが削除されたなど）
type Result struct {
	Sent          int
	Failed        int
	InvalidTokens []string
}

// Sender は通知を送る
type Sender interface {
	Send(ctx context.Context, messages []Message) (*Result, error)
}

// ExpoClient は Expo Push API で通知を送る
type ExpoClient struct {
	url         string
	accessToken string // Expoの「Enhanced push security」を有効にしたときだけ必要
	httpClient  *http.Client
}

func NewExpoClient(url, accessToken string, httpClient *http.Client) *ExpoClient {
	if url == "" {
		url = DefaultExpoPushURL
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &ExpoClient{url: url, accessToken: strings.TrimSpace(accessToken), httpClient: httpClient}
}

type expoTicket struct {
	Status  string `json:"status"`
	ID      string `json:"id"`
	Message string `json:"message"`
	Details struct {
		Error string `json:"error"`
	} `json:"details"`
}

type expoResponse struct {
	Data   []expoTicket `json:"data"`
	Errors []struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
}

func (c *ExpoClient) Send(ctx context.Context, messages []Message) (*Result, error) {
	res := &Result{}
	for start := 0; start < len(messages); start += expoBatchSize {
		end := min(start+expoBatchSize, len(messages))
		if err := c.sendBatch(ctx, messages[start:end], res); err != nil {
			return res, err
		}
	}
	return res, nil
}

func (c *ExpoClient) sendBatch(ctx context.Context, batch []Message, res *Result) error {
	body, err := json.Marshal(batch)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.accessToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		res.Failed += len(batch)
		return fmt.Errorf("expo push request failed: %w", err)
	}
	defer resp.Body.Close()

	var parsed expoResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		res.Failed += len(batch)
		return fmt.Errorf("invalid expo push response (%d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || len(parsed.Errors) > 0 {
		res.Failed += len(batch)
		msg := ""
		if len(parsed.Errors) > 0 {
			msg = parsed.Errors[0].Code + ": " + parsed.Errors[0].Message
		}
		return fmt.Errorf("expo push returned %d %s", resp.StatusCode, msg)
	}

	for i, ticket := range parsed.Data {
		if ticket.Status == "ok" {
			res.Sent++
			continue
		}
		res.Failed++
		if ticket.Details.Error == "DeviceNotRegistered" && i < len(batch) {
			res.InvalidTokens = append(res.InvalidTokens, batch[i].To)
		}
	}
	return nil
}
