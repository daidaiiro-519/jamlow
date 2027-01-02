# Jamlowの画面

画面のソースと検査。

| すること | コマンド（`web/page/` で実行） |
|---|---|
| 準備 | `npm ci`（Node 26、Go 1.27.5）。検査には、`pip install -r tests/requirements.txt` も必要 |
| 画面の作成 | `npm run build`（`out/index.html` を作成） |
| 検査 | リポジトリの一番上で `node tests/run.mjs --only 画面 --base origin/main`（結果は `out/checks/result.html`） |

| ソース（`src/`） | 内容 |
|---|---|
| `Page.svelte` | 画面全体の枠。表示する画面を切り替える |
| `screens/` | 画面ごとのファイル。ホームは `Home.svelte`、アイテムは `Item.svelte`、受け入れの確認は `Check.svelte`。見た目もこの中に書く |
| `picture/` | 完成イメージの前に付ける見た目と部品。プラグインの `assets/parts.html` になる |
| `tokens.ts` | 色と文字の大きさ（定義は [tokens.json](../../internal/format/tokens.json)） |
| `common.css`、`design.css` | 複数の画面で使う見た目と、デザインシステム |
| `wide.css` | 幅1024px以上の横向きの画面での見た目 |
| `land.ts` | 丘と道の絵を、カードの幅に合わせて長くする計算 |
| `state.svelte.ts`、`sync.svelte.ts` | 画面のデータと、保存先との同期 |
| `link.ts` | リンクで指定されたアイテムやゴールを直接開く処理。iPhoneのウィジェットで使う |
| `go.svelte.ts`、`act.svelte.ts`、`check.svelte.ts` | 画面の移動、採用などの操作、受け入れの確認 |
| `operate.ts` | 操作の保存、再試行、元に戻す処理と、Claudeへの送信の順番（ユースケース） |
| `principles/` | 画面に表示する15の原則の、ただ1つの定義。skillの `details/principles/common.md` もここから作成する |

- 1つの画面の変更は、`screens/` の1ファイルで行う。使われていないファイルと、25KBを超えるファイルは、検査で不合格になる。
- 画面には、作成に使ったコミットの番号が入る（用語集のいちばん下）。同じコミットからは、同じファイルを作成できる。未コミットの変更があると、番号の後ろに「から変更中」が付く。
- 業務ルールは `internal/rules`（Go）で、画面の作成時にWebAssemblyに変換する。
- `node tests/run.mjs --base origin/main` で、変更前後の全画面の比較と動作の検査を実行する。
- `checks/data` は、架空のプロダクト（図書館アプリ）のデータ。実際のデータで検査するときは、`JAMLOW_DATA` にバックアップのフォルダを指定する。実際のデータはコミットしない。
- iPhoneのウィジェットで使うマスコットの絵は、`node widget.mjs` で `assets/widget/` に作成する。`widget.js` は、絵をコミットの番号で指定してGitHubから読む。絵を変えたら、コミットしてから番号を更新する。
- プラグインに入れる画面は、PRのマージの後に自動で作成する（[changes](../../changes/README.md)）。手元で試すときは、`node plugins/build.mjs` で作成する。コミットの番号の代わりに、プラグインの版を表示する。
- 「構成」のデータの関係図は、`product/structure` の成果物の `data` に保存する。スキーマの部分は、JSON Schemaから `tables.mjs` で作成する（使い方はファイルの先頭）。形式の定義を変えたら、作り直して保存する。
- 新しいプロダクトの画面には、`index.html` だけを置く。空のデータで始まる。
- 変更を先に試す画面（検証環境）を別に用意するときは、`{"formal":"正式版のリンク"}` を書いた `place.json` を、検証環境だけに置く。
