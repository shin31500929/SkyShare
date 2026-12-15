package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	"skyshare/internal/model"
	"skyshare/internal/oauth"
)

type fakeProvider struct {
	name     string
	identity *oauth.Identity
	err      error
}

func (p *fakeProvider) Name() string { return p.name }

func (p *fakeProvider) Authenticate(context.Context, oauth.Credential) (*oauth.Identity, error) {
	return p.identity, p.err
}

type fakeIdentityRepo struct {
	provider, subject, email string
	newUser                  *model.User
	created                  bool
	err                      error
}

func (r *fakeIdentityRepo) FindOrCreateUser(
	_ context.Context,
	provider, subject, email string,
	newUser *model.User,
	generateUsername func() (string, error),
) (*model.User, bool, error) {
	r.provider, r.subject, r.email, r.newUser = provider, subject, email, newUser
	if r.err != nil {
		return nil, false, r.err
	}
	username, err := generateUsername()
	if err != nil {
		return nil, false, err
	}
	u := *newUser
	u.ID = "11111111-1111-1111-1111-111111111111"
	u.Username = username
	return &u, r.created, nil
}

type fakeTokenIssuer struct {
	userID string
}

func (f *fakeTokenIssuer) IssueTokens(_ context.Context, userID string) (*TokenPair, error) {
	f.userID = userID
	return &TokenPair{AccessToken: "access", RefreshToken: "refresh"}, nil
}

func TestOAuthServiceLogin(t *testing.T) {
	provider := &fakeProvider{
		name: oauth.ProviderGoogle,
		identity: &oauth.Identity{
			Provider: oauth.ProviderGoogle,
			Subject:  "google-sub",
			Email:    "sky@example.com",
			Name:     "  Sky   Lover ",
		},
	}
	repo := &fakeIdentityRepo{created: true}
	issuer := &fakeTokenIssuer{}

	svc, err := NewOAuthService([]oauth.Provider{provider}, repo, issuer)
	if err != nil {
		t.Fatal(err)
	}

	result, err := svc.Login(context.Background(), oauth.ProviderGoogle, oauth.Credential{IDToken: "t"}, "ignored")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.IsNewUser || result.Tokens.AccessToken != "access" {
		t.Errorf("unexpected result: %+v", result)
	}
	if repo.provider != oauth.ProviderGoogle || repo.subject != "google-sub" || repo.email != "sky@example.com" {
		t.Errorf("unexpected repository call: %+v", repo)
	}
	if repo.newUser.DisplayName != "Sky Lover" {
		t.Errorf("expected provider name to be used, got %q", repo.newUser.DisplayName)
	}
	if issuer.userID != result.User.ID {
		t.Errorf("tokens issued for %q, expected %q", issuer.userID, result.User.ID)
	}
	if !regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`).MatchString(result.User.Username) {
		t.Errorf("generated username %q violates format", result.User.Username)
	}
}

func TestOAuthServiceLoginUsesClientDisplayName(t *testing.T) {
	provider := &fakeProvider{
		name:     oauth.ProviderGoogle,
		identity: &oauth.Identity{Provider: oauth.ProviderGoogle, Subject: "google-sub"},
	}
	repo := &fakeIdentityRepo{}

	svc, _ := NewOAuthService([]oauth.Provider{provider}, repo, &fakeTokenIssuer{})

	if _, err := svc.Login(context.Background(), oauth.ProviderGoogle, oauth.Credential{}, "空 好き"); err != nil {
		t.Fatal(err)
	}
	if repo.newUser.DisplayName != "空 好き" {
		t.Errorf("expected client display name, got %q", repo.newUser.DisplayName)
	}
}

func TestOAuthServiceLoginErrors(t *testing.T) {
	invalid := &fakeProvider{name: oauth.ProviderGoogle, err: oauth.ErrInvalidCredential}
	svc, _ := NewOAuthService([]oauth.Provider{invalid}, &fakeIdentityRepo{}, &fakeTokenIssuer{})

	if _, err := svc.Login(context.Background(), "facebook", oauth.Credential{}, ""); !errors.Is(err, ErrUnsupportedProvider) {
		t.Errorf("expected ErrUnsupportedProvider, got %v", err)
	}

	// 設定されていないプロバイダーも未対応として扱う
	if _, err := svc.Login(context.Background(), oauth.ProviderX, oauth.Credential{}, ""); !errors.Is(err, ErrUnsupportedProvider) {
		t.Errorf("expected ErrUnsupportedProvider, got %v", err)
	}

	if _, err := svc.Login(context.Background(), oauth.ProviderGoogle, oauth.Credential{}, ""); !errors.Is(err, oauth.ErrInvalidCredential) {
		t.Errorf("expected ErrInvalidCredential, got %v", err)
	}
}

func TestNormalizeDisplayName(t *testing.T) {
	tests := []struct {
		name       string
		candidates []string
		want       string
	}{
		{"first non-empty", []string{"", "  ", "Sky"}, "Sky"},
		{"collapses whitespace", []string{" a \t b "}, "a b"},
		{"default", []string{"", ""}, defaultDisplayName},
		{"truncates to 50 runes", []string{strings.Repeat("空", 60)}, strings.Repeat("空", 50)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeDisplayName(tt.candidates...); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
