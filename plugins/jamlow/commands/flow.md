---
name: flow
description: 採用した案を作り、テストをすべて通す（フロウ）。採用した内容と、変えない範囲を読むところから始める。
argument-hint: "[採用したアイテム]"
disable-model-invocation: true
---
<!-- internal/tools/tools.json から作成。直接編集しない -->
スキル「jamlow:jamlow」を使い、`list` の `command` に `flow` を渡して始める。依頼にアイテムのIDか名前があれば、そのIDを `ids` に渡す。

- 始める所：採用した内容と、変えない範囲を読む。段階が合わなければ始めずに、今の段階と、次に使えるコマンドを伝える。
- 終える所：検証まで続け、受け入れるかどうかを人に聞く。

依頼：$ARGUMENTS
