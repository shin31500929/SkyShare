package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	XTokenURL = "https://api.x.com/2/oauth2/token"
	XUserURL  = "https://api.x.com/2/users/me"

	maxXResponseBytes = 1 << 20
)

// XProvider はX（旧Twitter）のOAuth 2.0（Authorization Code + PKCE）でログインするプロバイダー。
// XはIDトークンを発行しないため、サーバー側で認可コードを交換し、
// 自アプリのクライアントIDに紐づくアクセストークンでユーザー情報を取得する。
type XProvider struct {
	clientID     string
	clientSecret string // Confidential clientの場合のみ
	tokenURL     string
	userURL      string
	httpClient   *http.Client
}

func NewXProvider(clientID, clientSecret string, httpClient *http.Client) (*XProvider, error) {
	if strings.TrimSpace(clientID) == "" {
		return nil, errors.New("x: client ID is required")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}

	return &XProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		tokenURL:     XTokenURL,
		userURL:      XUserURL,
		httpClient:   httpClient,
	}, nil
}

func (p *XProvider) Name() string {
	return ProviderX
}

func (p *XProvider) Authenticate(ctx context.Context, credential Credential) (*Identity, error) {
	if credential.Code == "" || credential.CodeVerifier == "" || credential.RedirectURI == "" {
		return nil, fmt.Errorf("%w: code, code_verifier and redirect_uri are required", ErrInvalidCredential)
	}

	accessToken, err := p.exchangeCode(ctx, credential)
	if err != nil {
		return nil, err
	}

	return p.fetchUser(ctx, accessToken)
}

func (p *XProvider) exchangeCode(ctx context.Context, credential Credential) (string, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {credential.Code},
		"redirect_uri":  {credential.RedirectURI},
		"code_verifier": {credential.CodeVerifier},
		"client_id":     {p.clientID},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrProviderUnavailable, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if p.clientSecret != "" {
		req.SetBasicAuth(url.QueryEscape(p.clientID), url.QueryEscape(p.clientSecret))
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrProviderUnavailable, err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode >= 500:
		return "", fmt.Errorf("%w: token endpoint returned %d", ErrProviderUnavailable, resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		// 不正・使用済み・期限切れの認可コード、redirect_uri不一致、クライアント認証の失敗など
		// Xが返す error / error_description（トークンは含まれない）を原因の調査用に残す
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf("%w: token exchange rejected (%d): %s", ErrInvalidCredential, resp.StatusCode, strings.TrimSpace(string(detail)))
	}

	var body struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxXResponseBytes)).Decode(&body); err != nil {
		return "", fmt.Errorf("%w: invalid token response: %v", ErrProviderUnavailable, err)
	}
	if body.AccessToken == "" {
		return "", fmt.Errorf("%w: empty access token", ErrProviderUnavailable)
	}

	return body.AccessToken, nil
}

func (p *XProvider) fetchUser(ctx context.Context, accessToken string) (*Identity, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.userURL, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrProviderUnavailable, err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrProviderUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: users/me returned %d", ErrProviderUnavailable, resp.StatusCode)
	}

	var body struct {
		Data struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Username string `json:"username"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxXResponseBytes)).Decode(&body); err != nil {
		return nil, fmt.Errorf("%w: invalid users/me response: %v", ErrProviderUnavailable, err)
	}
	if body.Data.ID == "" || len(body.Data.ID) > 255 {
		return nil, fmt.Errorf("%w: invalid user ID", ErrProviderUnavailable)
	}

	return &Identity{
		Provider: ProviderX,
		Subject:  body.Data.ID,
		Name:     body.Data.Name,
	}, nil
}
