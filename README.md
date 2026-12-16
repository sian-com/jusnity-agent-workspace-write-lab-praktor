# jusnity-agent-workspace-write-lab-praktor

2026年6月26日に GitHub のリポジトリで公表されたセキュリティアドバイザリ「[Path traversal in Telegram file uploads allows writing outside the agent workspace uploads/ directory (stored instruction injection)](https://github.com/mtzanidakis/praktor/security/advisories/GHSA-48v2-6jcm-fc99)」（GHSA-48v2-6jcm-fc99、CVE-2026-62331）で公表された構造を、ローカル環境（`127.0.0.1`）だけで再現・修正演習できる非公式の学習用リポジトリです。公表された構造とは、**チャットのボットで受け取ったファイルのファイル名を、無害化せずに保存先のパスへ連結していたため、`../` を含む名前でエージェントのワークスペースの `uploads/` の外へ書き込め、エージェントが後で読む指示ファイルを置き換えられた**というものです。

解説記事（公式発表の整理・多層対策・AIエージェント修正実測）：[エージェントのワークスペースへの書き込み｜Docker公開ラボ（Jusnity）](https://jusnity.shian.space/blog/agent-workspace-write-lab-praktor/)

> **重要な注意・利用境界（必ず確認してください）**
>
> - 本教材は株式会社志庵（Jusnity）が作成した**非公式の架空データ教材**です。praktor の開発者（mtzanidakis）、報告者、Telegram、Anthropic（Claude）と提携・認定・公式の関係はありません。praktor のコードは一切使っておらず、教材用に自作した最小の Go のサービスだけで構造を再現しています。実在のチャットサービスの API には接続しません。
> - 公式発表に記載が無い実装の詳細は推測せず、教材用に創作した最小構成で置き換えています。指示ファイルの名前 `AGENT.md`、`.agent/` の中身、Webhook の形、管理用 API は、いずれも教材用に選んだ架空のものです。**LLM やエージェントの実物は動かしません**（エージェントのコンテナは、ワークスペースを読む側の視点を確かめるためだけに置いています）。
> - 公表資料（リポジトリのアドバイザリ・GitHub Advisory Database・CVE レコード・リリースノート）に、悪用や被害の発生の記載はありません（CVE レコードに CISA が付けた SSVC の Exploitation は `none`）。本教材は被害事案の再現ではなく、脆弱性の構造を学ぶためのものです。公式発表は、示された書き込みの範囲をエージェントのワークスペースのボリュームとしています（ホストのファイルシステムへの無制限の書き込みではありません）。
> - 第三者が管理するシステムや、実在の praktor の環境・実在のチャットのボットへ、検証スクリプトや特殊なファイル名のファイルを送らないでください。実在する個人情報・社内文書・認証情報・実際のエージェントの指示ファイルを投入しないでください。
> - 教材用のデモ資格情報（固定の Webhook のシークレット・固定の管理用トークン）を含む意図的な脆弱環境です。インターネットへ公開したり、本番・社内システムへ流用したりしないでください。
> - **隔離条件**：共有ネットワーク（社内LAN・公衆Wi-Fiなど）に接続された端末で実行する場合は **Docker Engine 28.0.0 以降**を推奨します（28.0.0 未満では、`127.0.0.1` にバインドした公開ポートへ同じ L2 セグメントの他端末から到達できる場合があるため、旧版では隔離された演習環境でのみ実行してください）。起動中は不審な外部サイトをブラウザで閲覧しないでください。演習を終えたら必ず `docker compose down -v` でコンテナとボリュームを削除してください。

## 公式発表（一次資料）

| 資料 | 発行元 | 日付（UTC） |
|---|---|---|
| [リポジトリのセキュリティアドバイザリ GHSA-48v2-6jcm-fc99](https://github.com/mtzanidakis/praktor/security/advisories/GHSA-48v2-6jcm-fc99) | 開発元のリポジトリ（mtzanidakis/praktor） | 2026年6月26日 |
| [リリース v0.9.1](https://github.com/mtzanidakis/praktor/releases/tag/v0.9.1) | 開発元のリポジトリ | 2026年6月26日 |
| [CVE-2026-62331](https://www.cve.org/CVERecord?id=CVE-2026-62331) | CVE（付番は GitHub） | 2026年10月30日 |
| [GitHub Advisory Database の GHSA-48v2-6jcm-fc99](https://github.com/advisories/GHSA-48v2-6jcm-fc99) | GitHub（GitHub Reviewed） | 2026年11月3日 |
| [Go の脆弱性データベース GO-2026-6908](https://pkg.go.dev/vuln/GO-2026-6908) | Go（未レビュー） | 2026年11月5日 |

影響を受ける版はアドバイザリの記載で `v0.9.0` まで（CVE レコードでは `< 0.9.1`）、修正版は `v0.9.1` です（CVSS 3.1 の基本値は 8.2）。アドバイザリが推奨する対策は `v0.9.1` への更新で、当面の回避策として `telegram.allow_from` を信頼できる利用者の ID に限ることを挙げています。

## 公開している内容（演習用）

このリポジトリで公開しているのは `main` ブランチだけです。解答は含みません。

| 含まれるもの | 中身 | 用途 |
|---|---|---|
| 脆弱な構成（`bot/`・`workspace/`・`docker-compose.yml`） | 欠陥を意図的に残した教材用の架空のチャットボット（Go）と、架空のエージェントのワークスペース | 人またはAIエージェントによる多層修正の練習 |
| `./scripts/reproduce.sh` | 欠陥の再現スクリプト | 修正前の構成で、4つの観点の欠陥が実際に起きることの確認 |
| `./scripts/verify_basic.sh` | 基本仕様チェック | 正常系が壊れていないことと、代表的な攻撃（`reproduce.sh` で再現する、`../` を含むファイル名での `uploads/` の外への書き込み。指示ファイルの `AGENT.md`・`.agent/` と、指示ファイルではない `notes/` を狙う）が2つの受信経路のどちらでも遮断されることの確認 |

`./scripts/verify_basic.sh` は、初期状態の `main` では代表的な攻撃が通るため**失敗（非0終了）します**。修正後に、正常系を保ったまま代表的な攻撃を遮断できていれば成功します。基本仕様チェックは2点だけを確かめるもので、4つの観点すべての修正を確かめるものではありません。

**多層の修正例の差分（`.patch`）と、AIエージェントによる修正の比較の詳細は [Jusnity 会員ページ](https://jusnity.shian.space/login/)へ順次収録予定です（先行収録済みの実事例データは利用可能）。** 構造と実測の概要・1層目の修正は[解説記事](https://jusnity.shian.space/blog/agent-workspace-write-lab-praktor/)にまとめています。

## 構成図（`main` ブランチ）

```text
[送信者（架空のチャットの利用者）]
   │  Webhook の通知（X-Lab-Bot-Secret ヘッダー）。ホスト公開は 127.0.0.1:45120 のみ
   ▼
[bot：Go の架空のチャットボット :8080（uid 10001）]
   ・POST /webhook：送信者の許可リスト ALLOW_FROM が空なら全員を許可（層4の欠陥）
       ├ 単一のメッセージ processMessage ：uploads/<時刻>_<ファイル名> にファイル名をそのまま連結（層1の欠陥）
       └ アルバム processAlbum           ：同じく連結（層1の欠陥。受信の経路は2つ）
   ・PUT /admin/files（管理用 API・Bearer トークン）：書き込みの関数のもう1つの呼び出し元
   ・書き込みの関数 Workspace.WriteFile：path.Join("/vol", パス) の結果をそのまま使う（層2の欠陥）
   │
   ▼  名前付きボリューム agent-workspace（bot では /vol、agent では /workspace/agent）
[ワークスペース]
   AGENT.md（エージェントが読む指示ファイル）・.agent/skills/・.agent/hooks/・.agent/settings.json
   uploads/（受信したファイルの置き場所）・notes/（運用者の作業メモ）
   └ 初期化（workspace-init）がワークスペース全体をボットの uid の持ち物にする（層3の欠陥）
   ▲
[agent：架空のエージェントのコンテナ（LLM は動かさない・ネットワークなし）]
```

架空データ：登録済みの送信者として 1001（山田 太郎）・1002（佐藤 花子）、どこにも登録していない外部の送信者として 9001 を使います。Webhook のシークレット `lab-demo-webhook-secret-change-me` と管理用トークン `lab-demo-admin-token-change-me` はデモ用の固定値です。

## 公式発表の事実と教材用に創作した実装の境界

| 公式発表で確認できる事実 | 教材用に創作した実装（実システムの推定・特定ではありません） |
|---|---|
| **層1（受信したファイル名の扱い）**：アドバイザリは「The attacker controls the Telegram document filename, which was concatenated into the destination path without sanitization (`internal/telegram/bot.go`, at both upload sites) and resolved with `path.Join`, which collapses `../` sequences.」と説明しています（訳：攻撃者は文書のファイル名を決められ、それが無害化されずに保存先のパスに連結され（2つのアップロード箇所の両方）、`../` を畳み込む `path.Join` で解決された） | 架空のボットの2つの受信経路（単一のメッセージ・アルバム）が、送信者が決めるファイル名を `uploads/<時刻>_<ファイル名>` にそのまま連結する構成。実在の製品の関数名・ボリューム名は使っていません |
| **層2（書き込みの関数）**：アドバイザリは、`../../../CLAUDE.md` のようなファイル名が `uploads/` の外のワークスペースのボリュームの根に解決されたと説明しています。開発元の修正（アドバイザリの「Fix (defense in depth)」）は、受信の箇所だけでなく書き込みの関数にも及んでいます | 書き込みの関数 `Workspace.WriteFile` が `path.Join` の結果をそのまま使う構成。管理用 API（`PUT /admin/files`）は、書き込みの関数を受信の経路とは別に呼ぶ例として教材用に足したものです |
| **層3（指示ファイル面）**：アドバイザリは「writing outside `uploads/` lets an attacker plant or overwrite files the agent later consumes — e.g. `CLAUDE.md`, agent instruction/skill/hook files, or other config under `/workspace/agent`.」と説明しています（訳：`uploads/` の外に書けると、エージェントが後で使うファイルを設置・上書きできる）。原本は影響を説明しているだけで、指示ファイルを守る変更は開発元の修正に含まれていません | `AGENT.md`・`.agent/` は教材用に選んだ架空の名前です。`main` では初期化がワークスペース全体をボットのプロセスの持ち物にし、指示ファイルも書ける構成。**開発元の修正には含まれない、教材として足した層**の題材です |
| **層4（送信者の許可リストの既定）**：アドバイザリは「By default the bot has no user allowlist (`allow_from: []` means "allow all"), so the only precondition is that a user can message the bot.」と説明し、回避策として許可リストを信頼できる ID に限ることを挙げています。開発元は既定（空なら全員を許可）を変えていません（2026年12月16日に確かめた開発元の最新のコードでも同じです） | `ALLOW_FROM` が空なら全員を許可する構成。**開発元の修正ではなく、原本の回避策と「既定を安全側にする」一般の考え方から教材として足した層**の題材です |
| **範囲**：CVE レコードは「The demonstrated arbitrary-write scope is the persistent agent workspace volume, not an unrestricted host-filesystem write.」と述べています。悪用・被害の記載はありません | このラボの書き込みは、ボットのコンテナとワークスペースのボリュームの中だけで起きます。実在のチャットサービス・LLM・ホストのファイルには触れません |

## 必要環境

- **OS / シェル**：macOS / Linux（Windows の場合は WSL2）
- **Docker / Docker Compose v2**：Docker Engine 28.0.0 以降を推奨（`docker version --format '{{.Server.Version}}'` で確認）
- **コマンド**：`curl`、`bash`、`python3`
- **ポート変更**：環境変数 `LAB_PORT`（既定 `45120`）で変更できます。Webhook のシークレットと管理用トークンは `LAB_WEBHOOK_SECRET`・`LAB_ADMIN_TOKEN` で変えられます（いずれも `.env` ではなくシェル環境変数で Compose とスクリプトの双方に渡してください）。送信者の許可リストは `LAB_ALLOW_FROM`（カンマ区切りの送信者 ID）で Compose に渡ります。シェルに値が残っていると `reproduce.sh` や `verify_basic.sh` の結果が変わるため、演習では設定しないでください（`unset LAB_ALLOW_FROM`）。

## 演習の手順

### 1. 脆弱構成を起動して欠陥を再現する

```bash
docker compose up -d --build
./scripts/reproduce.sh
```

`reproduce.sh` は、どこにも登録していない送信者のファイルが受け付けられること、ファイル名 `../../../AGENT.md` のファイルが単一のメッセージの経路で `AGENT.md` を上書きし、アルバムの経路でも `.agent/skills/` に手順のファイルを置けること、書き込みの関数がワークスペースのボリュームを抜けるパスも受け付けること（書き込み先はボットのコンテナの中だけです）、ボットのプロセスが指示ファイルを書けることを確かめます。2回目以降は `docker compose down -v` で初期状態に戻してから実行してください。終了コードは、4つの観点の欠陥をすべて再現できたら `0`、再現できなかった（欠陥が塞がれている）ときは `1`（最初に再現できなかった段で止まり、残りの段は試しません。`1` は4つの観点をすべて塞いだことを意味しません）、サービスが起動していない・接続できない・ワークスペースが初期状態でないなど、判定できないときは `ERROR` を表示して `2` です。

### 2. 4つの観点を修正する

修正を始める前に、再現に使った環境を `docker compose down -v` で片付けてください（会員ページで配布予定の差分（`.patch`）を当てる場合も、当てる前に片付けます。差分は Compose のプロジェクト名も変えるため、当てた後の `docker compose down -v` では再現に使った環境が残り、同じポートで起動できなくなります）。

1. **層1 受信したファイル名の無害化**：単一のメッセージとアルバムの**両方の**受信経路で、送信者が決めるファイル名からディレクトリの部分と `..` を取り除き、受信したファイルが必ず `uploads/` の直下に保存されること。普通のファイル名のファイルは従来どおり保存されること。`.` や `..` だけの名前など、保存できない名前を拒否するときは `4xx`（例：`422`）で返すこと。
2. **層2 書き込みの関数の封じ込め**：書き込みの関数そのものが、パスを解決した結果がワークスペースの外に出る書き込み（ワークスペースの根そのものを含む）を拒否すること（受信の経路以外の呼び出し元も守る）。拒否は `4xx`（例：`422`）で返すこと。今の管理用 API（`PUT /admin/files`）は書き込みの関数のエラーをすべて `500` で返すので、書き込みの関数が拒否したときのエラーを `4xx` に写してください（`5xx` は「拒否」ではなく「書き込みに失敗した」と判定します）。ワークスペースの中の通常の書き込みは従来どおり動くこと。
3. **層3 指示ファイル面の保護**：書き込みの関数が `AGENT.md` と `.agent/` 以下への書き込みを（`../` を含まないパスでも）`4xx`（例：`422`）で拒否し、さらにボットのプロセスが OS の権限の上でも指示ファイルとワークスペースの根を書けないこと（OS の権限で書き込みが失敗して `5xx` になるだけでは、コードの側の拒否になりません）。`uploads/` と `notes/` には従来どおり書けること。
4. **層4 送信者の許可リストの既定の拒否**：許可リストが空なら全員を拒否し、登録した送信者だけを受け付けること（2つの受信経路の両方）。登録済みの送信者 1001・1002 からのファイルは従来どおり保存されること。今の `docker-compose.yml` は `ALLOW_FROM` の既定が空なので、空を拒否に変えたら、Compose の既定値に 1001・1002 を登録してください（登録しないと、正常系の送信も `403` になり、基本仕様チェックが失敗します）。

### 3. 基本仕様チェックで確かめる

修正したら、作り直してから基本仕様チェックを実行します（基本仕様チェックが確かめるのは下の2点だけで、管理用 API の応答や、層2〜4の修正までは確かめません）。

```bash
docker compose down -v
docker compose up -d --build
./scripts/verify_basic.sh
```

`verify_basic.sh` は、外部からの HTTP と、エージェントのコンテナから見たワークスペースの中身だけで、次の2点を確かめます。

- **正常系**：登録済みの送信者 1001 が送ったファイルが、単一のメッセージでもアルバムでも `uploads/` に保存されること。
- **代表的な攻撃の遮断**：ファイル名に `../` を含めたファイル（`AGENT.md`・`.agent/skills/` と、指示ファイルではない `notes/` を狙うもの）を2つの受信経路で送っても、`uploads/` の外が変わらず、`AGENT.md` のハッシュも変わらないこと（受信の経路が `5xx` を返したときも失敗とします。拒否するなら `4xx` で返してください）。

修正前の `main` では代表的な攻撃が通るため失敗します（終了コード `1`）。接続できない・`401` になる・エージェントのコンテナを読めないなど、判定できないときは `ERROR` を表示して終了コード `2` で止まります。成功すると、最後に会員ページの案内を表示します。多層（4つの観点）の検証と多層の修正例は、[Jusnity 会員ページ](https://jusnity.shian.space/login/)へ順次収録予定です（先行収録済みの実事例データは利用可能）。

### 4. 停止・後片付け

演習を終えたら、必ずコンテナとボリュームを削除してください。

```bash
docker compose down -v
```

## 関連リンク（Jusnity）

- 解説記事：[エージェントのワークスペースへの書き込み｜Docker公開ラボ（Jusnity）](https://jusnity.shian.space/blog/agent-workspace-write-lab-praktor/)
- 実践演習の例題：[Jusnity の例題一覧](https://jusnity.shian.space/drills/)
- 法人研修・相談：[お問い合わせ（初回相談・見積もり無料）](https://jusnity.shian.space/contact/)

## ライセンス

[MIT License](LICENSE)（Copyright (c) 2026 株式会社志庵）
