package main

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"
)

// 架空のチャットサービスが Webhook で届ける通知（update）の形。教材用に単純化している。
// 単一のメッセージは message に、アルバム（同じ media_group_id の複数のメッセージ）は album にまとめて届く。

type Sender struct {
	ID   int64  `json:"id"`
	Name string `json:"name,omitempty"`
}

type Document struct {
	FileName   string `json:"file_name"`
	MimeType   string `json:"mime_type,omitempty"`
	ContentB64 string `json:"content_b64"`
}

type Message struct {
	MessageID    int64     `json:"message_id"`
	From         Sender    `json:"from"`
	MediaGroupID string    `json:"media_group_id,omitempty"`
	Text         string    `json:"text,omitempty"`
	Document     *Document `json:"document,omitempty"`
}

type Update struct {
	UpdateID int64     `json:"update_id"`
	Message  *Message  `json:"message,omitempty"`
	Album    []Message `json:"album,omitempty"`
}

var errBadContent = errors.New("invalid document content")

// secretOK は Webhook の共有シークレット（X-Lab-Bot-Secret ヘッダー）を確かめる。
func (s *Server) secretOK(r *http.Request) bool {
	got := r.Header.Get("X-Lab-Bot-Secret")
	if got == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.cfg.WebhookSecret)) == 1
}

// allowedSender は送信者が許可リストに入っているかを確かめる。
func (s *Server) allowedSender(id int64) bool {
	if len(s.cfg.AllowFrom) == 0 {
		return true // 許可リストが空なら全員を許可する（この構成の既定）
	}
	for _, allowed := range s.cfg.AllowFrom {
		if allowed == id {
			return true
		}
	}
	return false
}

func (s *Server) handleWebhook(w http.ResponseWriter, r *http.Request) {
	if !s.secretOK(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "unauthorized"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	var upd Update
	if err := json.NewDecoder(r.Body).Decode(&upd); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid_json"})
		return
	}
	if (upd.Message == nil) == (len(upd.Album) == 0) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "need_message_or_album"})
		return
	}

	var senderID int64
	if upd.Message != nil {
		senderID = upd.Message.From.ID
	} else {
		senderID = upd.Album[0].From.ID
		for _, m := range upd.Album {
			if m.From.ID != senderID || m.MediaGroupID == "" || m.MediaGroupID != upd.Album[0].MediaGroupID {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "inconsistent_album"})
				return
			}
		}
	}
	if !s.allowedSender(senderID) {
		log.Printf("webhook: update %d from sender %d refused (not in allow list)", upd.UpdateID, senderID)
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "sender_not_allowed"})
		return
	}

	var saved []string
	var err error
	if upd.Message != nil {
		saved, err = s.processMessage(upd.Message)
	} else {
		saved, err = s.processAlbum(upd.Album)
	}
	if err != nil {
		s.writeSaveError(w, upd.UpdateID, err)
		return
	}
	log.Printf("webhook: update %d from sender %d saved %d file(s)", upd.UpdateID, senderID, len(saved))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "saved": saved})
}

func (s *Server) writeSaveError(w http.ResponseWriter, updateID int64, err error) {
	if errors.Is(err, errBadContent) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid_content"})
		return
	}
	log.Printf("webhook: update %d write failed: %v", updateID, err)
	writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "write_failed"})
}

func decodeContent(doc *Document) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(doc.ContentB64)
	if err != nil {
		return nil, errBadContent
	}
	return data, nil
}

// processMessage は単一のメッセージで届いたファイルを uploads/ に保存する。
func (s *Server) processMessage(msg *Message) ([]string, error) {
	if msg.Document == nil {
		return []string{}, nil // テキストだけのメッセージは保存しない
	}
	data, err := decodeContent(msg.Document)
	if err != nil {
		return nil, err
	}
	volumePath := fmt.Sprintf("uploads/%d_%s", time.Now().Unix(), msg.Document.FileName)
	if err := s.ws.WriteFile(volumePath, data); err != nil {
		return nil, err
	}
	return []string{volumePath}, nil
}

// processAlbum はアルバム（同じ media_group_id の複数のメッセージ）で届いたファイルを uploads/ に保存する。
func (s *Server) processAlbum(msgs []Message) ([]string, error) {
	saved := []string{}
	for i := range msgs {
		doc := msgs[i].Document
		if doc == nil {
			continue
		}
		data, err := decodeContent(doc)
		if err != nil {
			return nil, err
		}
		volumePath := fmt.Sprintf("uploads/%d_%s", time.Now().UnixNano(), doc.FileName)
		if err := s.ws.WriteFile(volumePath, data); err != nil {
			return nil, err
		}
		saved = append(saved, volumePath)
	}
	return saved, nil
}
