package oauth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"sync"
	"time"
)

const (
	maxJWKSResponseBytes = 1 << 20
	defaultJWKSCacheTTL  = time.Hour
	// 未知のkidを受け取ったときに再取得する最短間隔（DoS対策）
	minJWKSRefreshInterval = time.Minute
)

// JWKSCache はプロバイダーの公開鍵セット（JWKS）を取得してキャッシュする
type JWKSCache struct {
	url        string
	httpClient *http.Client
	ttl        time.Duration
	now        func() time.Time

	mu          sync.Mutex
	keys        map[string]*rsa.PublicKey
	fetchedAt   time.Time
	lastAttempt time.Time
}

func NewJWKSCache(url string, httpClient *http.Client) *JWKSCache {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 5 * time.Second}
	}

	return &JWKSCache{
		url:        url,
		httpClient: httpClient,
		ttl:        defaultJWKSCacheTTL,
		now:        time.Now,
	}
}

// Key はkidに対応するRSA公開鍵を返す
func (c *JWKSCache) Key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := c.now()
	fresh := c.keys != nil && now.Sub(c.fetchedAt) < c.ttl

	if fresh {
		if key, ok := c.keys[kid]; ok {
			return key, nil
		}
	}

	// キャッシュが古い、または未知のkid（鍵のローテーション）の場合は再取得する
	if !fresh || now.Sub(c.lastAttempt) >= minJWKSRefreshInterval {
		c.lastAttempt = now

		keys, err := c.fetch(ctx)
		if err != nil {
			// 取得に失敗しても、期限切れのキャッシュに鍵があればそれを使う
			if key, ok := c.keys[kid]; ok {
				return key, nil
			}
			return nil, err
		}

		c.keys = keys
		c.fetchedAt = now
	}

	key, ok := c.keys[kid]
	if !ok {
		return nil, fmt.Errorf("%w: unknown signing key", ErrInvalidCredential)
	}
	return key, nil
}

type jwkSet struct {
	Keys []struct {
		Kty string `json:"kty"`
		Kid string `json:"kid"`
		Use string `json:"use"`
		N   string `json:"n"`
		E   string `json:"e"`
	} `json:"keys"`
}

func (c *JWKSCache) fetch(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrProviderUnavailable, err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrProviderUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: JWKS endpoint returned %d", ErrProviderUnavailable, resp.StatusCode)
	}

	var set jwkSet
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxJWKSResponseBytes)).Decode(&set); err != nil {
		return nil, fmt.Errorf("%w: invalid JWKS: %v", ErrProviderUnavailable, err)
	}

	keys := make(map[string]*rsa.PublicKey, len(set.Keys))
	for _, k := range set.Keys {
		if k.Kty != "RSA" || k.Kid == "" || (k.Use != "" && k.Use != "sig") {
			continue
		}

		key, err := parseRSAPublicKey(k.N, k.E)
		if err != nil {
			continue
		}
		keys[k.Kid] = key
	}

	if len(keys) == 0 {
		return nil, fmt.Errorf("%w: JWKS contains no usable keys", ErrProviderUnavailable)
	}

	return keys, nil
}

func parseRSAPublicKey(nEncoded, eEncoded string) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(nEncoded)
	if err != nil {
		return nil, err
	}

	eBytes, err := base64.RawURLEncoding.DecodeString(eEncoded)
	if err != nil {
		return nil, err
	}

	if len(nBytes) < 256 { // 2048bit未満の鍵は受け付けない
		return nil, errors.New("RSA key too short")
	}

	e := new(big.Int).SetBytes(eBytes)
	if !e.IsInt64() || e.Int64() < 3 || e.Int64() > 1<<31-1 {
		return nil, errors.New("invalid RSA exponent")
	}

	return &rsa.PublicKey{
		N: new(big.Int).SetBytes(nBytes),
		E: int(e.Int64()),
	}, nil
}
