/*あらかじめ許可したフロントエンドからのHTTPリクエストだけを、
ブラウザ経由で受け付けられるようにする*/

package middleware

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-contrib/cors" //GinでCORSを制御するライブラリ
	"github.com/gin-gonic/gin"
)

// CORSミドルウェアを生成
func NewCORSMiddleware(allowedOrigins []string) (gin.HandlerFunc, error) {

	//許可オリジンのからチェック
	if len(allowedOrigins) == 0 {
		return nil, fmt.Errorf("CORS allowed origins must not be empty")
	}

	normalizedOrigins := make([]string, 0, len(allowedOrigins))
	seen := make(map[string]struct{})

	//オリジンの検証
	for _, origin := range allowedOrigins {
		origin = strings.TrimSpace(origin)

		if origin == "" || origin == "*" {
			return nil, fmt.Errorf("invalid CORS allowed origin: %q", origin)
		}

		parsed, err := url.Parse(origin)
		if err != nil {
			return nil, fmt.Errorf("invalid CORS origin %q: %w", origin, err)
		}

		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return nil, fmt.Errorf("invalid CORS origin scheme: %q", origin)
		}

		if parsed.Host == "" ||
			parsed.User != nil ||
			parsed.Path != "" ||
			parsed.RawQuery != "" ||
			parsed.Fragment != "" {
			return nil, fmt.Errorf("invalid CORS origin format: %q", origin)
		}

		seen[origin] = struct{}{}
		normalizedOrigins = append(normalizedOrigins, origin)
	}

	//CORSの設定
	config := cors.Config{
		AllowOrigins: normalizedOrigins,
		AllowMethods: []string{
			http.MethodGet,    //データ取得
			http.MethodPost,   //データ作成
			http.MethodPut,    //データ全体の更新
			http.MethodPatch,  //データの部分更新
			http.MethodDelete, //データ削除
		},
		AllowHeaders: []string{
			"Origin",        //リクエスト元のオリジン
			"Content-Type",  //リクエストのデータ形式
			"Authorization", //認証情報
		},

		//ブラウザ側のJSから読み取れるレスポンスヘッダーを指定
		ExposeHeaders: []string{
			"Content-Length",
		},

		//Cookieなどの認証情報を含むクロスオリジンクエストを許可する
		AllowCredentials: false,

		//CORSのプリフライトリクエストの結果をブラウザがキャッシュする時間
		MaxAge: 12 * time.Hour,
	}

	//CORS設定の検証
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid CORS configuration: %w", err)
	}

	//ミドルウェアの生成
	return cors.New(config), nil
}
