---
name: live
description: 動かして確かめる（リブ）。利用者と同じ操作で、受け入れ条件を1つずつ試すところから始める。
argument-hint: "[確かめたいアイテム]"
disable-model-invocation: true
---
<!-- internal/tools/tools.json から作成。直接編集しない -->
スキル「jamlow:jamlow」を使い、`list` の `command` に `live` を渡して始める。依頼にアイテムのIDか名前があれば、そのIDを `ids` に渡す。

- 始める所：利用者と同じ操作で、受け入れ条件を1つずつ試す。段階が合わなければ始めずに、今の段階と、次に使えるコマンドを伝える。
- 終える所：結果を返信する。作り直しはしない。

依頼：$ARGUMENTS
