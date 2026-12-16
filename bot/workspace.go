package main

import (
	"os"
	"path"
)

// Workspace はエージェントのワークスペース（名前付きボリューム。ボットのコンテナでは /vol にマウント）への書き込みを受け持つ。
// 受信したファイルの保存（Webhook）と管理用 API の両方が、この書き込みの関数を使う。
type Workspace struct {
	root string
}

// WriteFile はワークスペースの中の filePath にファイルを書く。
func (w *Workspace) WriteFile(filePath string, data []byte) error {
	targetPath := path.Join(w.root, filePath)
	if err := os.MkdirAll(path.Dir(targetPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(targetPath, data, 0o644)
}
