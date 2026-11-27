package database

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DATABASE_URLが未設定の場合
func TestNewPool_DatabaseURLNotSet(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	pool, err := NewPool(context.Background())

	if err == nil {
		if pool != nil {
			pool.Close()
		}
		t.Fatal("expected error when DATABASE_URL is not set")
	}

	if !strings.Contains(err.Error(), "DATABASE_URL is not set") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// 不正な接続URLの場合
func TestNewPool_InvalidDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "://invalid")

	pool, err := NewPool(context.Background())

	if err == nil {
		if pool != nil {
			pool.Close()
		}
		t.Fatal("expected error for invalid DATABASE_URL")
	}

	if !strings.Contains(err.Error(), "failed to parse database URL") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// PostgreSQLへの接続に失敗した場合
func TestNewPool_ConnectionFailure(t *testing.T) {
	t.Setenv(
		"DATABASE_URL",
		"postgres://skyshare_test:skyshare_test_password@127.0.0.1:1/skyshare_test?sslmode=disable&connect_timeout=1",
	)

	pool, err := NewPool(context.Background())

	if err == nil {
		if pool != nil {
			pool.Close()
		}
		t.Fatal("expected connection error")
	}

	if pool != nil {
		t.Fatal("expected nil pool on connection failure")
	}

	if !strings.Contains(err.Error(), "failed to connect to database") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// PostgreSQLへの正常接続
func TestNewPool_Success(t *testing.T) {
	testDatabaseURL := os.Getenv("TEST_DATABASE_URL")

	if testDatabaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	// テスト対象がテスト用DBであることを確認
	config, err := pgxpool.ParseConfig(testDatabaseURL)
	if err != nil {
		t.Fatalf("failed to parse TEST_DATABASE_URL: %v", err)
	}

	if config.ConnConfig.Database != "skyshare_test" {
		t.Fatalf(
			"refusing to connect to unexpected database: %s",
			config.ConnConfig.Database,
		)
	}

	t.Setenv("DATABASE_URL", testDatabaseURL)

	pool, err := NewPool(context.Background())
	if err != nil {
		t.Fatalf("failed to create database pool: %v", err)
	}

	if pool == nil {
		t.Fatal("expected database pool, got nil")
	}

	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		t.Fatalf("database ping failed: %v", err)
	}
}
