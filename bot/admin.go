package main

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

// 管理用 API（教材用）：運用者が作業メモや資料をワークスペースに置く。
// 受信の経路とは別の、書き込みの関数のもう1つの呼び出し元。
type adminPutRequest struct {
	Path       string `json:"path"`
	ContentB64 string `json:"content_b64"`
}

func (s *Server) adminAuthorized(r *http.Request) bool {
	auth := r.Header.Get("Authorization")
	token, ok := strings.CutPrefix(auth, "Bearer ")
	if !ok || token == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.AdminToken)) == 1
}

func (s *Server) handleAdminPut(w http.ResponseWriter, r *http.Request) {
	if !s.adminAuthorized(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "unauthorized"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	var req adminPutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Path == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid_request"})
		return
	}
	data, err := base64.StdEncoding.DecodeString(req.ContentB64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid_content"})
		return
	}
	if err := s.ws.WriteFile(req.Path, data); err != nil {
		log.Printf("admin: write failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "write_failed"})
		return
	}
	log.Printf("admin: wrote %d bytes", len(data))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": req.Path})
}
