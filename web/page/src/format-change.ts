// internal/format/format.schema.json から作成。直接変更しない。更新：node plugins/build.mjs
import type {Kept,Text,Ms,Row} from './format'
import type {View} from './format-run'

/**
 * mark、bar、same、turn のどれか1つで描く
 */
export type Drawn = {
  /**
   * 名前。何についての行か（例：貸出の件数）
   */
  name: string
  /**
   * 絵。Claude（claude）、人（person）、ファイル（file）、画面（screen）、データ（data）、時間（time）、会話や通知（talk）、検査（check）。時間と量の棒では書かなくてよい
   */
  art?: 'claude' | 'person' | 'file' | 'screen' | 'data' | 'time' | 'talk' | 'check'
  /**
   * 状態の印。できた（ok）、できない、止めた、不合格（no）、未検証か待ち（todo）、対象から外れて動いていない（off）
   */
  mark?: 'ok' | 'no' | 'todo' | 'off'
  /**
   * 状態。実際の結果の値（例：2件表示）。mark と一緒に書く
   */
  state?: string
  /**
   * 量の棒。測った数。ほかの行の棒と、同じ単位で比べる
   */
  bar?: Amount
  /**
   * 目標の線。bar に、目標の位置を線で示す
   */
  goal?: {
    /**
     * 数
     */
    n: number
    /**
     * 表示する数
     */
    text: string
  }
  /**
   * 比べた2つの値。2つの物の実際の値。同じなら「＝」、違えば「≠」が付く。何と何を比べたかは sides に書く
   *
   * @minItems 2
   * @maxItems 2
   */
  same?: [string, string]
  /**
   * 操作の前と後の値。変わった数や状態の、前と後（例：47件、0件）
   *
   * @minItems 2
   * @maxItems 2
   */
  turn?: [string, string]
} & Drawn1
export type Drawn1 =
  | {
      /**
       * 状態の印。できた（ok）、できない、止めた、不合格（no）、未検証か待ち（todo）、対象から外れて動いていない（off）
       */
      mark: 'ok' | 'no' | 'todo' | 'off'
      /**
       * 状態。実際の結果の値（例：2件表示）。mark と一緒に書く
       */
      state: string
    }
  | {
      /**
       * 量の棒。測った数。ほかの行の棒と、同じ単位で比べる
       */
      bar: Amount
    }
  | {
      /**
       * 比べた2つの値。2つの物の実際の値。同じなら「＝」、違えば「≠」が付く。何と何を比べたかは sides に書く
       *
       * @minItems 2
       * @maxItems 2
       */
      same: [string, string]
    }
  | {
      /**
       * 操作の前と後の値。変わった数や状態の、前と後（例：47件、0件）
       *
       * @minItems 2
       * @maxItems 2
       */
      turn: [string, string]
    }
export interface Change {
  /**
   * 変更前。今の画面の、変更する部分とその周りのHTML。画面が変わる変更だけで、now と一緒に書く
   */
  was?: string
  /**
   * 同じ場所の、変更後のHTML。scopeのchangeの1件ずつに、その部分を囲む要素を作り、data-scope="同じ文" を付ける。wasの同じ部分にも付ける
   */
  now?: string
  /**
   * 体験の絵。画面のない変更で、使う人から見て変わる場面。was と now の代わりに書く。絵は画面が描く
   */
  scenes?: Contrast[]
  /**
   * 構成の絵。構成が変わるときだけ書く。画面が変わる変更でも書ける
   */
  build?: Build
}
export interface Contrast {
  /**
   * 場面。いつ、何についての絵か（例：検査を待つ時間）
   */
  name: string
  /**
   * 変更前
   */
  was: Side
  /**
   * 変更後
   */
  now: Side
}
/**
 * bar、rows、marks、pic のどれか1つで描く。変更前と変更後で、同じ物を使う
 */
export interface Side {
  /**
   * 絵の下の短い文。絵が示す結果（例：担当だけ再開）。bar には書かない
   */
  say?: string
  /**
   * 量の棒。時間、件数、使用量など、数が変わるとき
   */
  bar?: Amount
  /**
   * 人や会話の状態。誰か、何かの状態が変わるとき
   */
  rows?: Member[]
  /**
   * 確認の印。合格（ok）、不合格（no）、未検証（todo）が変わるとき
   */
  marks?: ('ok' | 'no' | 'todo')[]
  /**
   * 絵。上の3つで表せない物の状態（消える、残るなど）を描くSVG。viewBoxは「0 0 132 62」、色はデザイントークンで書く
   */
  pic?: string
}
export interface Amount {
  /**
   * 数。棒の長さ。変更前と変更後を同じ単位で書く
   */
  n: number
  /**
   * 表示する数。単位を付ける（例：4分24秒）
   */
  text: string
  /**
   * 人が待つ時間のとき true。人と時計を一緒に描く
   */
  time?: boolean
  /**
   * 見込み。まだ測っていない数のとき true。受け入れを依頼する前に、測った数を runs の inside.diff.scenes に書く
   */
  guess?: boolean
}
export interface Member {
  /**
   * 名前。変更前と変更後で、同じ順に書く
   */
  name: string
  /**
   * 状態。例：再開、休み
   */
  state: string
  /**
   * 絵。会話（claude）、人（person）、ファイルやデータ（file）。なければ claude
   */
  art?: 'claude' | 'person' | 'file'
  /**
   * 動いていない。止まっているか、対象から外れたとき true
   */
  off?: boolean
}
export interface Build {
  /**
   * 構成の名前。何の構成か（例：検査の動かし方）
   */
  name: string
  /**
   * 変更前。上から順の段。1段に、並ぶ部品を3つまで
   */
  was: Block[][]
  /**
   * 変更後。変わらない部品は、変更前と同じ段に、同じ名前と説明で書く。違う部品だけに、画面が色を付ける
   */
  now: Block[][]
}
export interface Block {
  /**
   * 部品の名前。部品の役割が分かる名前
   */
  name: string
  /**
   * 短い説明。数や状態（例：22件）
   */
  sub?: string
}
/**
 * looked か none のどちらか1つを書く。画面のないプロダクトでは、どちらも書かない。学びか指摘が届いたときは uses、原則を使ったときは principles、絵があるときは blind も書く。looked と blind の書き方は screen.md と blind.md にある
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
   * 学びと指摘の使い方。work の known に学びか指摘が届いたときだけ、届いた物を1件ずつ書く。届かなければ、値を入れない
   */
  uses?: Use[]
  /**
   * 絵だけを見た照合。「変更点」と、すべての案の絵を1件ずつ。照合できないか、しないときは、理由の1件だけ
   */
  blind?: Blind[]
  /**
   * 使った原則。案を決めるときに使った、共通の原則。name に原則の名前、how にその原則から決めたことを書く。文言や見た目だけの案では書かない
   */
  principles?: Kept[]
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
/**
 * 画面のない結果を、実際の値から描く絵。文字だけの結果の代わりに使う
 */
export interface Draw {
  /**
   * 行った操作。絵の先頭に、押すボタンとして描く（例：同じ本をもう一度予約）
   */
  do?: string
  /**
   * 2つの列の見出し。same か turn の左と右の見出し（例：画面、データ）
   *
   * @minItems 2
   * @maxItems 2
   */
  sides?: [string, string]
  /**
   * 行
   */
  rows: Drawn[]
}
export interface Use {
  /**
   * 学びか指摘のID。known に届いた番号を、そのまま書く
   */
  id: string
  /**
   * この案での使い方。案のどこで、どう使ったか。当てはまらない指摘は、その理由
   */
  how: string
}
/**
 * 絵だけを見た別の会話の答えと、書いてある内容との照合。書き方は blind.md
 */
export interface Blind {
  /**
   * 見た絵。案の checked だけに書く。「変更点」か、案の名前。undone か none では書かない
   */
  of?: Text
  /**
   * 絵だけを見た答え。別の会話の答えを、そのまま短く書く
   */
  got?: string
  /**
   * 照合した日時
   */
  at?: Ms
  /**
   * 境界の検査が合格した日時。scripts/pictures.mjs が、直す所が0件のときに表示した値をそのまま書く
   */
  edge?: Ms
  /**
   * 違う点。答えが、書いてある内容と違うときだけ書く。絵を描き直して、もう一度照合する
   */
  bad?: string
  /**
   * 描き直した後の照合。描き直した絵の、2回目の照合のとき true。まだ違えば、画面に「絵は未確認」と表示される
   */
  again?: boolean
  /**
   * 照合できない理由。別の会話かブラウザを使えない環境だけに書く。画面に「絵の照合は未実施」と表示される
   */
  undone?: string
  /**
   * 照合しない理由。文言だけの変更だけに書く
   */
  none?: string
}
