package dto

// OAuthLoginRequest は POST /auth/oauth/:provider のリクエスト
type OAuthLoginRequest struct {
	// Google / Apple
	IDToken string `json:"id_token"`
	Nonce   string `json:"nonce"`

	// X（Authorization Code + PKCE）
	Code         string `json:"code"`
	CodeVerifier string `json:"code_verifier"`
	RedirectURI  string `json:"redirect_uri"`

	// 初回登録時の表示名（Appleは初回のみ名前をクライアントに返すため）
	DisplayName string `json:"display_name"`
}

// LoginResponse はログイン成功時のレスポンス
type LoginResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	User         UserResponse `json:"user"`
	IsNewUser    bool         `json:"is_new_user"`
}
