// internal/format/format.schema.json から作成。直接変更しない。更新：node plugins/build.mjs
import type {Text,Ref,Row,Ms,Indexes,Watched} from './format'
import type {Line,Felt,Given,Got} from './format-run'

/**
 * @minItems 4
 * @maxItems 4
 */
export type Box = [number, number, number, number]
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
   * 設計。デザインパターンを保存しているプロダクトで書く。足りない間は「採用」の段階に進めない。画面には表示しない
   */
  design?: Design
  /**
   * 操作すると結果が変わる完成イメージを、HTMLの断片で書く。assets/picture.html から作り始め、幅320pxでも崩れず、外部のファイルを読み込まない。今ある画面を変える案は、今の画面をもとに作り、依頼のない部分は変えない
   */
  picture: string
}
/**
 * patterns と、読み書きするデータがあれば data を書く。データも処理も変えない案では、none だけを書く
 */
export interface Design {
  /**
   * 使うデザインパターン。この案で使うパターンと、使い方
   */
  patterns?: Applied[]
  /**
   * この案で読み書きするデータ。今あるデータを先に探す
   */
  data?: Datum[]
  /**
   * 設計しない理由。データも処理も変えない案だけに書く（例：余白だけの変更）
   */
  none?: string
}
export interface Applied {
  /**
   * デザインパターン。届いた patterns の名前
   */
  name: string
  /**
   * この案での使い方。何を、どこで判定するか、または処理するかを書く
   */
  how: string
}
export interface Datum {
  /**
   * データの名前。コレクションか表と、その中の値の名前を、コードのとおりに書く
   */
  name: string
  /**
   * 表す出来事。何が起きたときに書き、どこで読むか
   */
  holds: string
  /**
   * 分けて作る理由。新しいデータを作るときに必ず書く。同じ出来事を表すデータがないことか、あっても分ける理由
   */
  apart?: string
}
/**
 * say と scenes を書く。文言や見た目だけの変更と、原因が分かっている不具合の修正では、none を書き、say と scenes は書かない
 */
export interface Aim {
  /**
   * 目的。変更の後に、人が得られること。作る物や操作の名前ではなく、要望の奥にある、見たいことやしたいことを書く
   */
  say?: string
  /**
   * 根拠の要望。目的が分かる要望のID。今回の要望も含める。なければ書かない。画面の目的に「推測」と付く
   *
   * Items: 要望のID
   */
  from?: string[]
  /**
   * 人がこの目的で使う場面。案は、すべての場面で目的を満たす
   */
  scenes?: Moment[]
  /**
   * 整理しない理由。使い方が変わらない変更だけに書く（例：文言だけの変更）
   */
  none?: string
  /**
   * 前に届けた物。work の past で選んだうち、受け入れ済みのアイテムの1件ずつ。今回の要望が、その目的に足りなかったからかを書く。足りない間は「採用」の段階に進めない。画面の目的の中に表示される
   */
  before?: Before[]
  /**
   * 目的が同じ要望。案の後に届き、目的の文に戻って確かめても、目的が変わらなかった要望のID。目的が変わった要望は、say を書き直して from に加える
   *
   * Items: 要望のID
   */
  same?: string[]
}
export interface Moment {
  /**
   * 場面。いつ、どんな状態で使うか
   */
  name: string
  /**
   * 確かめた操作と結果。完成イメージをその場面で操作し、目的を満たすことを確かめてから書く
   */
  tried?: string
}
export interface Before {
  /**
   * 前に届けたアイテム。受け入れ済みのアイテムのID
   */
  item: Ref
  /**
   * その目的に対して、届けた物で足りなかったこと。今回の要望から分かることを1文で書く。なければ書かない。画面に「足りない所はない」と表示される
   */
  lacks?: string
  /**
   * 足りないと分かった要望。lacks が分かった要望のID。lacks を書くときは必ず書く。受け入れから7日以内の要望は、届けた後の反応として、振り返りで話される
   *
   * Items: 要望のID
   */
  from?: string[]
}
export interface Made {
  /**
   * 名前
   */
  name: Text
  /**
   * 説明
   */
  note?: Text
  /**
   * 内訳
   */
  rows?: Row[]
  /**
   * 場所
   */
  url?: string
  /**
   * 絵の番号
   */
  art?: number
  /**
   * 使用中の版（例：5.63）
   */
  version?: string
  /**
   * データの構造。データベースなど、データを保存するものの構造。押すと、関係図とスキーマを表示する
   */
  data?: Model
}
/**
 * データの種類、関係、スキーマ。スキーマの定義から作成し、定義を変えたら作り直す
 */
export interface Model {
  /**
   * データの種類
   */
  kinds: Kind[]
  /**
   * つながり。種類の間の関係
   */
  links: {
    /**
     * 両端。つなぐ部分のID。枠につなぐときは、枠の中の部分をすべて書く
     */
    ends: string[]
    /**
     * 線の角
     */
    path: [number, number][]
    /**
     * 線の上の短い語。データの関係（1対多など）。書くと、矢印ではなく線で表示する
     */
    mark?: Text
  }[]
  /**
   * まとまりを示す枠
   */
  areas?: {
    /**
     * 名前
     */
    name: Text
    /**
     * 位置
     */
    box: Box
  }[]
  /**
   * スキーマ。値の並び。IDは、種類のIDか、fieldのofが指す名前
   */
  tables: {
    [k: string]: Field[]
  }
  /**
   * この画面のデータベースの構造のとき。件数と実際の値を、保存されているデータから表示する
   */
  live?: boolean
}
export interface Kind {
  /**
   * ID。modelのtablesの名前と同じ
   */
  id: string
  /**
   * 名前
   */
  name: Text
  /**
   * 保存先。コレクションやテーブルの名前
   */
  path: string
  /**
   * 位置
   */
  box: Box
  /**
   * IDの付け方
   */
  key?: Text
  /**
   * 関係。例：アイテムと1対1
   */
  rel?: Text
  /**
   * つなぎ方。どの値に、どのIDを保存するか
   */
  join?: Text
  /**
   * 実際の値に使うID。保存されていないときは、最後に保存された1件を使う
   */
  example?: string
}
export interface Field {
  /**
   * 名前
   */
  name: Text
  /**
   * 値の名前。保存するときの名前
   */
  key: string
  /**
   * 型
   */
  type: Text
  /**
   * つながる先。IDを保存する値で、相手の種類の名前
   */
  to?: Text
  /**
   * 必須
   */
  must?: boolean
  /**
   * 中のスキーマ。オブジェクトの値で、tablesの名前
   */
  of?: string
}
export interface Goal {
  /**
   * ゴール。採用前の最初の案では空
   */
  text: string
  /**
   * 理由
   */
  why: string
  /**
   * 採用した日時
   */
  at: Ms
  /**
   * 達成条件
   */
  conds: Cond[]
  /**
   * 次の案。Claudeが作成した案。採用は人が行う。textが今のゴールと同じで条件だけ増えると「達成条件の追加案」、freshがtrueなら「次のゴール案」、ほかは「ゴールの変更案」
   */
  next?: Draft | null
  /**
   * 変更前のゴール
   */
  log?: GoalPast[]
  /**
   * 達成と判断した日時。人がゴールを達成したと判断した日時
   */
  done?: number | null
  /**
   * 確認した日時
   */
  seen?: Ms
  /**
   * 不足。「まだ足りない」で送信した内容。Claudeはこれをもとに、nextに達成条件の追加案を作成する
   */
  lack?: Lack | null
  /**
   * 採用しなかった案
   */
  passed?: {
    /**
     * 日時
     */
    at: Ms
    /**
     * 内容
     */
    text?: Text
    /**
     * 達成条件
     */
    conds?: Text[]
  }[]
}
/**
 * 達成条件の1件
 */
export interface Cond {
  /**
   * 達成条件。達成したときの状態を、短い文で書く
   */
  name: Text
  /**
   * この条件を満たすために必要なアイテムのIDを書く。まだなければ空にする
   */
  items: Ref[]
  /**
   * 達成状況
   */
  now?: Survey
}
/**
 * 達成条件の達成状況。Claudeが実際に調査した結果だけを書く。iconは48×48の線画のd、leftのitemは追加したアイテム、kindは追加先のバックログ
 */
export interface Survey {
  /**
   * 短い名前
   */
  short: string
  /**
   * アイコンの線
   */
  icon: Text
  /**
   * 達成の度合い
   */
  level: 'good' | 'part' | 'none'
  /**
   * 調査した日時
   */
  at: Ms
  /**
   * ある物
   */
  have: Text[]
  /**
   * 残り
   */
  left: Left[]
  /**
   * 対象
   */
  kind?: 'product' | 'harness'
  /**
   * 構成の図
   */
  map?: Structure
  /**
   * ゴールの構成を表示。product/structureの図を表示する。同じ内容を2か所に書かない
   */
  structure?: boolean
  /**
   * 対象の部分。構成のうち、この条件に当たる部分のid
   */
  hot?: string[]
  /**
   * この条件の種類の成果物
   */
  made?: Made[]
}
export interface Left {
  /**
   * 残っている内容
   */
  text: Text
  /**
   * 対応するアイテム
   */
  item?: Ref
}
/**
 * 実際のソースと照合した構成。partsは図の部分、stackは用途ごとの技術
 */
export interface Structure {
  /**
   * 照合した日時
   */
  at: Ms
  /**
   * 部分
   */
  parts: Part[]
  /**
   * つながり。endsは両端の部分のid、pathは矢印の角の位置、markは線の上の短い語
   */
  links: {
    /**
     * 両端。つなぐ部分のID。枠につなぐときは、枠の中の部分をすべて書く
     */
    ends: string[]
    /**
     * 線の角
     */
    path: [number, number][]
    /**
     * 線の上の短い語。データの関係（1対多など）。書くと、矢印ではなく線で表示する
     */
    mark?: Text
  }[]
  /**
   * 流れとして表示。つながりが、1つの流れになるとき
   */
  flow?: boolean
  /**
   * まとまりを示す枠。nameは名前、boxは位置
   */
  areas?: {
    /**
     * 名前
     */
    name: Text
    /**
     * 位置
     */
    box: Box
    /**
     * 使用中のプラグインと照合する枠だけに書く。プラグインの名前
     */
    plugin?: Text
    /**
     * プラグインの版
     */
    version?: Text
    /**
     * 照合する名前。構成図に書いたSkill、Agent、Hookの名前。listが、使用中のプラグインと照合する
     */
    has?: string[]
    /**
     * 使用中のプラグインとの不一致。listが返す
     */
    gaps?: string[]
  }[]
  /**
   * 構成の種類
   */
  style?: Text
  /**
   * 用途ごとの技術スタック。nameは用途、listは技術（成果物と同じ形式で、versionに使用中の版を書く）
   */
  stack?: {
    /**
     * 名前
     */
    name: Text
    /**
     * 内容
     */
    list: Made[]
  }[]
  /**
   * 採用しているデザインパターンと使用箇所
   */
  patterns?: Made[]
  /**
   * ハーネスの役割と、担当する機能。ハーネスの構成だけに書く
   */
  roles?: Role[]
}
export interface Part {
  /**
   * ID
   */
  id: string
  /**
   * 名前
   */
  name: Text
  /**
   * 短い説明
   */
  sub?: Text
  /**
   * 役割
   */
  role?: Text
  /**
   * 技術
   */
  tech?: Row[]
  /**
   * 成果物
   */
  made?: Made[]
  /**
   * 未統合
   */
  off?: boolean
  /**
   * 使う人
   */
  person?: boolean
  /**
   * 部分が画面のとき、開く画面。空文字はホーム
   */
  open?: string
  /**
   * 部分の絵（person、claude、phone:画面の種類）
   */
  art?: string
  /**
   * ほかの部分との連携。nameは相手の部分の名前
   */
  how?: Row[]
  /**
   * 幅360の図での位置。左、上、幅、高さ
   */
  box: Box
  /**
   * 印
   */
  tag?: Text
}
/**
 * ハーネスの役割の1つ
 */
export interface Role {
  /**
   * 役割の名前
   */
  name: Text
  /**
   * 看板の絵。48x48の線のpath
   */
  icon: Text
  /**
   * 要否の理由。なくした場合に起きること。重複しているときは、重複の内容
   */
  why: Text
  /**
   * 重複への対応。同じ内容を2か所で管理しているときだけ書く
   */
  join?: Text
  /**
   * 担当
   */
  places: {
    /**
     * 名前
     */
    name: Text
    /**
     * 種類。Skill、Hook、MCP、CLI、Agentなど
     */
    kind: Text
    /**
     * 場所。プラグインか設定の名前
     */
    of: Text
    /**
     * 内容
     */
    note: Text
    /**
     * 自動で実行。プログラムが毎回同じように実行するとき。書かなければ、Claudeが判断する
     */
    auto?: boolean
  }[]
}
/**
 * プロダクトか作り方のゴールの案。採用は人が画面で行う
 */
export interface Draft {
  /**
   * ゴール。誰が、どうなるかを1文で書く。機能の名前ではなく、実現した後の状態を書く
   */
  text: Text
  /**
   * この案を作成した理由を、会話で聞いた内容から書く
   */
  why?: Text
  /**
   * 作成した日時を、ミリ秒で書く
   */
  at: Ms
  /**
   * 達成条件。達成したと人が判断できる状態を、2つから4つ書く
   */
  conds?: Cond[]
  /**
   * 確認した日時
   */
  seen?: Ms
  /**
   * 元の発言。元になった会話の原文と日時
   */
  said?: {
    /**
     * 内容
     */
    text: Text
    /**
     * 日時
     */
    at: Ms
    /**
     * 対象の条件。この発言をもとにした達成条件の名前
     */
    for?: string
  }[]
  /**
   * 次のゴールの案。達成したゴールの次のゴール
   */
  fresh?: boolean
  /**
   * 背景
   */
  background?: Text
}
export interface GoalPast {
  /**
   * ゴール
   */
  text: Text
  /**
   * 達成条件
   */
  conds: Cond[]
  /**
   * 採用した日時
   */
  at: Ms
  /**
   * 終了した日時
   */
  until: Ms
  /**
   * 達成と判断した日時
   */
  done?: Ms
}
export interface Lack {
  /**
   * 日時
   */
  at: Ms
  /**
   * 不足の内容
   */
  said: Text
}
/**
 * 受け入れたプロダクトのアイテムを、利用者が使う場面で分けたもの。「構成」の一番上の「今のプロダクト」に表示する。書き方は structure.md
 */
export interface Scenes {
  /**
   * プロダクトを開くURL。「プロダクトを開く」のリンクになる
   */
  url?: string
  /**
   * 場面。使う順。「今のプロダクト」を表示しないプロダクトでは、空にする
   */
  list: Scene[]
}
export interface Scene {
  /**
   * 名前。利用者がプロダクトを使う場面
   */
  name: Text
  /**
   * 絵の番号
   */
  art: number
  /**
   * アイテムのID。1件のアイテムは、1つの場面だけに書く
   */
  items: string[]
}
export interface Mix {
  /**
   * アイテム
   */
  ids: Ref[]
  /**
   * 種類。near：互いの案に影響する。same：重複
   */
  kind: 'near' | 'same'
  /**
   * 名前
   */
  name: Text
  /**
   * 共通する内容。共通点
   */
  shared: Text
  /**
   * 理由
   */
  why: Text
  /**
   * 日時
   */
  at: Ms
  /**
   * 統合先。sameのときに残すアイテム
   */
  into?: Ref
  /**
   * sameのときに、アイテムごとに引き継ぐ受け入れ条件。省略するとすべて
   */
  accept?: {
    [k: string]: Indexes
  }
  /**
   * 照合した内容。見つけたときの各アイテムの内容の符号（compare.py）。変わると、見直すまで提案しない
   */
  marks: {
    [k: string]: string
  }
  /**
   * 人の判断。人の操作。mixed：まとめた。apart：別々に検討
   */
  state?: 'mixed' | 'apart' | null
  /**
   * 判断した日時
   */
  pressed?: Ms
  /**
   * 確認した日時
   */
  seen?: Ms
}
export interface Shown {
  /**
   * screens の画面の名前
   */
  screen: string
  /**
   * 撮影した日時
   */
  at: Ms
  /**
   * モバイルの画面
   */
  mobile?: string
  /**
   * PCの画面
   */
  pc?: string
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
   * 最後に更新した日時。予定（until）がなければ、10分を過ぎると、画面に「更新がありません」と表示される
   */
  beat: Ms
  /**
   * until、begin、after、count のどれもなければ、人の操作を待つ。待つ物がなくなったら削除する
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
    /**
     * 状況を確認する日時。人の操作ではない物（GitHubの検査など）を待つときだけ書く。text は待つ物の名前。画面の「待機中」に表示される。work の minutes が書く
     */
    until?: Ms
    /**
     * 開始を待つ。採用した後、まだ始めていないとき true。採用の操作が書く
     */
    begin?: boolean
    /**
     * 完了を待つアイテム
     */
    after?: Ref[]
    /**
     * 完了を待つ件数。since の後に完了した件数を数える。text は、そろった後に行うこと
     */
    count?: number
    /**
     * 件数を数え始めた日時
     */
    since?: Ms
    /**
     * 先に進めるアイテム。会話を1つしか使えないとき、この次に始める。begin と一緒に、work の queue が書く
     */
    behind?: Ref
  }
  /**
   * 次に更新する日時。5分以上かかる処理の間、更新できないときに書く。10分を過ぎても更新がないと、画面に「停止中」と表示される。work の minutes が書く
   */
  until?: Ms
  /**
   * 6体の会話。作業で起きたことの会話。work の talk が書く
   */
  lines?: Line[]
  /**
   * 今の段階の担当。会話が要約された後に、文書を読み直す担当。work が書く
   */
  roles?: ('dig' | 'jam' | 'mix' | 'flow' | 'live' | 'tune')[]
  /**
   * 担当の感想。以前の版の、段階の終わりの感想。今は lines に書く
   */
  felt?: Felt[]
  /**
   * 引き継いだ内容。前の振り返りの「次に変えること」。work が書く
   */
  given?: Given
  /**
   * 今の段階の原則の種類。段階の担当に関係する、共通の原則の種類。work が書く
   */
  kinds?: string[]
  /**
   * 案で使った原則。会話が要約された後に、思い出す原則の名前。work が書く
   */
  used?: string[]
  /**
   * 届いた内容。ほかの作業から届いた会話。同じ内容を2回届けないために、work が書く
   */
  got?: Got[]
  /**
   * 続けるかを確認したアイテム。結果を使うアイテムの作業が止まり、人に1回確認したもの。work が書く
   */
  asked?: Ref[]
  /**
   * 案の元になるアイテム。案の作成の段階で、同じ画面か機能のアイテムとして選んだ物。work が書く
   */
  past?: Ref[]
  /**
   * 確かめた結果。進め方の変更が、この作業で期待どおりに動いたか。work が書く
   */
  watched?: Watched[]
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
