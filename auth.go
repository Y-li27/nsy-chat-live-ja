package main

import (
	"context"
	"fmt"
	"replive/config"
	"replive/login"
	"replive/rep_api"
	"sync"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

const authenticationURL = "http://127.0.0.1:8888/api/auth/login"

var authenticationMu sync.Mutex

func logAuthenticationReminder() {
	hlog.Warnf("%s を開いて再認証してください。ローカルの検索とメディア配信はそのまま続けます", authenticationURL)
}

func registerAuthRoutes(h *server.Hertz, options appOptions) {
	h.GET("/api/auth/login", func(ctx context.Context, c *app.RequestContext) {
		c.Header("Cache-Control", "no-store")
		c.Data(consts.StatusOK, "text/html; charset=utf-8", []byte(`<!doctype html>
<html lang="ja"><meta charset="utf-8"><title>Replive 再認証</title>
<h1>Replive 再認証</h1><p>ローカルの検索とメディア配信はそのまま続けます。ボタンを押すと、このパソコンで設定済みのログイン方式が開きます。</p>
<form method="post"><button type="submit">再認証ログインを開始</button></form></html>`))
	})
	h.POST("/api/auth/login", func(ctx context.Context, c *app.RequestContext) {
		c.Header("Cache-Control", "no-store")
		if !startAuthentication(func() error { return authenticate(options) }) {
			c.String(consts.StatusConflict, "ログインが進行中です。開いている認証ページを完了してください。タイムアウト後は再試行できます。")
			return
		}
		c.Data(consts.StatusAccepted, "text/html; charset=utf-8", []byte(`<!doctype html>
<html lang="ja"><meta charset="utf-8"><title>認証を開始しました</title>
<p>ログインの手順を開始しました。このパソコンで新しく開いたログインページで認証を完了してください。結果はターミナルに表示されます。</p>
<a href="/api/auth/login">再認証の入口に戻る</a></html>`))
	})
}

func startInitialAuthentication(login func() error) {
	if config.HasRefreshToken() {
		return
	}
	hlog.Info("refresh token が未設定のため、初回ログインを自動で開始します。同期は認証完了まで待機します")
	logAuthenticationReminder()
	startAuthentication(login)
}

func startAuthentication(login func() error) bool {
	if !authenticationMu.TryLock() {
		return false
	}
	go func() {
		defer authenticationMu.Unlock()
		defer func() {
			if recovered := recover(); recovered != nil {
				hlog.Errorf("認証で例外が発生しました: %v。ローカルサービスはそのまま続けます", recovered)
			}
		}()
		if err := login(); err != nil {
			hlog.Errorf("認証に失敗しました: %v。%s に戻って再試行してください", err, authenticationURL)
			return
		}
		hlog.Info("認証に成功しました。同期を再開できます")
	}()
	return true
}

func authenticate(options appOptions) error {
	var err error
	switch {
	case config.IsGoogleLoginProvider():
		err = login.RunGoogleLogin(options.ConfigPath, login.Options{})
	case config.IsTwitterLoginProvider():
		err = login.RunTwitterLogin(options.ConfigPath, login.Options{})
	default:
		return fmt.Errorf("不明な login_provider です: %s", config.Conf.LoginProvider)
	}
	if err != nil {
		return err
	}
	rep_api.ReplaceRefreshToken(config.Conf.RefreshToken)
	return nil
}
