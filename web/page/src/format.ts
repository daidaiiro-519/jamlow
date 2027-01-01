// internal/format/format.schema.json から作成。直接変更しない。更新：node plugins/build.mjs
import type {Remark,Said,Update,Security,Principles,Playback,Me,Device,Usage,Line,Felt,Given,Run} from './format-run'
import type {Goal,Structure,Scenes,Mix,Shown,Made} from './format-goal'

export type Text = string
/**
 * 日時（ミリ秒）
 */
export type Ms = number
/**
 * アイテムのID
 */
export type Ref = string
export type Indexes = number[]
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
export type Log = Past[]
/**
 * アーティファクトのデータベースにあるコレクションと、1文書の形式。properties の名前が、コレクションの名前。版は x-version。
 */
export interface Data {
  /**
   * アイテム。idは接頭辞と2桁以上の番号（例：P-18、H-01）。接頭辞はプロダクトごとに1つ。対象はkindで判別する
   */
  items?: {
    [k: string]: Item
  }
  /**
   * 案と受け入れ条件。アイテムの案、受け入れ条件、完成イメージ。idはアイテムと同じ
   */
  plans?: {
    [k: string]: Plan
  }
  /**
   * ステータス。採用、実装、受け入れの状況。idはアイテムと同じ
   */
  answers?: {
    [k: string]: Answer
  }
  /**
   * 要望の原文
   */
  wishes?: {
    [k: string]: Wish
  }
  /**
   * 同じ指摘。同じ内容の指摘をまとめたデータ。要望を保存したときに、過去の要望と意味を比べて追加する。対策の前後の回数は、日時から画面が集計するため、保存しない
   */
  remarks?: {
    [k: string]: Remark
  }
  /**
   * アイテムごとの検証結果
   */
  runs?: {
    [k: string]: Runs
  }
  /**
   * 画面での会話
   */
  talk?: {
    [k: string]: Said
  }
  /**
   * 優先順位。文書は now の1件
   */
  order?: {
    /**
     * 今の順序
     */
    now?: Order
  }
  /**
   * ゴール。productはプロダクトゴール、harnessは作り方のゴール。達成状況はアイテムのステータスから求めるため、保存しない
   */
  goals?: {
    /**
     * プロダクトのゴール
     */
    product?: Goal
    /**
     * 作り方のゴール
     */
    harness?: Goal
  }
  /**
   * 旧形式。原則はJamlowで共通のため、画面のソース（src/principles）に含む。画面は、このデータを使用しない
   */
  principles?: {
    /**
     * プロダクト
     */
    product?: {
      /**
       * リポジトリと照合した日時
       */
      at: Ms
      /**
       * 元の文書
       */
      source: Text
      /**
       * 内容
       */
      list: {
        /**
         * 内容
         */
        text: Text[]
        title: unknown
      }[]
      title: unknown
    }
  }
  /**
   * structureはプロダクトの構成。実際のソースと照合した内容だけを書き、atは照合した日時。pageは、画面を作成したプラグインの版。nowは旧形式で、画面は使用しない。securityは、使用中の技術の脆弱性の検査の結果。principlesは、このプロダクトの原則と追加案。reviewは、作業のデータからの改善案と効果。playbackは、6体の振り返り。scenesは、できることを使う場面で分けた「今のプロダクト」。widgetは、iPhoneのウィジェットの場所と、表示している内容。productsは、このプロダクトの名前と、ほかのプロダクトの画面
   */
  product?: {
    /**
     * プロダクトの構成
     */
    structure?: Structure
    /**
     * ハーネスの構成
     */
    harness?: Structure
    /**
     * 画面の版。プラグインの画面を作成、更新したときに保存する。PC用アプリが、新しい版の画面があるかを判定する
     */
    page?: {
      /**
       * 画面を作成したプラグインの版
       */
      version: Text
      /**
       * 日時
       */
      at: Ms
    }
    /**
     * 新しい版
     */
    update?: Update
    /**
     * 脆弱性の検査
     */
    security?: Security
    /**
     * 原則
     */
    principles?: Principles
    /**
     * 改善案
     */
    review?: Review
    /**
     * アイコンの取得の依頼。人が画面で「GitHubのアイコン」を押した印。画像は含まない。取得したら削除し、取得できなければ理由を why に書く
     */
    icon?: {
      /**
       * 依頼した日時
       */
      asked: Ms
      /**
       * 取得できない理由。取得できなかった理由。画面に表示される
       */
      why?: string
    }
    /**
     * iPhoneのウィジェットを使うプロダクトだけに保存する。atとshownは、ツールが返すwritesで保存する。自分で書かない
     */
    widget?: {
      /**
       * ウィジェットのリンク
       */
      link: string
      /**
       * このプロダクトのJamlowの画面のリンク。ウィジェットの行を押すと、この画面が開く
       */
      page: string
      /**
       * 公開した日時
       */
      at?: Ms
      /**
       * 表示中の内容。ウィジェットに表示しているアイテムのIDとステータス
       */
      shown?: string[]
    }
    /**
     * 登録したプロダクト。人がJamlowの画面を2つ以上使うときだけ保存する。画面の切り替えのボタンと、ウィジェットで選べるプロダクトになる
     */
    products?: {
      /**
       * プロダクト名。このプロダクトの名前。ほかのプロダクトと違う名前にする
       */
      name: string
      /**
       * ほかのプロダクト
       *
       * Items: プロダクト
       */
      others: {
        /**
         * プロダクト名
         */
        name: string
        /**
         * 画面のリンク
         */
        page: string
      }[]
    }
    /**
     * 場面
     */
    scenes?: Scenes
    /**
     * プレイバック
     */
    playback?: Playback
  }
  /**
   * 採用待ちのアイテムの、まとめて検討する組み合わせ。Claudeが照合のときに見つけて追加し、人の操作はstateに保存する
   */
  mixes?: {
    [k: string]: Mix
  }
  /**
   * 画面の画像。アイテムごとの実際の画面
   */
  shots?: {
    [k: string]: {
      [k: string]: string
    }
  }
  /**
   * プロダクトの今の画面。画像1件に1つで、idはアイテムのIDと画面の名前（例：P-12-search）。最も新しく受け入れたアイテムの画像を「今のプロダクト」に表示する
   */
  screens?: {
    [k: string]: Shown
  }
  /**
   * PCから統合したデータ。PC用アプリが、画面との統合の前に保存していたデータ。1行ずつそのまま保存し、変更しない。idは連番
   */
  imports?: {
    [k: string]: {
      /**
       * 日時
       */
      at: Ms
      /**
       * 内訳
       */
      rows: {
        /**
         * 保存元。保存していたファイル
         */
        in: 'product' | 'harness' | 'relay'
        /**
         * 種類
         */
        table: 'events' | 'reviews' | 'notes' | 'selection'
        /**
         * 番号
         */
        key: string
        /**
         * 版
         */
        version?: number
        /**
         * 種類
         */
        kind?: string
        /**
         * 内容
         */
        payload: string
        /**
         * 日時
         */
        at?: string
      }[]
    }
  }
  /**
   * 作業中の段階。idは、アイテムと要望はそのID、ゴールの案は product か harness。作業が終わったら削除する
   */
  doing?: {
    [k: string]: Doing
  }
  /**
   * あなたの表示。この画面を使う人の、セッションでの表示。idは me の1件。本人の画像と名前なので、バックアップにも文書にも保存しない
   */
  person?: {
    /**
     * あなた
     */
    me?: Me
  }
  /**
   * 検証環境を開いた端末の検査の結果。idは端末の種類
   */
  device?: {
    [k: string]: Device
  }
}
/**
 * バックログに追加する1件。実現する内容と、解決する課題を書く
 */
export interface Item {
  /**
   * 対象。使う人に届く変更は product、作り方（AIの設定、テスト、設計の整理、進め方）の改善は harness
   */
  kind: 'product' | 'harness'
  /**
   * 課題。今、誰が、何に困っているかを1文で書く。解決策は書かない
   */
  trouble: Text
  /**
   * 優先順位の理由。ほかのアイテムより先か後に取り組む理由を書く
   */
  rank: Text
  /**
   * 絵の番号
   */
  art?: number
  /**
   * 追加した日時
   */
  at: Ms
  /**
   * 元の要望
   */
  from?: Source[]
  /**
   * Claudeが補った内容
   */
  added?: string
  /**
   * 訂正の依頼
   */
  fix?: string
  /**
   * 優先を依頼した日時
   */
  want?: Ms
  /**
   * 案が完成した日時
   */
  madeAt?: Ms
  /**
   * 確認した日時
   */
  seen?: Ms
  /**
   * 重複
   */
  over?: Over[]
  /**
   * 矛盾
   */
  against?: Against[]
  /**
   * 統合先
   */
  merged?: {
    /**
     * 統合先
     */
    into: Ref
    /**
     * 種類
     */
    kind: 'in' | 'out'
    /**
     * 理由
     */
    why: Text
    /**
     * 日時
     */
    at: Ms
  } | null
  /**
   * 取り込んだ内容
   */
  took?: Taken[]
  /**
   * 重複の照合。重複を照合した相手のid。値は、照合したときの両方の内容（タイトル、課題、受け入れ条件）から作る符号（compare.py）。内容が変わると、照合が必要になる
   */
  compared?: {
    [k: string]: string
  }
  /**
   * 変更する範囲。変わる部分は、変更前と変更後の絵で名前が付く。変えない部分は、Claudeが実装の後に確かめる
   */
  scope?: Scope
  /**
   * 使用量
   */
  usage?: Usage
  /**
   * 再開を依頼した日時
   */
  asked?: Ms
  /**
   * 止まった段階。再開を依頼したときに、作業が止まっていた段階。画面が書く
   */
  stage?: string
  /**
   * 完了を待つアイテム。実装に、そのアイテムの結果が必要なときだけ書く。全部の受け入れで、実装の開始がClaudeに依頼される。同じ場所を変更するだけなら書かず、並行で進める
   */
  after?: Ref[]
  /**
   * 人が判断する開始の条件。アイテムの完了では決まらない条件と、人が開始を止めたとき。人がすることを1文で書く。「あなたの操作待ち」に、「開始する」と一緒に表示される
   */
  until?: string
  /**
   * 改善案の根拠。作業のデータから作成した改善案だけに書く。書き方は usage.md
   */
  improve?: Improve
  /**
   * 6体のセリフ。終わった作業の会話の、最後の24個。work が書く
   */
  lines?: Line[]
  /**
   * 担当の感想。段階の終わりの感想。work の felt が書く
   */
  felt?: Felt[]
  /**
   * 引き継いだ内容。前の振り返りの「次に変えること」。work が書く
   */
  given?: Given
  title: unknown
}
export interface Source {
  /**
   * 要望のID
   */
  wish: string
  /**
   * 該当する部分
   */
  part?: string
}
export interface Over {
  /**
   * 重複するアイテム
   */
  by: Ref
  /**
   * 扱い
   */
  kind: 'in' | 'out'
  /**
   * 理由
   */
  why: Text
  /**
   * 引き継ぐ受け入れ条件
   */
  accept?: Indexes
}
export interface Against {
  /**
   * 矛盾するアイテム
   */
  id: Ref
  /**
   * 矛盾する案
   */
  plan?: string
}
export interface Taken {
  /**
   * 取り込んだアイテム
   */
  id: Ref
  /**
   * 内容
   */
  what: Text
  /**
   * 受け入れ条件
   */
  accept?: Indexes
  /**
   * 元の要望。統合で引き継いだ要望。元に戻すときに外す
   */
  from?: Source[]
}
export interface Scope {
  /**
   * 変更する。この変更で変わる部分
   */
  change: string[]
  /**
   * 変更しない。関係があるのに変えない部分。変更後に確かめられる単位で書く
   */
  keep: string[]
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
export interface Figure {
  /**
   * 名前。何の数値か（例：同じ会話の読み直し）
   */
  name: string
  /**
   * 値
   */
  n: number
}
/**
 * 採用の前に、人が比較する案、受け入れ条件、推奨する案
 */
export interface Plan {
  /**
   * アイテムのタイトル
   */
  ask: Text
  /**
   * 課題
   */
  trouble: Text
  /**
   * 完成イメージの説明
   */
  shows?: string
  /**
   * 絵の番号
   */
  art?: number
  /**
   * 優先順位の理由
   */
  rank?: string
  /**
   * 推奨する案。案が2つ以上あるときに、最も適している案を1つ書く
   */
  pick?: Pick
  /**
   * 受け入れ条件。完了を判断する条件を、2〜5件書く。案によらず、同じ条件で判断する
   */
  accept: Accept[]
  /**
   * 異なる点が明確な案を、2つか3つ書く。比べる案がないときだけ1つにする
   */
  answers: Choice[]
  /**
   * 比較表
   */
  table?: Table
  /**
   * 変更前と変更後の絵。アイテムにscopeがあるときに書く。画面の「変更する範囲」に並べて表示され、変わる部分に名前の付いた枠が付く
   */
  change?: Change
  /**
   * 見せる前の確認。案を見せる前に確かめたこと。足りない間は「採用待ち」に進めない。画面には表示しない
   */
  checked?: Ready
}
/**
 * 推奨する案と、その理由
 */
export interface Pick {
  /**
   * 案の名前を、変えずに書く
   */
  name: Text
  /**
   * 推奨する理由。ほかの案より適している点を、利用者にとっての利点で書く
   */
  why: Text
}
/**
 * 受け入れ条件の1件。前提、操作、期待する結果で書く
 */
export interface Accept {
  /**
   * 条件。満たしたかどうかを、はいかいいえで判断できる文で書く。「適切に」「分かりやすい」は使わない
   */
  name: Text
  /**
   * 前提。同じ結果を再現できるように、操作の前にそろえておく状態を書く
   */
  given: Text
  /**
   * 人が自分で試せる操作を1つ書く
   */
  do: Text
  /**
   * 期待する結果。操作の後に、画面か出力で見える結果を書く
   */
  see: Text
  /**
   * 確認した内容
   */
  how?: string
  /**
   * 確認する画面
   */
  go?: string
  /**
   * 確認する場所
   */
  on?: string
  /**
   * 操作後の画面
   */
  to?: string
  /**
   * 先に開く場所。確認の前に開くタイルか折りたたみ
   */
  tap?: string
  /**
   * 画面の対象。アイテムと違う対象の画面で確認するとき
   */
  of?: 'product' | 'harness'
}
/**
 * 案の1つ。採用すると何が起きるかを、文と完成イメージで示す
 */
export interface Choice {
  /**
   * 案の名前。ほかの案と異なる点を、短い名前で書く
   */
  name: Text
  /**
   * 採用後の動作。採用すると、画面や動作がどう変わるかを書く
   */
  out: Text
  /**
   * 採用を伝える文。人が採用するときに伝える文を、後で履歴だけを読んでも、何を採用したかが分かるように書く
   */
  said: Text
  /**
   * 短い説明
   */
  say?: string
  /**
   * 使えるようになる時期
   */
  later?: string
  /**
   * 動作の確認方法
   */
  works?: string
  /**
   * 理由の例
   */
  why?: string[]
  /**
   * 操作すると結果が変わる完成イメージを、HTMLの断片で書く。assets/picture.html から作り始め、幅320pxでも崩れず、外部のファイルを読み込まない。今ある画面を変える案は、今の画面をもとに作り、依頼のない部分は変えない
   */
  picture: string
}
export interface Table {
  /**
   * 見出し
   */
  head: string[]
  /**
   * 行
   */
  rows: string[][]
}
export interface Change {
  /**
   * 変更前。今の画面の、変更する部分とその周りのHTML。画面がない変更は、今の流れを jam-flow などで描く
   */
  was: string
  /**
   * 同じ場所の、変更後のHTML。scopeのchangeの1件ずつに、その部分を囲む要素を作り、data-scope="同じ文" を付ける。wasの同じ部分にも付ける
   */
  now: string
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
 * scripts/screen.mjs の --beside が、違い0件のときに表示した値をそのまま書く。絵を直したら、もう一度比べて書き直す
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
   * 依頼どおりの違い。nameは部品、noteは理由
   */
  meant?: Row[]
}
export interface Row {
  /**
   * 名前
   */
  name: Text
  /**
   * 説明
   */
  note?: Text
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
export interface Answer {
  /**
   * 採用した案の名前
   */
  answer: Text
  /**
   * 採用した日時
   */
  at: Ms
  /**
   * ステータス。working で step 0 は実装待ち、1以上は実装中。check は受け入れ待ち、done は完了、open は採用待ち、redo は案の作成待ち、void は無効
   */
  state: 'working' | 'check' | 'done' | 'stopped' | 'redo' | 'open' | 'void'
  /**
   * 前のステータス
   */
  was?: string | null
  /**
   * 置き換えた採用
   */
  by?: string | null
  /**
   * 段階
   */
  step?: number
  /**
   * 状況
   */
  note?: string
  /**
   * 採用理由
   */
  reason?: string
  /**
   * 不足
   */
  miss?: string
  /**
   * 受け入れ待ちか完了の日時
   */
  doneAt?: Ms
  /**
   * 確認した日時
   */
  seen?: Ms
  /**
   * 履歴
   */
  log?: Log
  /**
   * 時刻の差。受け入れた人の、世界標準時との差（分）。画面が書く。1日の区切りに使う
   */
  zone?: number
}
export interface Past {
  /**
   * 日時
   */
  at: Ms
  /**
   * 内容
   */
  said: Text
  /**
   * 理由
   */
  reason?: string
}
export interface Wish {
  /**
   * 要望の原文
   */
  said: Text
  /**
   * 日時
   */
  at: Ms
  /**
   * 確認した日時
   */
  seen?: number
  /**
   * 対応した内容
   */
  note?: string
  /**
   * 対応済み
   */
  done?: boolean
  /**
   * 対応した日時
   */
  doneAt?: Ms
  /**
   * 要望リストに表示する短い名前。アイテムが1件の要望には不要
   */
  name?: string
  /**
   * 絵の番号
   */
  art?: number
  /**
   * 要望を入力した場所。アイテムのID、product、harness
   */
  of?: string
  /**
   * 対応した日時。アイテムへの要望に対応した時刻。変更内容は note
   */
  answered?: Ms
  /**
   * 取り消した日時。要望を取り消した時刻
   */
  off?: Ms
  /**
   * ほかの人がGitHubのIssueで送った要望だけにある。判断の前に、name も書く
   */
  issue?: Issue
  /**
   * 画面の場所。「今のプロダクト」の画像を押して送った要望だけにある
   */
  place?: Place
}
export interface Issue {
  /**
   * リンク
   */
  url: string
  /**
   * 困りごとを、Claudeが日本語の1文で書く。追加したアイテムの困りごとになる
   */
  trouble: Text
  /**
   * 原文が日本語でないときの日本語訳
   */
  ja?: Text
  /**
   * ja があるときに書く、原文の言語（例：英語）
   */
  lang?: Text
  /**
   * 判断。add：バックログに追加　decline：対応しない。人の操作だけで保存される。Claudeは書かない
   */
  what?: 'add' | 'decline'
  /**
   * 人が判断した日時。Claudeは書かない
   */
  at?: Ms
  /**
   * 判断の結果をGitHubに返信した日時
   */
  told?: Ms
}
export interface Place {
  /**
   * アイテム
   */
  item: string
  /**
   * 段階
   */
  step: Text
  /**
   * 画面の名前
   */
  screen: string
  /**
   * モバイルかPC
   */
  view: 'mobile' | 'pc'
  /**
   * 左からの位置（%）
   */
  x: number
  /**
   * 上からの位置（%）
   */
  y: number
}
export interface Runs {
  /**
   * 検証結果
   */
  list: Run[]
  /**
   * 変更の中身
   */
  inside?: Inside
}
/**
 * アイテムが変更した中身。partsは構成（product/structure）の部分のid。実際に変更した内容だけを書く
 */
export interface Inside {
  /**
   * 変更した部分
   */
  parts: string[]
  /**
   * 仕組み
   */
  how: Row[]
  /**
   * 追加した技術
   */
  tech: Row[]
  /**
   * 成果物
   */
  made: Made[]
  /**
   * 変更前と変更後の流れ。同じ位置で比べられるように書き、追加した部分だけにnewを付ける
   */
  diff?: Diff
  /**
   * 原則の確認。有効な原則ごとの対応。すべての原則を1件ずつ書く
   */
  principles?: Kept[]
  /**
   * 検査した画面。検査で崩れが0件になった画面。画面を変更していないときは書かない
   */
  screens?: Checked[]
  /**
   * 4つの端末の画像。スマートフォン、iPadの縦と横、PCの画面を1枚に並べた画像
   */
  devices?: View
  /**
   * ほかの画面と並べた画像
   */
  beside?: View
  /**
   * 変更しない範囲の確認。アイテムのscope.keepの1件ずつに、変わっていないことをどう確かめたかを書く。nameは同じ文
   */
  keeps?: Row[]
}
export interface Diff {
  /**
   * 変更前
   */
  was: Way
  /**
   * 変更後
   */
  now: Way
}
export interface Way {
  /**
   * 短い説明
   */
  says: Text
  /**
   * 流れ
   */
  flow: Stop[][]
  /**
   * 確認した画面か結果
   */
  view?: View
}
export interface Stop {
  /**
   * 名前
   */
  name: Text
  /**
   * 短い説明
   */
  sub?: Text
  /**
   * 絵
   */
  art?: string
  /**
   * 追加した物
   */
  new?: boolean
  /**
   * この段階で表示される画面。screens の画面の名前。画面のないプロダクトでは書かない
   */
  screen?: string
}
export interface Kept {
  /**
   * 画面の原則の番号。文書だけにある原則では書かない
   */
  id?: string
  /**
   * 文書だけの原則。リポジトリの文書だけにある原則の名前。長ければ、意味を変えずに短くする
   */
  name?: string
  /**
   * この変更での対応を、事実で書く。関係しない原則は「対象外：」と理由を書く
   */
  how: string
}
export interface Checked {
  /**
   * 画面の名前
   */
  name: Text
  /**
   * 検査した幅（px）
   */
  wide: number[]
  /**
   * 見つけて直した崩れの件数
   */
  fixed?: number
  /**
   * 採用した案どおりの配置。検査が崩れと表示したが、採用した案で決めた配置。nameは部品、noteは理由。案にない崩れは、書かずに直す
   */
  meant?: Row[]
}
export interface Order {
  /**
   * アイテムの順序
   */
  ids: Ref[]
  /**
   * 人が動かしたアイテム
   */
  moved?: Ref[]
}
/**
 * 作業のデータを最後に振り返った日時。改善案は、アイテムとして保存する。書き方は usage.md
 */
export interface Review {
  /**
   * 振り返った日時
   */
  at: Ms
}
export interface Doing {
  /**
   * 段階の名前
   */
  steps: string[]
  /**
   * 今の段階の番号（0から）
   */
  step: number
  /**
   * 作業を始めた日時
   */
  at: Ms
  /**
   * 最後に更新した日時。10分を過ぎると、画面に「更新がありません」と表示される
   */
  beat: Ms
  /**
   * 人の操作待ち。人の操作を待つ間だけ書く。操作が済んだら削除する
   */
  wait?: {
    /**
     * 必要な操作。人が、どこで、何をするかを1文で書く
     */
    text: string
    /**
     * 待ち始めた日時
     */
    at: Ms
  }
  /**
   * 6体のセリフ。作業で起きた出来事の会話。work の talk が書く
   */
  lines?: Line[]
  /**
   * 今の段階の担当。会話が要約された後に、文書を読み直す担当。work が書く
   */
  roles?: ('dig' | 'jam' | 'mix' | 'flow' | 'live' | 'tune')[]
  /**
   * 担当の感想。段階の終わりの感想。work の felt が書く
   */
  felt?: Felt[]
  /**
   * 引き継いだ内容。前の振り返りの「次に変えること」。work が書く
   */
  given?: Given
}
export type * from './format-goal'
export type * from './format-run'
