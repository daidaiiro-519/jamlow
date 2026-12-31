# プロダクトの構成

目的は、プロダクトの中身と使用中の技術を、人が画面の「構成」で確認できること。脆弱性の検査も、ここに書いた技術と同じ画面に表示される。

1. 実際のソース、設定、依存関係のファイルを読み、`product/structure` を作成するか、変わった部分だけを更新する。確かめていないことは書かない。
2. `parts` には、主な部分を2〜6つ書く。`links` の `path` は、両端が部分の枠に接するように書く。
3. `stack` には、用途ごとに技術を分けて書く。`version` は、依存関係のファイルにある版にする。名前は、技術の正式な名前にする。
4. `at` を今の時刻（ミリ秒）に置き換え、[page.md](page.md) の「自分で書いたデータの保存」に従って保存する。リポジトリの `docs/ARCHITECTURE.md` の構成は、次のバックアップでこのデータから作成されるので、別に書かない。値の名前は [format.md](format.md) にある。

```json
{"at":0,"style":"画面とデータベース","parts":[{"id":"page","name":"画面","role":"本の検索と予約","box":[22,30,316,46]},{"id":"db","name":"データベース","role":"貸出のデータの保存","box":[22,120,316,46]}],"links":[{"ends":["page","db"],"path":[[180,77],[180,119]]}],"stack":[{"name":"画面","list":[{"name":"TypeScript","version":"7.1","note":"画面の処理"}]},{"name":"データ","list":[{"name":"PostgreSQL","version":"18","note":"貸出のデータ"}]}]}
```

## ハーネスの構成

目的は、Claudeの作業を支えるSkill、MCP、CLI、Agent、Hookの役割と要否を、人が画面で確認でき、同じ役割の重複を見付けられること。ハーネスのアイテムで構成を変えたときと、`list` の `harness.gaps` に不一致があるときに、`product/harness` を更新する。

1. `harness.writes` があれば、先に保存する。画面に、使用中の版と不一致の件数が表示される。
2. 使用中のプラグインのSkill、Agent、Hook、MCPを読み、`parts` と `made` を、今ある物だけにする。
3. 照合するプラグインの `areas` には、`plugin`、`version`、`has`（構成図に書いたSkill、Agent、Hookの名前）を書く。`gaps` は `list` が書くため、`has` を直しても書き換えない。
4. `roles` には、種類（SkillやHook）ではなく役割ごとに、担当する機能を書く。`why` は、なくした場合に起きること。実際に役割がない機能は、削除を人に提案する。
5. 同じ内容を2か所で管理しているときだけ、2つを `places` に並べ、`why` に重複の内容、`join` に対応を書く。表示する場所や対象が違うときは、重複とせず、`join` を書かない。

```json
{"areas":[{"name":"貸出の自動化","box":[10,64,340,170],"plugin":"library-tools","version":"1.2.0","has":["lend","check_due"]}],"roles":[{"name":"延滞の防止","icon":"M14 10h20v28H14zM19 24l4 4 7-9","why":"返却日を過ぎた本に気付けない。","places":[{"name":"check_due","kind":"Hook","of":"library-tools","note":"返却日を毎日確認","auto":true}]}]}
```
