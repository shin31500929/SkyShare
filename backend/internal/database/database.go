package database

import (
	"context" //処理の期限・キャンセル管理
	"fmt"     //文字列の整形・エラー生成
	"os"      //OS環境へのアクセス
	"time"    //時間の処理

	"github.com/jackc/pgx/v5/pgxpool"
)

// 接続プールの作成
func NewPool(ctx context.Context) (*pgxpool.Pool, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}

	//接続設定の解析
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	config.MaxConns = 10 //同時に保持できる接続数の上限
	config.MinConns = 2  //維持する接続数の加減

	//接続プールの生成
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create database pool: %w", err)
	}

	//5秒のタイムアウトの設定
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	//PostgreSQLへの疎通確認
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return pool, nil
}
