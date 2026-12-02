package service

import (
	"context"

	"skyshare/internal/model"
)

type OAuthRegistrationRepository interface {

//初回OAuth認証後の仮登録セッションを作成するメソッド
	Create(
		ctx context.Context,
		session *model.OAuthRegistrationSession,//OAuth登録セッションへのポインタ
	) error

//ユーザー登録を完了させるメソッド
	CompleteRegistration(
		ctx context.Context,
		tokenHash []byte,
		username string,
	) (*model.User, error)
}
