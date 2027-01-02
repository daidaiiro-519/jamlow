// internal/format/format.schema.json から作成。直接変更しない。更新：node plugins/build.mjs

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
   * 見込み。まだ測っていない数のとき true。受け入れ待ちにする前に、測った数を runs の inside.diff.scenes に書く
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
