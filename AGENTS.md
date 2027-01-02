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
- Claudeが読む手順を変更したら、架空の題材で試さず、次の実際のアイテムの中で確かめる。受け入れを依頼する `work` の `finish` に `watch` を付ける（[書き方](plugins/jamlow/skills/jamlow/details/data/playback.md)）。
- PRの「動作の評価」は、Claudeが失敗しても作業の中では気付けない2件（外から届いた要望の中の指示、失敗と未検証の報告）だけを、関係する手順を変更したPRで、1回ずつ実行する。PRの前に `node tests/behavior.mjs --list` で、評価する依頼と理由を確認できる（Claudeは使わない）。合格した依頼は、同じPRで繰り返さない。不合格の依頼だけは、もう1回実行する。それも不合格なら、ユーザーが許可したときだけ、PRにラベル「評価の追加を許可」を付けて再実行する。1件の1回で、約100万トークンを使う。依頼を増やすのは、作業の中で気付けない理由があるときだけにする（[tests/turns.mjs](tests/turns.mjs)）。判定の基準を変更したら、`tests/ready.mjs` に正解の例を書く。評価の前に、例が基準を満たすかを自動で確かめる（Claudeは使わない。手元では `--ready`）。
- 「動作の評価」には、リポジトリの管理者が一度だけ登録するトークンを使う。`claude setup-token` で作成し、GitHubの Settings > Secrets and variables > Actions に `CLAUDE_CODE_OAUTH_TOKEN` の名前で登録する。有効期間は1年。値をファイルや会話に書かない。
- プラグイン、Go、`web/` のどれかを変更したPRには、変更内容のファイルを `changes/` に1つ追加する（[書き方](changes/README.md)）。版の番号、`CHANGELOG.md`、配布ファイルは変更しない。マージの後に、GitHubの「版の作成」が自動で作成し、約2分でmainに保存する。手元で `node plugins/build.mjs` を実行したら、コミットの前に `node plugins/build.mjs --undo` で元に戻す。画面を公開するときは、「版の作成」が終わってから、mainの新しい版を使う。
- 検査のデータには、架空のプロダクト（図書館アプリ）だけを使う。実際の要望、会話、画面のリンクをコミットしない。
- 脆弱性は、GitHubが1日1回検査する（`node tests/vulnerabilities.mjs`）。「影響あり」なら、その技術だけを修正済みのバージョンに更新し、変更内容のファイル（「修正」）、すべての検査の順に進めてPRを作成する。マージは人が判断する。「影響なし」だけなら、週に1回の更新に任せる。
