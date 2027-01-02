// The names of the stages and of what goes on in them. Which ones an item has is decided by the rules alone (internal/rules/situation.go): every screen reads it from there, and here it only gets its name, its icon and its place.
export type StatusName='案の作成'|'採用'|'実装'|'受け入れ'|'完了'
/** you: only the person can go on. stop: no word came for too long. play: somebody is at it. hold: it waits for something else than the person. */
export type Act='you'|'stop'|'play'|'hold'
/** How far an item is. `who` ends the stage, by doing what `next` says. */
export const statuses:{name:StatusName;who:''|'あなた'|'Claude';means:string;next:string;not?:string}[]=[
 {name:'案の作成',who:'Claude',means:'案と完成イメージを作成し、比較できる状態にする段階。',next:'案を作成',not:'案の作成待ち'},
 {name:'採用',who:'あなた',means:'採用する案を、人が判断する段階。',next:'採用する案を判断'},
 {name:'実装',who:'Claude',means:'採用した案を実装し、受け入れ条件を検証する段階。',next:'実装と検証',not:'実装待ち'},
 {name:'受け入れ',who:'あなた',means:'検証の結果を見て、受け入れるか差し戻すかを、人が判断する段階。',next:'受け入れるか、差し戻すかを判断'},
 {name:'完了',who:'',means:'受け入れが終わった段階。',next:''}]
/** What goes on, in the order of what the person has to know first. */
export const acts:{act:Act;name:string;means:string;not?:string}[]=[
 {act:'you',name:'操作待ち',means:'人が操作するまで進まない状態。採用、受け入れ、Claudeが頼んだ操作、ゴール案の採用、ゴールの達成の判断の5種類。'},
 {act:'stop',name:'停止中',means:'最後の更新か、予定の時刻か、始められるようになった時から、10分以上更新がない状態。開始か再開を依頼できる。'},
 {act:'play',name:'作業中',means:'作業が進んでいる状態。今の作業と、次の更新の予定を表示する。'},
 {act:'hold',name:'待機中',means:'人の操作ではない物を待っている状態。ほかのアイテムの完了、検査の終了、作業の開始など、待つ物を必ず表示する。',not:'開始前'}]
/** The name of an act, for a place that has something for the person to do besides the works. */
export const actName=(act:Act)=>acts.find(a=>a.act===act)!.name
/** Items that no longer count. They stay in the history, from where they can be put back. */
export type Ended='取り込み済み'|'取り下げ'|'無効'
/** Whether the stage of this name ends with an act of the person. */
export const yoursToMove=(name:string)=>!!statuses.find(s=>s.name===name&&s.who==='あなた')
