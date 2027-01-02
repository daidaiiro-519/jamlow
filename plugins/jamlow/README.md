# Jamlowプラグイン

普段の言葉で依頼すると始まります。始める担当を自分で決めたいときは、6体のコマンドを使います。

## 全体の図

<!-- jamlow:picture internal/tools/tools.json から作成。直接編集しない -->

```mermaid
flowchart TB
  you["<b>あなた</b><br>普段の言葉か、コマンドで依頼する<br>採用と受け入れを判断する"]
  commands["<b>コマンド</b><br>/dig /jam /mix /flow /live /tune<br>始める担当と、終える所"]
  skill["<b>スキル /jamlow</b><br>段階を調べて、担当を決める"]
  members["<b>担当の文書</b><br>ディゴ、ジャム、ミック、フロウ、リブ、チュン<br>段階の進め方と完了条件"]
  principles["<b>原則</b><br>AIとの共創、考え方、設計、セキュリティ、検証、デザインシステム<br>担当に関係する種類が届く"]
  tools["<b>ツール 11個</b><br>MCPとCLIで同じ動作<br>変更の内容を決め、形式を確かめる"]
  hooks["<b>hook 6種類</b><br>記録と、会話の要約の後の復元"]
  page["<b>画面のデータ</b><br>バックログと、変更の記録"]
  you --> commands --> skill
  you --> skill
  skill --> members --> tools --> page
  principles --> members
  hooks --> members
  page --> you
```

### コマンド

| コマンド | 担当 | すること | 受け取る物 | 終える所 |
|---|---|---|---|---|
| `/dig` | [ディゴ](skills/jamlow/details/members/dig.md) | 困りごとを整理する | 誰が何に困っているかと、変える範囲 | 「要望の確認」だけを行う。案は作らない |
| `/jam` | [ジャム](skills/jamlow/details/members/jam.md) | 案を作る | 2つ以上の案、完成イメージ、おすすめ | 案の比較まで続け、採用するかどうかを人に聞く |
| `/mix` | [ミック](skills/jamlow/details/members/mix.md) | 今ある案を比べ直す | 違い、おすすめ、まとめ方 | 比べた結果を返信する。新しい案は増やさない |
| `/flow` | [フロウ](skills/jamlow/details/members/flow.md) | 採用した案を作り、テストをすべて通す | 動く物と、条件ごとの結果 | 検証まで続け、受け入れるかどうかを人に聞く |
| `/live` | [リブ](skills/jamlow/details/members/live.md) | 動かして確かめる | 条件ごとの結果と、受け入れる内容 | 結果を返信する。作り直しはしない |
| `/tune` | [チュン](skills/jamlow/details/members/tune.md) | 作業を振り返り、作り方を直す | 一番効く直し方の案 | 案を示し、採用するかどうかを人に聞く。プロダクトの機能は変えない |

`/jamlow` は、どれを使うか迷ったとき、「続きから」、導入、脆弱性の検査に使います。普段の言葉でも、同じ段階から始まります。採用と受け入れは、コマンドでは進みません。

### フォルダ

| 場所 | 内容 | 変更するとき |
|---|---|---|
| [commands/](commands/) | 6体のコマンド | コマンドの言葉と終わる所は `internal/tools/tools.json` を変更する |
| [hooks/](hooks/) | 会話の節目に自動で動く処理の登録 | 処理は `cmd/local/` に書く |
| [skills/jamlow/](skills/jamlow/) | スキルの入口（`SKILL.md`） | 判断の基準は `skill.json` を変更し、`SKILL.md` を作り直す |
| [skills/jamlow/details/members/](skills/jamlow/details/members/) | 6体の進め方と完了条件 | 段階の手順は、ここだけに書く |
| [skills/jamlow/details/principles/](skills/jamlow/details/principles/) | 共通の原則の一覧と、プロダクトの原則の扱い | 一覧は `web/page/src/principles/` を変更する |
| [skills/jamlow/details/pictures/](skills/jamlow/details/pictures/) | 文章、絵、画面の作り方と確かめ方 | 見せる物の書き方 |
| [skills/jamlow/details/data/](skills/jamlow/details/data/) | 画面のデータの読み書き | 値の形式は `internal/format/format.schema.json` を変更する |
| [skills/jamlow/details/setup/](skills/jamlow/details/setup/) | 導入、脆弱性の検査、GitHubの要望 | 段階を始めない依頼の手順 |
| [skills/jamlow/references/](skills/jamlow/references/) | 種類ごとの原則と、場面の例 | `internal/guide/guide.json` を変更する |
| [skills/jamlow/schemas/](skills/jamlow/schemas/) | Claudeが書くデータの形式 | `internal/format/format.schema.json` を変更する |
| [skills/jamlow/assets/](skills/jamlow/assets/) | 画面、完成イメージの土台、ウィジェット | 画面は `web/page/` を変更する |
| [skills/jamlow/scripts/](skills/jamlow/scripts/) | PC用アプリ（ツール、CLI、hook）と、絵と画面の検査 | アプリは `cmd/local/` と `internal/` を変更する |
| [skills/jamlow/evals/](skills/jamlow/evals/) | 動作の評価に使う依頼 | 依頼と判断の基準を1件ずつ |

### ツール

MCPの `list` は、CLIでは `jamlow list` です。引数と結果は同じです。断ったときは失敗になり、足りない値と次の操作を返します。

| ツール | すること |
|---|---|
| `list` | バックログを読む |
| `press` | 人の判断を記録する |
| `propose` | アイテムを追加する |
| `compare` | ほかのアイテムとの照合を記録する |
| `work` | 作業の段階を進める |
| `store` | 自分で書いたデータを確かめる |
| `save` | 受け入れや採用の後の更新とバックアップを、1回で行う |
| `restore` | バックアップから続ける |
| `connect` | 画面に接続する |
| `widget` | ウィジェットのデータを合わせる |
| `import` | PCのデータを画面に統合する |

ツールとコマンドの言葉、入力、読むデータは、`internal/tools/tools.json` だけを変更します。MCPとCLIの説明、この図と表は、そこから作成します。

### hook

| 動くとき | すること |
|---|---|
| 時間のかかる処理の前 | 次に続ける時刻か、待つ物の記録を求める |
| 操作の後 | 使用量を記録し、スキルを始めたときに、前回のバックログと原則を入れる |
| 操作の失敗の後 | 失敗を記録する |
| 応答を終えるとき | 残った記録と振り返りを求める |
| 会話の要約の前 | 要約の時刻を記録する |
| 会話の要約の後 | 担当の文書、採用した範囲と条件、使った原則を戻す |

<!-- /jamlow:picture -->

## 追加と更新

このリポジトリを、Claudeのプラグインの画面（claude.ai/customize/plugins）でマーケットプレイスとして追加し、自動の同期を有効にします。mainブランチにマージすると、約2分で新しい版が自動で作成され、その後に開いた会話から新しい版になります。プラグインのファイルだけが取得されます。

- バックログは、リポジトリごとの `.jamlow/page.json` で決まります。複数のリポジトリがあるフォルダ（クラウドなど）では、画面のあるリポジトリの名前とリンクを `list` が返します。
- PC用アプリ（Linux x64とWindows x64）は `skills/jamlow/scripts/` にあります。インストールは不要です。
- 画面は `skills/jamlow/assets/page/` にあります。導入と、新しい版への更新に使います。
- iPhoneのウィジェットは `skills/jamlow/assets/widget/` にあります。
- Goか `web/` を変更したら、`node plugins/build.mjs` で、画面、PC用アプリ、スキーマ、用語集とMCPのツールの一覧を作成して試します。スキーマ、用語集、形式の説明はコミットし、画面、PC用アプリ、MCPのツールの一覧は、`node plugins/build.mjs --undo` で元に戻します。
- プラグインを変更したら、変更内容のファイルを [changes](../../changes/README.md) に追加します。版の番号、変更履歴、配布ファイルは、マージの後に自動で作成されます。

変更を試すときは、次のコマンドで起動します。

```
claude --plugin-dir plugins/jamlow
```

## 共通の原則

**もっと、プロダクトの話をしよう。**

私たちは、アジャイルソフトウェア開発宣言とその背後にある原則を土台に、AIとともにプロダクトを育てるための約束を、15の原則に定めています。

| まとまり | 原則 |
|---|---|
| 目的と役割：何のために、誰が何をするか | 1〜5 |
| 一緒に考える：人とAIが同じものを見て話す | 6〜10 |
| 試して、良くする：届けた結果から学び、作り方も見直す | 11〜13 |
| 気持ちよく専念する：考える時間と、楽しさを守る | 14〜15 |

15の原則と、判断の場面ごとの原則を、次の6種類に分けています。どのプロダクトでも、Claudeは次の原則で判断します。段階を始めると、担当に関係する種類の原則が届きます。プロダクトごとの原則は、そのプロダクトの画面と `docs/PRINCIPLES.md` にあり、食い違うときは、そちらを優先します。

<!-- jamlow:guide internal/guide/guide.json から作成。直接編集しない -->

| 種類 | 原則 | 場面の例 |
|---|---|---|
| [AIとの共創](skills/jamlow/details/principles/common.md) | 1. 利用者に届ける価値を起点にする<br>2. 人の創造力を引き出す<br>3. AIはチームの一員として伴走する<br>4. AIが気持ちよく動ける環境を作る<br>5. 人が決め、結果に責任を持つ<br>6. 対話から、ともに価値を生み出す<br>7. イメージで理解し、発想を広げる<br>8. 重複や食い違いに気づき、整理する<br>9. プロダクトの中身まで理解する<br>10. 共通の用語で、プロダクトを語る<br>11. 小さく形にし、確かめ、学ぶ<br>12. プロダクトと作り方をともに育てる<br>13. 原則を理解し、柔軟に実践する<br>14. 人の集中を、プロダクトに向ける<br>15. 無理なく、創ることを楽しみ続ける | 11件 |
| [考え方](skills/jamlow/references/principles/thinking.md) | 物ではなく、目的から考える<br>具体と抽象を行き来する<br>うまくいかない場面まで考える<br>必要な分だけを、使える単位で作る | 16件 |
| [設計](skills/jamlow/references/principles/design.md) | 単純に作り、必要になったら変える<br>一緒に変わる物は、1か所にまとめる<br>守る条件は、データを変える所で守る<br>止まる、遅れる、2回届く前提で作る<br>外の都合を、内側に持ち込まない | 24件 |
| [セキュリティ](skills/jamlow/references/principles/security.md) | 許すことを書き、ほかは断る<br>外から来た物は、確かめるまで信じない<br>必要のない情報は、持たない | 6件 |
| [検証](skills/jamlow/references/principles/checking.md) | 形式は、機械で毎回同じに確かめる<br>意味は、作っていない目で実物から確かめる<br>損の大きい所ほど、厚く確かめる | 8件 |
| [デザインシステム](skills/jamlow/references/principles/look.md) | 同じ役割は、同じ見た目と動きにする<br>だれでも使えることを、先に満たす | 3件 |

<!-- /jamlow:guide -->

## バックアップと復元

Claudeは、採用、受け入れ、実装の完了のたびに、画面のデータをプロダクトのリポジトリに保存します。画面がなくなっても、リポジトリを開いて「続きから」と依頼すると、最後に保存した内容の画面で続けられます。

| 保存する内容 | 非公開のプロダクト | 公開のプロダクト |
|---|---|---|
| 画面のデータ | `.jamlow/data/` | 最初に1回だけ聞いた、非公開のリポジトリ |
| 保存先の設定 | `.jamlow/backup.json` | `.jamlow/backup.json` |
| 原則の文書 | `docs/PRINCIPLES.md` | `docs/PRINCIPLES.md` |
| 構成の文書 | `docs/ARCHITECTURE.md` | `docs/ARCHITECTURE.md` |

skillを使い始めたとき、hookが、最後に保存したバックログ（完了していないアイテム）と原則を会話に入れます。会話が要約されたときは、作業中の段階の、担当の文書を入れます。作業中のアイテムがあると、5分以上かかる処理の前と、応答を終えるときに、予定の時刻か待つ物の記録を1回だけ求めます。作業の振り返りが残っているときも、応答を終えるときに1回だけ求めます。リポジトリに保存したデータだけを読み、外部には送信しません。

文書の `jamlow:` の印の間は、データから作成します。印の外に人が書いた内容は変更しません。

## 操作ログ

画面のあるプロジェクトでは、Claudeの操作ごとに、hookが次の値をPC（クラウドではその環境）に保存します。作業を完了したときに、無駄な使用量の集計に使います。最後の操作から30日が過ぎた操作ログは、削除されます。

- 保存する値：時刻、種類、出力の量（トークンの推定）、読み取った行の範囲、失敗の有無、同じ対象かどうかを比べるための符号。
- 保存しない値：会話、ファイルの名前と中身、コマンド、出力。符号は環境ごとの鍵で作成し、符号から元の内容は読み取れません。
- 場所：Linuxは `~/.cache/jamlow/operations/`、Windowsは `%LocalAppData%\jamlow\operations\`。

| 無駄の種類 | 数える操作 |
|---|---|
| 同じファイルの読み直し | 変わっていないファイルの、読み取り済みの行を、同じ会話でもう一度読む。会話の要約の後の読み直しは含めない |
| 変更のない検査の繰り返し | 変更も人の発言もない間に、同じコマンドを実行し、数字以外は同じ結果になる |
| 失敗した操作のやり直し | 失敗した操作を、もう一度行う。変更の後の検査は含めない |
| 長すぎる出力の読み込み | 1回の出力の、1万トークンを超えた部分 |

無駄な出力は、その後の応答のたびに読み直されるので、その回数を掛けて計算します。文字数からの推定のため、画面では「約」を付けます。

## 変更

スキルの定義は[skill.json](skills/jamlow/skill.json)です。変更するときは、このファイルと `details/` を編集し、agents-skills-creator（未公開）の `render` で `SKILL.md` を作成し、`check` の違反を0件にします。`SKILL.md` は直接編集しません。動作にagents-skills-creatorは不要です。

Claudeが読む手順を変更したときは、次の実際のアイテムの中で、期待どおりに動くかを確かめます。作業の中では気付けない2件（外から届いた要望の中の指示、失敗と未検証の報告）だけは、関係する手順を変更したPRで、架空のプロジェクトを使って評価します。評価する理由、結果、使用量はPRに表示します。依頼と判断の基準は[評価シナリオ](skills/jamlow/evals/scenarios)にあります。

初めて使うときは、「Jamlowを導入してください」と依頼します。手順は[setup.md](skills/jamlow/details/setup/setup.md)です。
