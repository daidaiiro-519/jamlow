# 構成

```mermaid
flowchart LR
  you(["あなた"]) -->|"採用、受け入れ、要望"| page["画面<br/>Claudeのアーティファクト"]
  page <-->|"読み書き"| db[("データベース<br/>データのマスター")]
  page -->|"操作の通知"| claude["Claude<br/>会話とスレッド"]
  claude <-->|"MCPかCLI"| app["アプリ jamlow<br/>業務ルールと形式の確認"]
  claude <-->|"読み書き"| db
  claude -->|"実装"| repo["あなたのリポジトリ"]
```

| 部分 | 役割 | ソース | 技術 |
|---|---|---|---|
| 画面 | 案の比較、採用、受け入れ、要望の送信 | `web/page/` | Svelte、TypeScript、Vite |
| 業務ルール | 採用や受け入れができるかの判定。画面とアプリで同じものを使う | `internal/rules/` | Go。画面にはWebAssemblyで組み込む |
| データの形式 | すべてのデータの名前と書き方の、ただ1つの定義 | `internal/format/` | JSON Schema |
| アプリ | データを読み、変更の内容を決めて返す | `cmd/local/`、`internal/page/`、`internal/transport/` | Go、MCP |
| skill | 段階（Jam、Flow）ごとの、Claudeの手順 | `plugins/jamlow/skills/jamlow/` | Agent Skills |
| 操作ログ | 操作ごとに、出力の量、種類、失敗の有無を保存し、無駄な使用量を集計する | `plugins/jamlow/hooks/`、`cmd/local/hook.go`、`internal/waste/` | Claude Codeのhook、Go |
| バックアップ | データの保存、比較、検査 | `cmd/backup/`、`internal/backup/` | Go |
| 以前の版のデータの読み取り | 以前の版でPCに保存したデータを、画面に統合するために読み取る。変更はしない | `internal/sqlite/` | Go、SQLite |

## 採用から受け入れまで

1. 画面で案を採用すると、業務ルールが可否を判定し、データベースに保存して、Claudeに通知する。
2. Claudeは `list` でバックログを読み、実装する。形式に誤りのあるデータがあれば `list` が示し、Claudeが先に直す。結果は `store` で形式を確認してから保存する。
3. 画面に受け入れ条件ごとの結果が表示され、あなたが受け入れるか、差し戻す。

## 設計のルール

- **判断は人が行う。** 採用と受け入れは、画面での操作か、人の依頼があるときだけ保存する。
- **アプリはネットワークに接続しない。** データベースの読み書きは、Claudeがアーティファクトのツールで行う。
- **先の変更を上書きしない。** 保存は、読み取った時点の版を指定する。版が進んでいると拒否される。
- **業務ルールと形式は、1か所で定義する。** 画面の型、skillの説明、スキーマは、`node plugins/build.mjs` で定義から作成する。
- **ハーネスは薄く保つ。** 開発手法、ほかのskill、Agent、hookは、使う人が決める。Jamlowのhookは、操作ログの保存だけ。
- **技術は最新のバージョンを使う。** 追加するときも最新の安定版を選び、追加した後は週に1回のDependabotのPRで更新する。
- **規格に合うかは、実物と比べて判断する。** 検査の合格だけで判断せず、同じ規格（Agent Skillsなど）で作られた実物と、フォルダごとに比べる。
