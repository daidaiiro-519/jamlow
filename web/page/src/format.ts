// internal/format/format.schema.json から作成。直接変更しない。更新：node plugins/build.mjs
import type {Remark,Said,Update,Security,Principles,Playback,Me,Device,Usage,Improve,Line,Felt,Given,Got,Run,View} from './format-run'
import type {Goal,Structure,Scenes,Mix,Shown,Doing,Events,Choice,Aim,Made} from './format-goal'
import type {Change,Ready,Contrast,Build} from './format-change'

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
 * イベントを保存する前の履歴。追加しない。今の履歴は events
 */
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
   * 要望の原文。画面から送った要望のIDは、画面が付け、m で始まる。Claudeが保存する要望のIDは、W- で始める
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
   * ゴール。productはプロダクトゴール、harnessは作り方のゴール。達成状況はアイテムの段階から求めるため、保存しない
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
       * 表示中の内容。ウィジェットに表示しているアイテムのIDと、段階、動き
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
   * 採用前のアイテムの、まとめて検討する組み合わせ。Claudeが照合のときに見つけて追加し、人の操作はstateに保存する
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
  /**
   * 操作ごとのイベント。アイテム、要望、ゴールごとに1つの文書（idは同じ）。どれにも当てはまらない操作は backlog-年-月。操作が自動で追加し、変更も削除もしない
   */
  events?: {
    [k: string]: Events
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
   * 結果を使うアイテム。そのアイテムの結果を使うときだけ書く。作業は待たずに始まり、決まった部分は6体の会話で届く。受け入れは、そのアイテムの後になる。同じ場所を変更するだけなら書かない
   */
  after?: Ref[]
  /**
   * 人が判断する開始の条件。アイテムの完了では決まらない条件と、人が開始を止めたとき。人がすることを1文で書く。「操作待ち」に、「開始する」と一緒に表示される
   */
  until?: string
  /**
   * 改善案の根拠。作業のデータから作成した改善案だけに書く。書き方は usage.md
   */
  improve?: Improve
  /**
   * 6体の会話。作業で起きたことの会話。24個を超えると、答えるセリフから先に消え、失敗は最後まで残る。work が書く
   */
  lines?: Line[]
  /**
   * 担当の感想。以前の版の、段階の終わりの感想。今は lines に書く
   */
  felt?: Felt[]
  /**
   * 引き継いだ内容。前の振り返りの「次に変えること」。work が書く
   */
  given?: Given
  /**
   * 届いた内容。ほかの作業から届いた会話。同じ内容を2回届けないために、work が書く
   */
  got?: Got[]
  /**
   * 次の作業で確かめること。作業の進め方を変えたアイテムだけに書く。受け入れの後、次の実際の作業に1回だけ届く。work の finish が書く
   */
  watch?: Watch[]
  /**
   * 確かめた結果。進め方の変更が、この作業で期待どおりに動いたか。work が書く
   */
  watched?: Watched[]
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
export interface Watch {
  /**
   * 確かめる担当
   */
  who: 'dig' | 'jam' | 'mix' | 'flow' | 'live' | 'tune'
  /**
   * 確かめること。その段階で起きるはずのこと。できたかどうかを判断できるように書く
   */
  say: string
}
export interface Watched {
  /**
   * 進め方を変えたアイテムのIDと、確かめることの番号
   */
  id: string
  /**
   * 確かめること。その段階で起きるはずのこと。できたかどうかを判断できるように書く
   */
  say: string
  /**
   * 確かめる段階
   */
  stage: string
  /**
   * 届いた日時
   */
  at: Ms
  /**
   * できたかどうか
   */
  ok?: boolean
  /**
   * 根拠
   */
  got?: string
  /**
   * 起きたこと
   */
  why?: string
  /**
   * 確かめた日時
   */
  done?: Ms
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
   * 変更前と変更後の絵。アイテムにscopeがあるときに書く。画面の「変更点」に並べて表示され、変わる部分に名前の付いた枠が付く
   */
  change?: Change
  /**
   * 目的と使う場面。案を作り始める前に整理した、人がこの変更で実現したいこと。足りない間は「採用」の段階に進めない。目的は、案の上に表示される
   */
  aim?: Aim
  /**
   * 見せる前の確認。案を見せる前に確かめたこと。足りない間は「採用」の段階に進めない。画面には表示しない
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
   * 条件のID。文が変わらない間は、同じID。書かない（store が付ける）
   */
  id?: string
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
export interface Kept {
  /**
   * 画面の原則の番号。文書だけにある原則では書かない
   */
  id?: string
  /**
   * 番号のない原則。共通の原則の名前を、そのまま書く。または、リポジトリの文書だけにある原則の名前を、意味を変えずに短く書く
   */
  name?: string
  /**
   * この変更での対応を、事実で書く。関係しない原則は「対象外：」と理由を書く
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
   * 結果を数え始める日時。最後の採用か差し戻しの日時。この後に確かめた検証結果だけを数える。同じ案の条件だけを変えて採用し直したときは、変わらない。採用の操作が書く
   */
  since?: Ms
  /**
   * 採用した条件のID。採用したときの、案の受け入れ条件。採用の操作が書く
   */
  accept?: string[]
  /**
   * ステータス。working は実装、check は受け入れ、done は完了、open は採用、redo は案の作成、void は無効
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
   * 検証か受け入れが終わった日時
   */
  doneAt?: Ms
  /**
   * 確認した日時
   */
  seen?: Ms
  /**
   * イベントを保存する前の履歴。追加しない。今の履歴は events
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
   * 原則の確認。有効なプロダクトの原則と、案で使った共通の原則への対応。すべての原則を1件ずつ書く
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
   * 変更しない範囲の確認。アイテムのscope.keepの1件ずつに、変わっていないことをどう確かめたか。nameは同じ文。未確認は「未検証：理由」、変化ありは「失敗：内容」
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
  /**
   * 体験の絵。案の change の scenes に見込みの数があるとき、同じ場面を、測った数で書く。画面では、案の絵の代わりに表示される
   */
  scenes?: Contrast[]
  /**
   * 実装で案の構成の絵と変わったときだけ書く
   */
  build?: Build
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
   * 変更した日時
   */
  at?: Ms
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
export type * from './format-goal'
export type * from './format-run'
