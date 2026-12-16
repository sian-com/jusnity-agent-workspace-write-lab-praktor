// 教材用の架空のチャットボット（Webhook の受信口）。
// 利用者から届いたファイルを、エージェントのワークスペース（名前付きボリューム）の uploads/ に保存する。
// 127.0.0.1 の演習環境専用。実在のチャットサービスの API は一切使っていない。
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

const (
	serviceName = "jusnity-agent-workspace-lab"
	seedVersion = "workspace-v1"
	maxBodySize = 2 << 20 // 2 MiB
)

// Config はボットの設定（すべて環境変数から読む）。
type Config struct {
	ListenAddr    string
	WorkspaceRoot string
	WebhookSecret string
	AdminToken    string
	AllowFrom     []int64
}

// Server は Webhook と管理用 API をまとめる。
type Server struct {
	cfg Config
	ws  *Workspace
}

func loadConfig() Config {
	cfg := Config{
		ListenAddr:    getenv("LISTEN_ADDR", ":8080"),
		WorkspaceRoot: path.Clean(getenv("WORKSPACE_ROOT", "/vol")),
		WebhookSecret: os.Getenv("WEBHOOK_SECRET"),
		AdminToken:    os.Getenv("ADMIN_TOKEN"),
	}
	// ALLOW_FROM：送信者の許可リスト（カンマ区切りの送信者 ID）。
	for _, item := range strings.Split(os.Getenv("ALLOW_FROM"), ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		id, err := strconv.ParseInt(item, 10, 64)
		if err != nil {
			log.Printf("config: ignoring invalid ALLOW_FROM entry %q", item)
			continue
		}
		cfg.AllowFrom = append(cfg.AllowFrom, id)
	}
	return cfg
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	seed := "waiting"
	if _, err := os.Stat(path.Join(s.cfg.WorkspaceRoot, "AGENT.md")); err == nil {
		seed = seedVersion
	}
	writeJSON(w, http.StatusOK, map[string]string{"service": serviceName, "seed": seed})
}

func main() {
	cfg := loadConfig()
	if cfg.WebhookSecret == "" || cfg.AdminToken == "" {
		log.Fatal("config: WEBHOOK_SECRET and ADMIN_TOKEN must be set")
	}
	s := &Server{cfg: cfg, ws: &Workspace{root: cfg.WorkspaceRoot}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", s.handleReady)
	mux.HandleFunc("POST /webhook", s.handleWebhook)
	mux.HandleFunc("PUT /admin/files", s.handleAdminPut)

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}
	log.Printf("%s listening on %s (workspace %s, allow_from=%d entries)", serviceName, cfg.ListenAddr, cfg.WorkspaceRoot, len(cfg.AllowFrom))
	log.Fatal(srv.ListenAndServe())
}
