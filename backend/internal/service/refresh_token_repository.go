package service

import (
	"context" //キャンセル・タイムアウトの制御を提供する
	"time"    //日時や時間を扱う
)

type RefreshTokenRepository interface {
	//RefreshTokenをDBに保存するメソッド
	Create(
		ctx context.Context, //処理の制御情報
		id string, //RefreshTokenのレコードID
		userID string, //ユーザーID
		familyID string, //同じトークン系列を識別するID
		tokenHash []byte, //RegreshTokenのSHA-256ハッシュ
		expiresAt time.Time, //有効期限
	) error

	//RefreshTokenの更新メソッド
	Rotate(
		ctx context.Context,
		oldHash []byte, //更新前のトークンのハッシュ
		newID string, //新しいトークンのレコードID
		newHash []byte, //新しいトークンのハッシュ
		newExpiresAt time.Time, //新しいトークンの有効期限
	) (string, error)

	//RefreshTokenを失効させるメソッド
	Revoke(
		ctx context.Context,
		tokenHash []byte,
	) error
}
