// The one set of statuses an item can have. Every screen takes the name, the icon and the colour from here.
// `who` is the one who moves the item on to the next status.
export type StatusName='案の作成待ち'|'採用待ち'|'実装待ち'|'実装中'|'受け入れ待ち'|'完了'
export const statuses:{name:StatusName;who:''|'あなた'|'Claude';means:string;next:string}[]=[
 {name:'案の作成待ち',who:'Claude',means:'案と完成イメージがそろっていない。',next:'案を作成'},
 {name:'採用待ち',who:'あなた',means:'案がそろい、比較できる。',next:'採用する案を判断'},
 {name:'実装待ち',who:'Claude',means:'案は採用済みで、実装が未着手。',next:'実装を開始'},
 {name:'実装中',who:'Claude',means:'採用した案を実装し、受け入れ条件を検証している。',next:'実装と検証'},
 {name:'受け入れ待ち',who:'あなた',means:'実装と検証が終わっている。',next:'受け入れるか、差し戻すかを判断'},
 {name:'完了',who:'',means:'受け入れが終わっている。',next:''}]
/** Items that no longer count. They stay in the history, from where they can be put back. */
export type Ended='取り込み済み'|'取り下げ'|'無効'
/** A wish from GitHub that waits for the person's decision is theirs to move, too. */
export const yoursToMove=(name:string)=>name==='判断待ち'||statuses.find(s=>s.name===name)?.who==='あなた'
