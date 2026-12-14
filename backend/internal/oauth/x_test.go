package oauth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestXProvider(t *testing.T, handler http.HandlerFunc) *XProvider {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	p, err := NewXProvider("x-client-id", "", server.Client())
	if err != nil {
		t.Fatal(err)
	}
	p.tokenURL = server.URL + "/2/oauth2/token"
	p.userURL = server.URL + "/2/users/me"
	return p
}

func validXCredential() Credential {
	return Credential{
		Code:         "auth-code",
		CodeVerifier: "verifier",
		RedirectURI:  "skyshare://oauth/x",
	}
}

func TestXProviderAuthenticate(t *testing.T) {
	p := newTestXProvider(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/2/oauth2/token":
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			if r.PostForm.Get("grant_type") != "authorization_code" ||
				r.PostForm.Get("code") != "auth-code" ||
				r.PostForm.Get("code_verifier") != "verifier" ||
				r.PostForm.Get("redirect_uri") != "skyshare://oauth/x" ||
				r.PostForm.Get("client_id") != "x-client-id" {
				t.Errorf("unexpected token request: %v", r.PostForm)
			}
			_, _ = w.Write([]byte(`{"token_type":"bearer","access_token":"x-access-token"}`))
		case "/2/users/me":
			if r.Header.Get("Authorization") != "Bearer x-access-token" {
				t.Errorf("unexpected authorization header: %q", r.Header.Get("Authorization"))
			}
			_, _ = w.Write([]byte(`{"data":{"id":"2244994945","name":"Sky Lover","username":"skylover"}}`))
		default:
			http.NotFound(w, r)
		}
	})

	identity, err := p.Authenticate(context.Background(), validXCredential())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if identity.Provider != ProviderX || identity.Subject != "2244994945" || identity.Name != "Sky Lover" {
		t.Errorf("unexpected identity: %+v", identity)
	}
}

func TestXProviderRejectsInvalidCode(t *testing.T) {
	p := newTestXProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_request"}`))
	})

	_, err := p.Authenticate(context.Background(), validXCredential())
	if !errors.Is(err, ErrInvalidCredential) {
		t.Fatalf("expected ErrInvalidCredential, got %v", err)
	}
}

func TestXProviderUnavailable(t *testing.T) {
	p := newTestXProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	})

	_, err := p.Authenticate(context.Background(), validXCredential())
	if !errors.Is(err, ErrProviderUnavailable) {
		t.Fatalf("expected ErrProviderUnavailable, got %v", err)
	}
}

func TestXProviderRequiresCodeAndVerifier(t *testing.T) {
	p := newTestXProvider(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("provider must not be called")
	})

	c := validXCredential()
	c.CodeVerifier = ""

	_, err := p.Authenticate(context.Background(), c)
	if !errors.Is(err, ErrInvalidCredential) {
		t.Fatalf("expected ErrInvalidCredential, got %v", err)
	}
}
