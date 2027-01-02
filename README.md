# Jamlow

![Jamlow。もっと、プロダクトの話をしよう。](docs/images/screens.png)

Claudeと話しながら、プロダクトを作るためのプラグインです。作る前に完成イメージで案を比べ、採用した案だけを実装し、結果を確かめて受け入れます。

| 進め方 | あなたがすること | Claudeがすること |
|---|---|---|
| **Jam** 案を考える | 困りごとを話す。案を1つ採用する | アイテム、完成イメージ、受け入れ条件を作成 |
| **Flow** 任せて進める | 結果を確かめて、受け入れる | 実装し、条件を1件ずつ検証 |

## 始める

Claudeの有料プラン（Pro、Max、Ultra、Team、Enterprise）が必要です。[アーティファクト](https://code.claude.com/docs/en/artifacts#availability)に画面を作成するためです。

1. [claude.ai の「プラグイン」](https://claude.ai/customize/plugins)で、`daidaiiro-519/jamlow` をマーケットプレイスとして追加し、`jamlow` を有効にします。PCのClaude Codeだけで使うときは、次の2つを実行します。

   ```
   /plugin marketplace add daidaiiro-519/jamlow
   /plugin install jamlow@jamlow
   ```

2. 作りたいプロダクトの会話で、次の文を送ります。

> Jamlowを導入してください。

画面の作成から最初のアイテムの追加まで、Claudeが進めます。画面とデータは、あなたのClaudeのアカウントに作成され、開けるのはあなただけです。

WindowsかLinux（x64）のClaude Codeと、クラウドのClaude Codeで動作します。

導入できないときや、ほしい機能があるときは、[GitHubの送信フォーム](https://github.com/daidaiiro-519/jamlow/issues/new/choose)で知らせてください。英語でも送信できます。

## もっと知る

| 文書 | 内容 |
|---|---|
| [共通の原則](plugins/jamlow/README.md#共通の原則) | AIと共創する15の原則（[絵で見る](docs/images/principles.png)）と、設計や検証などの種類ごとの原則 |
| [PRINCIPLES.md](docs/PRINCIPLES.md) | Jamlowだけの原則 |
| [ARCHITECTURE.md](docs/ARCHITECTURE.md) | 構成と、データの流れ |
| [DESIGN.md](docs/DESIGN.md) | 画面のデザインシステム |
| [GLOSSARY.md](docs/GLOSSARY.md) | 用語集 |
| [STRUCTURE.md](docs/STRUCTURE.md) | ディレクトリ構成 |
| [SECURITY.md](SECURITY.md) | 脆弱性の報告の方法 |

[MITライセンス](LICENSE)
