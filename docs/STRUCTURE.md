# ディレクトリ構成

すべてのファイルは、次のどれかの場所に置く。場所を増やすときは、この表に役割を書いてから追加する。表にない場所のファイルは、検査で不合格になる（`node tests/structure.mjs`）。

| 場所 | 役割 |
|---|---|
| `docs/` | 原則、用語集、設計、手順の文書 |
| `cmd/` | 実行ファイルの入口（Go） |
| `internal/` | 業務ルール、データの保存、MCPなどの処理（Go） |
| `web/page/` | 画面のソースと、画面の検査 |
| `plugins/` | 配布するプラグイン（skill、PC用アプリ、MCPの設定） |
| `tests/` | PC用アプリ、プラグイン、構成の検査と、検査用のデータ |
| `.github/` | GitHubで動く検査と評価、依存の更新の設定 |
| `.claude-plugin/` | プラグインの配布元の設定 |
| `.jamlow/` | 画面のデータのバックアップの保存先の設定。データは非公開のリポジトリに置く |
| `README.md` | プロダクトの紹介 |
| `CHANGELOG.md` | バージョンごとの変更内容 |
| `AGENTS.md` | AIが最初に読む索引 |
| `REVIEW.md` | 自動レビューのルール |
| `CLAUDE.md` | Claudeの入口（`AGENTS.md` を開く） |
| `LICENSE` | ライセンス |
| `SECURITY.md` | 脆弱性の報告の方法 |
| `go.mod` | Goの依存と版 |
| `go.sum` | Goの依存の照合用データ |
| `.gitignore` | Gitに保存しないファイル |
