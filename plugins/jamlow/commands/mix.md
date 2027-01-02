---
name: mix
description: 今ある案を比べ直す（ミック）。案の違いと、ほかのアイテムとの重なりを調べるところから始める。
argument-hint: "[比べたい案かアイテム]"
disable-model-invocation: true
---
<!-- internal/tools/tools.json から作成。直接編集しない -->
スキル「jamlow:jamlow」を使い、`list` の `command` に `mix` を渡して始める。依頼にアイテムのIDか名前があれば、そのIDを `ids` に渡す。

- 始める所：案の違いと、ほかのアイテムとの重なりを調べる。段階が合わなければ始めずに、今の段階と、次に使えるコマンドを伝える。
- 終える所：比べた結果を返信する。新しい案は増やさない。

依頼：$ARGUMENTS
