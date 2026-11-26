package database

import (
	"context"//処理のキャンセル・時間制限
	"fmt"//エラーメッセージの生成
	"os"//環境変数の取得
	"time"//時間の指定

	"github.com/jackc/pgx/v5/pgxpool"//PostgreSQLの接続プール管理
)

func Connect() (*pgxpool.Pool, error) {
	//環境変数の取得
	dsn := os.Getenv("DATABASE_URL")

	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}

	//接続設定の解析
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	//接続プールの設定
	config.MaxConns = 10//最大10接続
	config.MinConns = 2//最低2接続

	//タイムアウトの設定
	ctx, cancel := context.WithTimeout(//処理に5秒の制限時間を設定
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	//接続プールの生成
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	//DBとの通信確認
	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	//接続プールを返す
	return db, nil//nilはエラーがないことを示す
}
