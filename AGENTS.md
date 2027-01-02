# Jamlow ｜ 作業の索引

最初に [共通の原則](plugins/jamlow/skills/jamlow/details/principles/common.md)、[Jamlowの原則](docs/PRINCIPLES.md)、[用語集](docs/GLOSSARY.md) を確認する。会話、画面、文書、コードでは、用語集の用語を使う。

| 作業 | 読む文書 |
|---|---|
| 構成を変更する | [ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| 画面を変更する | [DESIGN.md](docs/DESIGN.md)、[画面のソースと検査](web/page/README.md) |
| プラグインを変更する | [プラグイン](plugins/jamlow/README.md) |
| ファイルを追加する | [STRUCTURE.md](docs/STRUCTURE.md) |

- PRは下書きで作成し、修正がすべて終わってから解除する。GitHubでは、画面以外の検査はpushのたびに、画面の検査、AIレビュー、動作の評価は、下書きの解除後に動く。不合格か重要な指摘があれば、下書きに戻して直す。
- 受け入れは、最後のコミットで、検査がすべて合格し、レビューの重要な指摘（[REVIEW.md](REVIEW.md)）が0件になってから依頼する。GitHub Actionsが動かないときは、開発環境で `node tests/run.mjs --base origin/main` と `/code-review` を実行し、対象のコミットと結果をPRに書く。検査の準備は [tests/run.mjs](tests/run.mjs) の先頭にある。
- Claudeが読む内容（skillの手順、MCPの案内）を変更すると、PRの「動作の評価」が、変更に関係が深い依頼を最大3件、1回ずつ実行し、結果と使用量をPRに表示する。合格した依頼は、同じPRで繰り返さない。不合格の依頼だけは、もう1回実行し、それも不合格なら更新前と比べる。3回目からは、再実行しても動かない。ユーザーが許可したときだけ、PRにラベル「評価の追加を許可」を付けて再実行する。案と実装の両方に関わる手順を変更したPRでは、3件のうち2件分で「新しい会話での通し検証」を1回行う。記憶も指示もない会話が図書館アプリの案を作り、別の会話が続きから「受け入れ」の段階まで進める。保存されたデータだけで合否を判定する（[tests/through.mjs](tests/through.mjs)）。ほかの作業で新しい会話の検証が必要なときは、ファイルを作らずに `node tests/behavior.mjs --through --prepare` を実行し、表示されたフォルダを使う。それ以上の評価は、必要な理由があるときだけ `--only` か、GitHubでの再実行で行う。評価する依頼は、PRの前に `node tests/behavior.mjs --list` で確認できる（Claudeは使わない）。1件の依頼を1回実行すると、約100万トークンを使う。必要な評価は、人に許可を聞かずに始める。使用量が異常に多かった評価は、後の振り返りで原因を調べて改善する。選び方は [tests/turns.mjs](tests/turns.mjs) にある。行の内容と依頼の対応は `tests/behavior.mjs` の `TOPICS` に書き、対応がない行は、そのファイルを読むすべての依頼に関係すると判断する。評価を追加するか、判定の基準を変更したら、`tests/ready.mjs` に正解の例を書く。評価の前に、例をアプリに保存して基準を満たすかを自動で確かめ、満たさなければ評価を始めない（Claudeは使わない。手元では `--ready`）。ファイルを追加したら、`tests/behavior.mjs` の `READ_BY` に、そのファイルを読む依頼を書く。
- 「動作の評価」には、リポジトリの管理者が一度だけ登録するトークンを使う。`claude setup-token` で作成し、GitHubの Settings > Secrets and variables > Actions に `CLAUDE_CODE_OAUTH_TOKEN` の名前で登録する。有効期間は1年。値をファイルや会話に書かない。
- プラグイン、Go、`web/` のどれかを変更したPRには、変更内容のファイルを `changes/` に1つ追加する（[書き方](changes/README.md)）。版の番号、`CHANGELOG.md`、配布ファイルは変更しない。マージの後に、GitHubの「版の作成」が自動で作成し、約2分でmainに保存する。手元で `node plugins/build.mjs` を実行したら、コミットの前に `node plugins/build.mjs --undo` で元に戻す。画面を公開するときは、「版の作成」が終わってから、mainの新しい版を使う。
- 検査のデータには、架空のプロダクト（図書館アプリ）だけを使う。実際の要望、会話、画面のリンクをコミットしない。
- 脆弱性は、GitHubが1日1回検査する（`node tests/vulnerabilities.mjs`）。「影響あり」なら、その技術だけを修正済みのバージョンに更新し、変更内容のファイル（「修正」）、すべての検査の順に進めてPRを作成する。マージは人が判断する。「影響なし」だけなら、週に1回の更新に任せる。
