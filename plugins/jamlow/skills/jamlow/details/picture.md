# 完成イメージの作り方

完成イメージは、操作すると結果が変わるHTMLで、案の `picture` に入れる。`assets/picture.html` から作り始める。丘、マスコット、人物、端末の枠、構成図、流れは、用意した部品を使い、内容だけを書く。部品の絵や線を自分で描かない。

## プロダクトの画面

完成イメージの背景は、Jamlowの丘（`<jam-scene>`）にする。その中に置くプロダクトの画面には、丘、マスコット、緑の配色を入れず、そのプロダクト自身の見た目で作る。

- 今ある画面があれば、その背景、絵、部品、色をもとに作る。まだなければ、プロダクトの原則、文書、用途に合う色と形を決める。
- 色と形は、画面を囲む要素（`jam-phone`、`jam-window` など）に、次の名前で必ず書く。中の `button`、`.card`、`.hit`、`.jam-field`、図に使われる。`:root` に書くと、背景と図の丘も消える。ほかの色も `--own-` の名前を付ける。

| 名前 | 用途 |
|---|---|
| `--own-main` | 主な操作 |
| `--own-ink` | 文字、端末の枠 |
| `--own-paper` | 画面の背景 |
| `--own-soft` | 注目する行の面 |
| `--own-line` | ボタンと入力欄の線 |
| `--own-round` | 角の丸み（`8px` など） |

- `<jam-scene>` と `<jam-dino>` は、画面の外に置く。Jamlow自身の画面では、中にも使い、`--own-` を書かない。

## 部品

| 部品 | 表示 | 値 |
|---|---|---|
| `<jam-scene>` | Jamlowの丘の背景。中に書いた物を手前に置く | `row`：中の物を横に並べる |
| `<jam-dino>` | Jamlowのマスコット | `work`：`talk`（相談）、`build`（実装）、`check`（検証）、`show`（受け入れ待ち）、`done`（完了）。`size`：幅。`head`：顔だけ |
| `<jam-person>`、`<jam-claude>` | 人物、Claude | `name`：下に表示する名前 |
| `<jam-phone>`、`<jam-window>` | スマートフォン、PCの画面の枠。中に画面を書く | `name`：画面の名前。`jam-phone` の `size`：幅（初めは264、最大340） |
| `<jam-map>` | 構成図。場所と線は自動で決まる | 下の例を参照 |
| `<jam-flow>` | 流れ。3つまでは横、4つ以上は縦に並ぶ | `at`：今の段階（1から数える）。前の段階には完了の印が付く。すべて完了は、段階の数より1つ大きい値 |

構成図と流れの各部品は、`name`（名前）、`sub`（補足）、`art`（絵）、`new`（追加した物）を使える。中に説明を書くと、押したときに表示される。`art` は、`person`（人）、`claude`（AI）、`phone`（画面）、`data`（データ）、`file`（文書）、`server`（処理、外部のサービス）、`dino:talk`、`dino:build`、`dino:check`、`dino:show`、`dino:done` から選ぶ。

値はスクリプトで変えられる。変えると描き直される（例：`document.querySelector('jam-flow').setAttribute('at', 3)`）。

## 例

```html
<style>jam-phone{--own-main:#1f4e8c;--own-ink:#1c2b40;--own-paper:#f3f6fb;--own-soft:#dfe8f5;--own-line:#9db2cf;--own-round:8px}</style>
<jam-scene><jam-phone name="予約"><p class="hit"><b>星の図鑑</b><br><small>2人待ち</small></p><button class="main">予約する</button></jam-phone></jam-scene>

<jam-map>
 <jam-part id="user" name="来館者" art="person"></jam-part>
 <jam-area name="予約サービス">
  <jam-row>
   <jam-part id="app" name="予約の画面" art="phone">本を検索して予約する</jam-part>
   <jam-part id="desk" name="受付の画面" art="server">予約の順番を確認する</jam-part>
  </jam-row>
  <jam-part id="db" name="予約データ" art="data" new>本ごとの予約の順番を保存する</jam-part>
 </jam-area>
 <jam-link from="user" to="app"></jam-link>
 <jam-link from="app" to="db" both></jam-link>
 <jam-link from="desk" to="db"></jam-link>
</jam-map>

<jam-flow at="2"><jam-step name="返却" art="person">職員が、本のコードを読み取る</jam-step><jam-step name="順番の確認" art="server" new></jam-step><jam-step name="通知" art="phone"></jam-step></jam-flow>
```

- 構成図の1段（`jam-row`）は3つまで、線は10本までにする。`jam-area` は、まとまりを囲む枠。`jam-row` に入れない部品は、1つで1段になる。線の `both` は、両方向の矢印。未接続の部品には `off` を付ける。その部品への線は、矢印のない点線になる。
- 切り替えのボタン（`.jam-tabs`）は1段まで、数は3つまでにする。案を選ぶボタンが絵の上にあるため、段を重ねると絵が見えなくなる。変更前と変更後を比べるときに使い、画面の状態は、絵の中のボタンや入力欄を押して進める。次に押す所には `.jam-next` を付け、オレンジの枠で示す。
- 変更前と変更後の図は、変わらない部品の段と順番をそろえる。
- 名前は8文字前後にする。
- 今ある画面を変える案は、今の画面のHTMLをもとに作る。枠の部品は、新しい画面だけに使う。

## 変更前と変更後の絵

アイテムに `scope` があるとき、画面が変わる変更では、案の `change` に、変更する場所の絵を書く。画面の「変更点」に、変更前と変更後が並び、変わる部分に、名前の付いた枠が付く。人は、見るだけで、どこがどう変わるかを確かめる。

- `was` は今の画面、`now` は変更後の画面を、変更する部分とその周りだけ、同じ大きさで切り出したHTML。高さは、それぞれ360pxまでにする。操作もスクリプトも使えない。
- `scope.change` の1件ずつに、`now` の中のその部分を囲む要素を1つ作り、`data-scope="scopeと同じ文"` を付ける。`was` に同じ部分があれば、そこにも付ける。枠の上の端に名前が表示されるため、部分と部分の間を8px以上空ける。変わらない部分には、枠が付かない。
- 色と部品のクラスは、`was` と `now` で同じ物を使い、`<style>` は `was` に1回だけ書く。

```html
was: <style>.row{display:flex;gap:8px}</style><div class="card">本の一覧</div>
now: <div class="row" data-scope="検索の入力欄"><input class="jam-field" placeholder="本の名前"></div><div class="card" data-scope="本の一覧">本の一覧</div>
```

### 画面のない変更

`was` と `now` の代わりに、`scenes`（体験の絵）を書く。時間の短縮、手順の変更、保存の判定のように、画面に出ない変更で使う。絵は、値から画面が描く。文を読まなくても、何がどう変わるかが分かる絵にする。

- 使う人から見て変わる場面を、1〜3つ選ぶ。時間や件数は `bar`、誰かの状態は `rows`、合否は `marks`、ほかの物の状態は `pic` で描く。変更前と変更後で、同じ物を使う。
- 作業の前の数は見込みなので、`guess` を付ける。検証の後に測った数を、`runs/<ID>` の `inside.diff.scenes` に書く。書くまで、受け入れ待ちに進めない。
- `build`（構成の絵）は、部品、分担、データの通り道が変わるときだけ書く。変わらない部品は、同じ段に同じ名前と説明で書く。違う部品だけに、画面が色を付ける。画面が変わる変更でも、構成が変われば書く。
- 実際の内容だけを書く。文字を囲んだだけの箱と流れ図（`<jam-flow>`）は使わない。

```json
"change":{"scenes":[{"name":"検索を待つ時間","was":{"bar":{"n":9,"text":"9秒","time":true}},"now":{"bar":{"n":2,"text":"約2秒","time":true,"guess":true}}}],"build":{"name":"検索の仕組み","was":[[{"name":"検索"}],[{"name":"本の一覧","sub":"全部を読む"}]],"now":[[{"name":"検索"}],[{"name":"索引","sub":"一致する本だけ"}]]}}
```

### 検証結果の絵

画面のない結果は、`runs/<ID>` の `view` の `draw` に、測った値を書く。`do` に行った操作、`rows` に結果を1件ずつ書き、1行を次のどれか1つで描く。`points` の `line` は、行の番号（0から）。

| 結果 | 書き方 |
|---|---|
| できた、止めた、対象外 | `mark`（`ok`、`no`、`off`）と `state` |
| 時間、件数 | `bar`。目標があれば `goal` |
| 2つの物が同じか | `same` に両方の値、`sides` に比べた物の名前 |
| 操作の前と後 | `turn` に前と後の値 |

```json
"view":{"alt":"同じ本の予約","draw":{"do":"同じ本をもう一度予約","rows":[{"name":"2回目の予約","art":"data","mark":"no","state":"保存されない"},{"name":"予約の件数","turn":["1件","1件"]}]}}
```

### 部品と背景の境界

- 部品と背景のコントラスト比を3以上にする。白い面を薄い背景に置くときは、`2px solid var(--wire)` の枠を付ける。休みや対象外も、薄くせずに、線と印で表す。
- 枠は1本にし、枠のすぐ内側に別の枠を置かない。意味のない飾りの帯を付けない。
- `scripts/pictures.mjs` が、違反を直す所として表示する。

## 色と文字

文字の大きさと、図の色は [tokens.md](tokens.md) の名前で書く。`button`、`button.main`（主な操作）、`.card`、`.hit`（注目する行）、`.jam-tabs`（切り替えのボタンの並び。表示中のボタンに `aria-pressed="true"`）、`.jam-field`（入力欄）は、画面の中では `--own-` の色と形で表示される。

## 保存の前の確認

画面と同じ状態で表示するには、このskillの `assets/parts.html` を前に付けたファイルを作る。`parts.html` の内容は `picture` に入れない。

```sh
cat assets/parts.html 完成イメージ.html > 確認.html
```

次に、[screen.md](screen.md) に従い、できたファイルを検査する。ボタンで切り替わる状態も、` >> ` で指定する。

```sh
node scripts/screen.mjs --wide 320,360,390 '現在=確認.html >> .jam-tabs button:first-child' '変更後=確認.html' --beside 'ホーム=http://localhost:3000/' --sheet 並べた画像.webp
```

- 崩れと見た目の違いが0件になるまで直す。操作して結果が変わることも確認する。`--beside` には、screen.md の「ほかの画面と比べる」に従い、今の画面を指定する。今の画面がない案では付けない。
- 違いが0件になると、案の `checked` に書く `looked` が表示される。並べた画像を開いて確かめてから、`plans/<ID>` に書き、画像は `shots/<ID>` に保存する。IDは、新しいアイテムでは `propose` の後に決まる。
- PCやiPadの配置を変える案は、`--wide` を付けずに、もう一度検査する。
- 「未検証」と表示されたら、「表示は未検証」と伝える。
