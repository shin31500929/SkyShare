package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestNewCORSMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		allowedOrigins []string
		wantErr        bool
	}{
		{
			name:           "valid origin",
			allowedOrigins: []string{"http://localhost:3000"},
		},
		{
			name:    "empty origins",
			wantErr: true,
		},
		{
			name:           "wildcard origin",
			allowedOrigins: []string{"*"},
			wantErr:        true,
		},
		{
			name:           "empty origin",
			allowedOrigins: []string{""},
			wantErr:        true,
		},
		{
			name:           "invalid origin scheme",
			allowedOrigins: []string{"ftp://example.com"},
			wantErr:        true,
		},
		{
			name:           "origin with path",
			allowedOrigins: []string{"https://example.com/api"},
			wantErr:        true,
		},
		{
			name:           "origin with query",
			allowedOrigins: []string{"https://example.com?test=1"},
			wantErr:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, err := NewCORSMiddleware(tt.allowedOrigins)

			if tt.wantErr {
				require.Error(t, err)
				require.Nil(t, handler)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, handler)
		})
	}
}

func TestCORSMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	corsMiddleware, err := NewCORSMiddleware(
		[]string{"http://localhost:3000"},
	)
	if err != nil {
		t.Fatal(err)
	}

	router.Use(corsMiddleware)

	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	t.Run("allowed origin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Origin", "http://localhost:3000")

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(
			t,
			"http://localhost:3000",
			rec.Header().Get("Access-Control-Allow-Origin"),
		)
	})

	t.Run("disallowed origin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Origin", "http://evil.example")

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		require.Empty(
			t,
			rec.Header().Get("Access-Control-Allow-Origin"),
		)
	})

	t.Run("preflight request", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/test", nil)
		req.Header.Set("Origin", "http://localhost:3000")
		req.Header.Set("Access-Control-Request-Method", "POST")
		req.Header.Set("Access-Control-Request-Headers", "Authorization")

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Equal(
			t,
			"http://localhost:3000",
			rec.Header().Get("Access-Control-Allow-Origin"),
		)
		require.Contains(
			t,
			rec.Header().Get("Access-Control-Allow-Headers"),
			"Authorization",
		)
	})

	t.Run("disallowed preflight method", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/test", nil)
		req.Header.Set("Origin", "http://localhost:3000")
		req.Header.Set("Access-Control-Request-Method", "TRACE")

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.NotContains(
			t,
			rec.Header().Get("Access-Control-Allow-Methods"),
			"TRACE",
		)
	})
}

func TestCORSMiddlewareNormalizesOrigins(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler, err := NewCORSMiddleware([]string{
		" http://localhost:3000 ",
		"http://localhost:3000",
	})
	require.NoError(t, err)

	router := gin.New()
	router.Use(handler)

	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://localhost:3000")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(
		t,
		"http://localhost:3000",
		rec.Header().Get("Access-Control-Allow-Origin"),
	)
}
