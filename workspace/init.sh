#!/bin/sh
# 教材用：エージェントのワークスペース（名前付きボリューム）を初期化する。
# 空のボリュームにだけ初期ファイルを写す（2回目以降の起動では中身を変えない）。
set -eu
if [ -z "$(ls -A /vol 2>/dev/null)" ]; then
  cp -R /lab/seed/. /vol/
fi
mkdir -p /vol/uploads /vol/notes
# ボットのプロセス（uid 10001）がワークスペース全体を書ける
chown -R 10001:10001 /vol
echo "workspace ready"
