// internal/format/format.schema.json から作成。直接変更しない。更新：node plugins/build.mjs
import type {Text,Ms,Ref,Figure,Row} from './format'

/**
 * 実際の画面か、実際の結果。shotはshots/<アイテム>の画像の名前、markは注目する範囲（%）
 */
export type View = {
  /**
   * 内容の説明
   */
  alt: Text
  /**
   * 画面の画像
   */
  shot?: string
  /**
   * 画像の大きさ
   *
   * @minItems 2
   * @maxItems 2
   */
  size?: [number, number]
  /**
   * 注目する場所
   *
   * @minItems 4
   * @maxItems 4
   */
  mark?: [number, number, number, number]
  /**
   * 文字の結果
   */
  panes?: {
    /**
     * 表示の種類
     */
    look: 'term' | 'talk' | 'files' | 'plain'
    /**
     * 行
     */
    lines: {
      /**
       * 文
       */
      t: string
      /**
       * 種類
       */
      k?: 'in' | 'bad' | 'good' | 'you' | 'new'
    }[]
    title: unknown
  }[]
} & View1
export type View1 =
  | {
      /**
       * 画面の画像
       */
      shot: string
      /**
       * 画像の大きさ
       *
       * @minItems 2
       * @maxItems 2
       */
      size: [number, number]
    }
  | {
      /**
       * 文字の結果
       */
      panes: {
        /**
         * 表示の種類
         */
        look: 'term' | 'talk' | 'files' | 'plain'
        /**
         * 行
         */
        lines: {
          /**
           * 文
           */
          t: string
          /**
           * 種類
           */
          k?: 'in' | 'bad' | 'good' | 'you' | 'new'
        }[]
        title: unknown
      }[]
    }
export type Point = {
  /**
   * 確認できたこと。その場所で確認できた事実。期待する結果の文を、そのまま繰り返さない
   */
  text: Text
  /**
   * 印の位置。画面の画像での、印の中心の位置（左からと上からの%）。説明する文字に重ならない場所にする
   *
   * @minItems 2
   * @maxItems 2
   */
  at?: [number, number]
  /**
   * 印を付ける行。文字の結果での行。0から数える
   */
  line?: number
  /**
   * 対象の文字の結果。文字の結果が2つあるときの、対象の番号。0から数える。1つだけのときは、値を入れない
   */
  pane?: number
} & Point1
export type Point1 =
  | {
      /**
       * 印の位置。画面の画像での、印の中心の位置（左からと上からの%）。説明する文字に重ならない場所にする
       *
       * @minItems 2
       * @maxItems 2
       */
      at: [number, number]
    }
  | {
      /**
       * 印を付ける行。文字の結果での行。0から数える
       */
      line: number
    }
export interface Usage {
  /**
   * 見込みのもと。内容と大きさが似た、使用量のある完了したアイテムのID。見込みは、画面がこの平均から計算する
   */
  from?: Ref[]
  /**
   * 開始時の合計。自動で計測できない環境で、get_session などで調べた、作業を始めたときの会話全体の合計
   */
  start?: number
  /**
   * 実績。使用したトークンの合計。計測した値だけを書く
   */
  used?: number
  /**
   * 会話の読み直し。usedのうち、同じ会話を読み直した量（cache_read_input_tokens）。計測した値だけを書く
   */
  reread?: number
  /**
   * 無駄な使用量。usedのうち、無駄に読み込んだトークンの推定。storeが操作ログから計算して加えるので、自分では書かない
   */
  waste?: {
    /**
     * 同じファイルの読み直し
     */
    read: number
    /**
     * 変更のない検査の繰り返し
     */
    check: number
    /**
     * 失敗した操作のやり直し
     */
    retry: number
    /**
     * 長すぎる出力の読み込み
     */
    long: number
  }
  /**
   * 一緒に実装したアイテム。実績に含まれる、ほかのアイテムのID
   */
  with?: Ref[]
  /**
   * 会話ごとの内訳。応答の回数と使用量。storeとsaveが操作ログから計算して加えるので、自分では書かない
   */
  talks?: {
    /**
     * 会話の印
     */
    id: string
    /**
     * 案の作成の回数
     */
    plan: number
    /**
     * 実装と検証の回数
     */
    build: number
    /**
     * 受け入れの後の回数
     */
    after: number
    /**
     * 使用量
     */
    used?: number
    /**
     * 会話の読み直し
     */
    reread?: number
    /**
     * GitHubでの検証
     */
    checks?: number
    /**
     * GitHubでの検証の回数
     */
    runs?: number
  }[]
  /**
   * 必要と判断した理由。いつもの2倍以上でも、減らせる原因がなかったときの理由。書き方は usage.md
   */
  needed?: string
  /**
   * 計測できない理由。合計を後からも計測できないときだけ書く。画面の「未計測」に表示される
   */
  unknown?: string
  /**
   * 超過の理由。実績が見込みを超えた理由
   */
  why?: string
  /**
   * 超過の確認。0.23までの版で保存した、見込みを超える前の確認。新しく書かない
   */
  over?: {
    /**
     * 今後の見込み。続けた場合の合計のトークン
     */
    to: number
    /**
     * 理由
     */
    why: string
    /**
     * 確認を始めた日時
     */
    at: Ms
    /**
     * 続行の日時。人が画面で「続行する」を押した日時。変更しない
     */
    ok?: Ms
  }
}
export interface Improve {
  /**
   * データの種類。根拠にしたデータ
   */
  data: '使用量' | '同じ指摘' | 'やり直し' | '止まった作業'
  /**
   * 根拠の数値
   */
  proof: Proof
  /**
   * 使用量が多い作業。listのreviewのheavyから作成した改善案だけに書く。根拠にした作業のアイテムのID
   */
  of?: Ref
  /**
   * 変更を使い始めた日時。この後に5件が完了すると、効果を確認する
   */
  since?: Ms
  /**
   * 試した内容。listのprovenから作成した改善案だけに書く。値は、provenのimproveをそのまま使う
   */
  tried?: string
}
/**
 * 最後の行が、改善の前の値
 */
export interface Proof {
  /**
   * 単位
   */
  unit: '%' | '件' | '回' | '万トークン'
  /**
   * 数値。対策の前後を比べるときだけ、2行にする
   */
  rows: Figure[]
  /**
   * 単位が % のとき、残りの部分の名前（例：新しい作業）
   */
  rest?: string
}
export interface Line {
  /**
   * 話す担当
   */
  who: 'dig' | 'jam' | 'mix' | 'flow' | 'live' | 'tune'
  /**
   * 相手。利用者に話すときは省く
   */
  to?: 'dig' | 'jam' | 'mix' | 'flow' | 'live' | 'tune'
  /**
   * セリフ
   */
  say: string
  /**
   * 様子。sad は失敗、差し戻し、分からないことがあるとき。joy はすべて終わったとき
   */
  look?: 'sad' | 'joy'
  /**
   * 話した日時
   */
  at: Ms
}
export interface Felt {
  /**
   * 話す担当
   */
  who: 'dig' | 'jam' | 'mix' | 'flow' | 'live' | 'tune'
  /**
   * 種類。good は良かった、bad はだめだった、see は気づいた
   */
  kind: 'good' | 'bad' | 'see'
  /**
   * 感想
   */
  say: string
  /**
   * 元になるデータ
   */
  data: Based
  /**
   * 話した日時
   */
  at: Ms
}
/**
 * 感想の元になるデータ。データがない感想は保存できない
 */
export interface Based {
  /**
   * データの種類。wish は要望、adopt は採用、return は差し戻し、result は検証結果、usage は使用量
   */
  kind: 'wish' | 'adopt' | 'return' | 'result' | 'usage'
  /**
   * 要望かアイテム
   */
  id: Ref
  /**
   * 条件の番号。result で、段階の感想だけに書く。0から。bad と一緒に書くと、検証の失敗として数える
   */
  accept?: number
  /**
   * 表示する文。work が書く
   */
  label?: string
}
export interface Given {
  /**
   * 番号
   */
  id: string
  /**
   * 次に変えること
   */
  say: string
}
/**
 * looked か none のどちらか1つと、uses を書く。画面のないプロダクトでは looked も none も書かない
 */
export interface Ready {
  /**
   * 今の画面との比較
   */
  looked?: Looked
  /**
   * 今の画面と比べない理由。画面が変わらない案だけに書く（例：手順だけの変更で、画面は変わらない）
   */
  none?: string
  /**
   * 学びと指摘の使い方
   */
  uses?: Use[]
}
/**
 * scripts/screen.mjs の --beside が、見た目の差が0件のときに表示した値をそのまま書く。絵を直したら、もう一度比べて書き直す
 */
export interface Looked {
  /**
   * 比べた完成イメージの画面
   */
  screens: Text[]
  /**
   * 比べた今の画面
   */
  with: Text[]
  /**
   * 比べた日時
   */
  at: Ms
  /**
   * 並べた画像
   */
  view: View
  /**
   * 依頼どおりに変えた部品。nameは部品、noteは理由
   */
  meant?: Row[]
}
export interface Use {
  /**
   * 学びか指摘のID
   */
  id: string
  /**
   * この案での使い方。案のどこで、どう使ったか。当てはまらない指摘は、その理由
   */
  how: string
}
export interface Remark {
  /**
   * 指摘の内容を表す短い名前（例：文字の小ささ）
   */
  name: string
  /**
   * 同じ内容の要望
   */
  list: Remarked[]
  /**
   * 指摘を受けて行った対策。再発したら、新しい対策を追加し、前の対策は残す
   */
  fixes?: Fix[]
  /**
   * 原則以外の対応先。プロダクトの原則にしなかった指摘の対応先。この後に同じ指摘が3件届くまで、listのproposeに含めない
   */
  to?: {
    /**
     * 種類。common：共通の原則にある　item：アイテムにした　doc：設計の文書に書いた　harness：作り方のアイテムにした
     */
    as: 'common' | 'item' | 'doc' | 'harness'
    /**
     * 対応した場所。共通の原則の文、アイテムのID、文書のパスと見出し
     */
    name: string
    /**
     * 日時
     */
    at: Ms
  }
  /**
   * 日時
   */
  at: Ms
}
export interface Remarked {
  /**
   * 要望のID
   */
  wish: Text
  /**
   * 該当する部分。要望にほかの内容も含まれるときに、この指摘に当たる部分だけを、原文のまま書く
   */
  said?: Text
}
export interface Fix {
  /**
   * 対策が使える状態になった日時
   */
  at: Ms
  /**
   * 対策の内容
   */
  text: string
}
/**
 * 受け入れ条件の1件を、実際に実行した結果
 */
export interface Run {
  /**
   * 検証した受け入れ条件の番号を、0から数えて書く
   */
  accept: number
  /**
   * 受け入れ条件のID。検証した受け入れ条件。条件の順序が変わっても、結果がずれない。書かない（store と work が付ける）
   */
  of?: string
  /**
   * 操作の種類。画面の操作は「操作」、Claudeへの依頼は「リクエスト」、値の入力は「入力」、コマンドの実行は「コマンド」
   */
  label: '操作' | 'リクエスト' | '入力' | 'コマンド'
  /**
   * 実際に行った操作を書く
   */
  act: Text
  /**
   * 受け入れ条件の「期待する結果」を、実際の値で書く。行数を「実際の結果」とそろえる
   */
  want: Text
  /**
   * 実際の結果。実行して見えた結果を、期待に合わせて書き換えずに、そのまま書く。一致したかどうかは、画面が判定する
   */
  got: Text
  /**
   * 確認した日時。実行した日時を、ミリ秒で書く
   */
  at: Ms
  /**
   * 確認の方法。どの環境で、どの方法で実行したかを書く
   */
  by: Text
  /**
   * 確認する場所
   */
  open?: {
    /**
     * 名前
     */
    name: Text
    /**
     * 場所
     */
    url: string
  }
  /**
   * 結果の取得元。結果の見出し（どこから得た結果か）
   */
  from?: Text
  /**
   * 未検証の内容。まだ検証していない内容を書く。すべて検証したときは、値を入れない
   */
  rest?: Text
  /**
   * 試すための依頼文。チャットで同じ操作を試せる文
   */
  ask?: Text
  /**
   * 表示と実際の比較。画面の表示と調査結果の比較
   */
  rows?: {
    /**
     * 名前
     */
    name: Text
    /**
     * 画面の表示
     */
    shown: Text
    /**
     * 実際の内容
     */
    real: Text
  }[]
  /**
   * 確認した画面か結果
   */
  view?: View
  /**
   * 絵で確認できること。期待する結果を満たしたことが、絵（view）のどこに表示されているか。絵の中の印と、その説明になる。絵があるときは必ず書く
   */
  points?: Point[]
}
export interface Said {
  /**
   * 発言
   */
  said: Text
  /**
   * 日時
   */
  at: Ms
  /**
   * 対象
   */
  about?: string
  /**
   * 送信した日時
   */
  sent?: Ms
  /**
   * 受信した日時
   */
  got?: Ms
  /**
   * 返信
   */
  reply?: string
  /**
   * 返信した日時
   */
  replyAt?: Ms
  /**
   * 関係するアイテム
   */
  items?: Ref[]
  /**
   * 表示した日時
   */
  shown?: Ms
  /**
   * 画面が開いた日時
   */
  page?: Ms
  /**
   * 失敗の内容
   */
  fail?: string
  /**
   * 再試行。返信が届かなかった試行。開始、かかった時間、理由、画面が一時停止していたか
   */
  tries?: {
    /**
     * 日時
     */
    at: Ms
    /**
     * かかった時間
     */
    ms: number
    /**
     * 失敗の種類
     */
    code: string
    /**
     * 画面を離れた
     */
    paused?: boolean
  }[]
  /**
   * 依頼の案
   */
  request?: string
  /**
   * 依頼した日時
   */
  handed?: Ms
  /**
   * 完了したアイテムの会話を要約した文書。要約した会話の件数。全文はバックアップの conversations/ にある
   */
  count?: number
  /**
   * 失敗の種類
   */
  code?: string
  /**
   * 会話した場所。アイテムのID、product、harness
   */
  of?: string
}
/**
 * 画面より新しい版の変更内容。list が返した writes をそのまま保存する。画面の通知と変更履歴に表示される
 */
export interface Update {
  /**
   * プラグインに入っている、最も新しい版
   */
  version: Text
  /**
   * 新しい版を作成した日時
   */
  at: Ms
  /**
   * 版ごとの変更内容。画面より新しい版だけを、新しい順に並べる
   */
  list: Version[]
  /**
   * 更新の依頼。人が画面で「更新する」を押した日時
   */
  asked?: Ms
  /**
   * 確認した日時
   */
  seen?: Ms
}
export interface Version {
  /**
   * 版
   */
  version: Text
  /**
   * 日時
   */
  at: Ms
  /**
   * 変更内容
   */
  list: {
    /**
     * 種類
     */
    kind: '追加' | '変更' | '修正'
    /**
     * 内容
     */
    text: Text
    /**
     * 画面に表示する絵の番号
     */
    art: number
  }[]
}
/**
 * 毎日の検査の結果。構成の技術スタックに表示される。書き方は security.md
 */
export interface Security {
  /**
   * 検査の開始。人が画面で「毎日の検査を開始」を押した日時。変更しない
   */
  asked: Ms
  /**
   * 検査した日時。最後に検査が完了した日時。検査できなかった日は更新しない
   */
  at?: Ms
  /**
   * 脆弱性のある技術。脆弱性がなければ空にする。修正をマージした技術は削除する
   */
  list?: Vulnerable[]
  /**
   * 確認した日時
   */
  seen?: Ms
}
/**
 * 脆弱性のある技術。1つの技術の同じバージョンの脆弱性は、1件にまとめる
 */
export interface Vulnerable {
  /**
   * 技術の名前。技術スタックにある技術は、同じ名前で書く
   */
  name: Text
  /**
   * 使用中のバージョン
   */
  version: Text
  /**
   * 修正済みのバージョン。すべての脆弱性が修正されたバージョン。まだなければ書かない
   */
  fixed?: Text
  /**
   * 影響の有無。プロダクトに影響があれば true
   */
  hit: boolean
  /**
   * 影響があるときは、使用箇所（例：本の検索で使用）。ないときは、その理由（例：配布する画面に含まれない）
   */
  why: string
  /**
   * 脆弱性の番号。次の検査で、前回の判断を引き継ぐために使う（例：GHSA-…）
   */
  ids?: Text[]
  /**
   * 自動検査。修正の後に実行した検査の結果（例：合格）
   */
  check?: string
  /**
   * 修正のプルリクエスト。検査に合格した修正があるときだけ書く。画面に「マージ」が表示される
   */
  url?: string
  /**
   * マージの依頼。人が画面で「マージ」を押した日時
   */
  merge?: Ms
}
/**
 * プロダクトの原則。「原則」の「プロダクト」に表示される。書き方は principles.md
 */
export interface Principles {
  /**
   * 原則
   */
  list: Principle[]
  /**
   * 分類。画面に表示する順に書く
   */
  groups?: {
    /**
     * 分類の名前。例：見た目
     */
    name: string
    /**
     * 分類の説明。この分類の原則で実現すること（例：迷わずに操作できる）
     */
    means: string
  }[]
}
/**
 * 原則か、その追加案。addedがなければ追加案。同時に有効な原則は10件まで
 */
export interface Principle {
  /**
   * PR-と2桁以上の番号。使用済みの番号は使わない
   */
  id: string
  /**
   * 原則。プロダクトの3つ以上の場面で、迷ったときの判断が決まる内容を、1文で書く（例：数字の意味が、見るだけで伝わる）
   */
  name: string
  /**
   * 短い名前。「変更の中身」に表示する名前（例：金額の表示）
   */
  short: string
  /**
   * groupsにある分類の名前
   */
  group?: string
  /**
   * 旧形式の説明。新しい原則は、aim、first、never、scenesに書く
   */
  text?: string
  /**
   * 実現したいこと。この原則を守ると、使う人がどうなるか
   */
  aim?: string
  /**
   * 大事にすること。2つの内容が両立しないときに、何を優先するか
   */
  first?: string
  /**
   * してはいけないこと。実現したいことが失われる行動。大事にすることの裏返しだけなら書かない
   */
  never?: string
  /**
   * 当てはまる場面。この原則で判断が決まる、プロダクトの別々の場面と、その判断（例：一覧の合計：単位を付ける）。画面には表示しない
   */
  scenes?: string[]
  /**
   * 絵。原則の内容を表すSVG。viewBoxは「0 0 160 100」、色はデザイントークンで書く
   */
  pic?: string
  /**
   * 元の指摘。remarksのID
   */
  from?: string
  /**
   * ほかの元の指摘。同じ原則にまとめた、from以外の指摘のID
   */
  also?: string[]
  /**
   * 統合する原則。今ある原則と統合する案のときに、その原則のIDを書く。追加すると、今ある原則と置き換わる
   */
  with?: string
  /**
   * 作成した日時
   */
  at: Ms
  /**
   * 追加した日時。人が画面で「原則に追加」を押した日時。Claudeは書かない
   */
  added?: Ms
  /**
   * 使用を終えた日時。人が「追加しない」を押した日時か、統合や取りやめで使わなくなった日時
   */
  off?: Ms
  /**
   * 統合された原則の、統合先のID
   */
  into?: string
}
/**
 * 1日1回の、6体の振り返り。work の playback が書く。書き方は playback.md
 */
export interface Playback {
  /**
   * 振り返った日時
   */
  at: Ms
  /**
   * 対象の終わり。この日時より前に受け入れたアイテムは、振り返り済み
   */
  until: Ms
  /**
   * 対象の日
   */
  day: Text
  /**
   * 対象のアイテム
   */
  items: Ref[]
  /**
   * 6体の感想
   */
  say: {
    /**
     * 話す担当
     */
    who: 'dig' | 'jam' | 'mix' | 'flow' | 'live' | 'tune'
    /**
     * 種類。good は良かった、bad はだめだった、see は気づいた
     */
    kind: 'good' | 'bad' | 'see'
    /**
     * 感想
     */
    say: string
    /**
     * 元になるデータ
     */
    data: Based[]
  }[]
  /**
   * 前に引き継いだ内容の結果
   */
  tried?: Next
  /**
   * 次に変えること
   */
  next?: Next
  /**
   * 終了した内容
   */
  past?: Next[]
}
export interface Next {
  /**
   * 番号
   */
  id: string
  /**
   * 引き継ぐ担当
   */
  who: 'dig' | 'jam' | 'mix' | 'flow' | 'live' | 'tune'
  /**
   * 次に変えること
   */
  say: string
  /**
   * 比べる数値。requests は応答の回数、tokens は使用量、runs はGitHubでの検証の回数、checks はその使用量、returns は差し戻し、failures は検証の失敗
   */
  measure: 'requests' | 'tokens' | 'runs' | 'checks' | 'returns' | 'failures'
  /**
   * 変える前の平均
   */
  base: number
  /**
   * 決めた日時
   */
  at: Ms
  /**
   * 試した作業
   */
  tries?: Trial[]
  /**
   * 取り消した日時
   */
  off?: Ms
  /**
   * 試した結果。improve は効果あり、none は効果なし、off は取り消し
   */
  how?: 'improve' | 'none' | 'off'
}
export interface Trial {
  /**
   * アイテム
   */
  id: Ref
  /**
   * できたか
   */
  ok: boolean
  /**
   * 感想
   */
  say: string
  /**
   * 数値。work が計算する。データがなければ書かない
   */
  n?: number
}
export interface Me {
  /**
   * セッションに表示する名前。なければ「あなた」
   */
  name?: string
  /**
   * 表示するアイコン。github はGitHubのアイコン、photo は選んだ写真、drawing はイラスト
   */
  use: 'github' | 'photo' | 'drawing'
  /**
   * GitHubのアイコン。透明な部分を残すため、受け取った形式のまま保存する
   */
  github?: string
  /**
   * 選んだ写真
   */
  photo?: string
  /**
   * 日時
   */
  at: Ms
}
export interface Device {
  /**
   * 端末
   */
  name: Text
  /**
   * 画面の大きさ
   */
  size: string
  /**
   * 画面の版
   */
  commit: string
  /**
   * 検査した日時
   */
  at: Ms
  /**
   * 表示までの時間（ミリ秒）
   */
  load: number
  /**
   * 検査の時間。検査で待たせた時間（ミリ秒）
   */
  cost: number
  /**
   * エラー
   */
  errors: string[]
  /**
   * 画面ごとの結果
   */
  screens: {
    [k: string]: Screen
  }
}
export interface Screen {
  /**
   * 画面
   */
  name: Text
  /**
   * 問題
   */
  bad: Bad[]
}
export interface Bad {
  /**
   * 種類
   */
  kind: 'out' | 'button'
  /**
   * 場所
   */
  name: Text
  /**
   * 問題の内容
   */
  why: Text
}
/**
 * 1つの対象に起きたイベント
 */
export interface Events {
  /**
   * イベント。IDは「日時-種類」
   */
  list: {
    [k: string]: Event
  }
  /**
   * 開始時の内容。イベントの保存を始めたときの、文書ごとの内容の符号
   */
  start?: {
    [k: string]: string
  }
  /**
   * 保存中の操作。画面で保存している途中の操作。最後まで保存すると、なくなる
   */
  pending?: Pending | null
}
/**
 * 1回の操作
 */
export interface Event {
  /**
   * 日時
   */
  at: Ms
  /**
   * 操作の種類。判定には、表示の文ではなく、この値を使う
   */
  kind: string
  /**
   * 操作した人
   */
  by: 'person' | 'claude'
  /**
   * 操作した場所。page は画面の操作、chat は会話での依頼
   */
  via?: 'page' | 'chat'
  /**
   * 対象
   */
  of?: string
  /**
   * 案
   */
  plan?: string
  /**
   * 内容
   */
  said?: string
  /**
   * 理由
   */
  reason?: string
  /**
   * 段階
   */
  step?: string
  /**
   * 満たさなかった条件
   */
  failed?: string[]
  /**
   * 同じ操作で決まった、ほかのアイテム
   */
  also?: Related[]
  /**
   * 変更した文書
   */
  changes?: Changed[]
  /**
   * イベントの符号
   */
  mark?: string
}
/**
 * 同じ操作で決まった、ほかのアイテム
 */
export interface Related {
  /**
   * アイテム
   */
  id: string
  /**
   * 種類
   */
  kind: string
  /**
   * 案
   */
  plan?: string
  /**
   * 内容
   */
  said?: string
}
/**
 * 操作で変わった文書
 */
export interface Changed {
  /**
   * 文書
   */
  path: string
  /**
   * 変更前の符号
   */
  from?: string
  /**
   * 変更後の符号
   */
  to?: string
  /**
   * 変わった値
   */
  fields?: Altered[]
}
/**
 * 変わった値。絵は、変わったことだけを残す
 */
export interface Altered {
  /**
   * 名前
   */
  name: string
  /**
   * 変更前
   */
  was?: string | number | boolean | null
  /**
   * 変更後
   */
  now?: string | number | boolean | null
}
/**
 * 画面で保存している途中の操作
 */
export interface Pending {
  /**
   * ID
   */
  id: string
  /**
   * Claudeに送る文
   */
  text?: string
  /**
   * イベント
   */
  event: Event
  /**
   * 残りの保存
   */
  writes: {
    [k: string]: never
  }[]
}
