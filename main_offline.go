//go:build offlineweb

package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"replive/config"
	"replive/dal"
	"replive/login"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
)

//go:embed replive-web/dist/index.html replive-web/dist/favicon.ico replive-web/dist/assets
var archiveWeb embed.FS

func main() {
	if err := runOfflineWeb(); err != nil {
		log.Fatal(err)
	}
}

func runOfflineWeb() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	dir := filepath.Dir(executable)
	dbPath := flag.String("db", filepath.Join(dir, "sqlite.db"), "SQLite アーカイブのパス")
	mediaPath := flag.String("media", "", "メディアアーカイブのフォルダ（既定では同じフォルダの config.yaml の media_path_win を読みます）")
	port := flag.Int("port", 5174, "ローカル Web ポート")
	noOpen := flag.Bool("no-open", false, "起動後にブラウザを自動で開かない")
	flag.Parse()

	if *port < 1 || *port > 65535 {
		return fmt.Errorf("ポートは 1 から 65535 の間である必要があります")
	}
	configPath := filepath.Join(dir, "config.yaml")
	if _, err := os.Stat(configPath); err == nil {
		if err := config.LoadConfig(configPath); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	mediaRoot := *mediaPath
	if mediaRoot == "" {
		mediaRoot = config.GetMediaPath()
		if mediaRoot == "" {
			mediaRoot = filepath.Join(dir, "media")
		}
	}
	if !filepath.IsAbs(mediaRoot) {
		mediaRoot = filepath.Join(dir, mediaRoot)
	}
	if err := dal.OpenArchiveDB(*dbPath); err != nil {
		return fmt.Errorf("アーカイブデータベースを開けません %s: %w", *dbPath, err)
	}
	defer dal.CloseDB()
	config.SetMediaPath(filepath.Clean(mediaRoot))

	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(*port))
	h := server.New(server.WithHostPorts(address))
	var serving atomic.Bool
	h.Use(func(ctx context.Context, c *app.RequestContext) {
		if string(c.Host()) != address {
			c.AbortWithStatus(403)
			return
		}
		serving.Store(true)
		c.Header("Cache-Control", "no-store")
		c.Header("Content-Security-Policy", "connect-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:")
		c.Next(ctx)
	})
	registerArchiveRoutes(h)
	h.GET("/", serveArchiveAsset("index.html"))
	h.GET("/favicon.ico", serveArchiveAsset("favicon.ico"))
	h.GET("/assets/*file", serveArchiveAsset(""))

	pageURL := "http://" + address + "/"
	fmt.Printf("Replive オフラインアーカイブ %s\n", pageURL)
	if !*noOpen {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		go openArchiveWhenReady(ctx, pageURL, &serving)
	}
	return h.Run()
}

func openArchiveWhenReady(ctx context.Context, pageURL string, serving *atomic.Bool) {
	client := &http.Client{
		Transport: &http.Transport{},
		Timeout:   500 * time.Millisecond,
	}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL+"ping", nil)
	if err != nil {
		return
	}
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		if response, err := client.Do(req); err == nil {
			response.Body.Close()
			if response.StatusCode == http.StatusOK && serving.Load() && ctx.Err() == nil {
				if err := login.OpenBrowser(pageURL); err != nil {
					log.Printf("ブラウザを開けませんでした。手動で %s を開いてください: %v", pageURL, err)
				}
				return
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func serveArchiveAsset(filename string) app.HandlerFunc {
	return func(_ context.Context, c *app.RequestContext) {
		name := filename
		if name == "" {
			name = "assets/" + strings.TrimPrefix(c.Param("file"), "/")
		}
		data, err := archiveWeb.ReadFile("replive-web/dist/" + name)
		if err != nil {
			c.SetStatusCode(404)
			return
		}
		if strings.HasPrefix(name, "assets/") {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		}
		contentType := mime.TypeByExtension(path.Ext(name))
		c.Data(200, contentType, data)
	}
}
