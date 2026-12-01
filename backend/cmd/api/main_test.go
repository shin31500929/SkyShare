package main

import (
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strings"
)

func TestNewHTTPServer(t *testing.T) {
	handler := http.NewServeMux()

	server := newHTTPServer(":8080", handler)

	// Address
	if server.Addr != ":8080" {
		t.Errorf("expected address :8080, got %s", server.Addr)
	}

	// Handler
	if server.Handler != handler {
		t.Error("HTTP handler was not configured correctly")
	}

	// ReadHeaderTimeout
	if server.ReadHeaderTimeout != 5*time.Second {
		t.Errorf(
			"expected ReadHeaderTimeout 5s, got %v",
			server.ReadHeaderTimeout,
		)
	}

	// ReadTimeout
	if server.ReadTimeout != 10*time.Second {
		t.Errorf(
			"expected ReadTimeout 10s, got %v",
			server.ReadTimeout,
		)
	}

	// WriteTimeout
	if server.WriteTimeout != 15*time.Second {
		t.Errorf(
			"expected WriteTimeout 15s, got %v",
			server.WriteTimeout,
		)
	}

	// IdleTimeout
	if server.IdleTimeout != 60*time.Second {
		t.Errorf(
			"expected IdleTimeout 60s, got %v",
			server.IdleTimeout,
		)
	}
}

func TestMaxRequestBodySize(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const maxBytes = 10

	tests := []struct {
		name           string
		body           string
		expectedStatus int
	}{
		{
			name:           "body within limit",
			body:           "1234567890",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "body exceeds limit",
			body:           "12345678901",
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()

			router.Use(maxRequestBodySize(maxBytes))

			router.POST("/test", func(c *gin.Context) {
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(
				http.MethodPost,
				"/test",
				strings.NewReader(tt.body),
			)

			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.expectedStatus {
				t.Errorf(
					"expected status %d, got %d",
					tt.expectedStatus,
					rec.Code,
				)
			}
		})
	}
}
