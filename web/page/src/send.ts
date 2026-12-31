// One press sends the person's choice to Claude as a comment on this page, which wakes the conversation.
// The database holds only how far it has got: this page writes the choice, Claude writes `step`, `state` and `note`.
// `log` only grows: every decision, change of mind and request stays with the reason given at that time.
import type {Answer,Item,Mix as StoredMix,Said as StoredSaid,Wish as StoredWish} from './format'
import type {Past,Taken,Over,Run,Order} from './format'
import {readable} from './readable'
import type {Write} from './rules'
export type {Past,Taken,Over,Run,Order}
export type Status=Answer
// A wish is kept word for word. An entry is an item Claude made from wishes; `rank` is why it sits where it does in the order,
// `added` is what Claude read into the words, `fix` is a correction the person asked for, `now` marks the one whose picture is being made, `madeAt` when its answers became ready to compare.
// `of` is what the wish is about. One about an item holds it up (the rules say so) until Claude has answered it (`answered`, with what changed in `note`) or the person took it back (`off`).
export type Wish=StoredWish&{id:string}
// Which items overlap or conflict is judged by Claude when an item is made and kept here, so a press on this page can act on it at once.
// `over`: adopting `by` takes this item in ('in', with the conditions in `accept` carried over) or makes it needless ('out'). `merged` is what became of it.
// `against`: adopting this item (only `plan`, if given) contradicts the plan adopted for `id`. `took` lists what this item took in.
// `from` in `took` are the wishes that came with it, so that they leave again when it is put back.

export type Entry=Item&{id:string}
/** Items in 採用待ち that are better decided together. Claude finds them while comparing items and keeps them in mixes/<id>; the person's press only sets `state`.
 *  `near`: one influences the plan of another; the items stay and are adopted in one press. `same`: duplicates; the others are taken into `into`, with the conditions in `accept` (all, where nothing is given).
 *  `marks` is what each item was about when they were found: once one has changed, the proposal waits until it has been looked at again. */
export type Mix=StoredMix&{id:string}
/** One check that was run against one acceptance condition (`accept`, counted from 0). Any thread adds one to runs/<item>; the page needs no change. */
// `view` is what was really seen, `from` where the result came from, `rest` what has not been checked, `rows` what the screen shows beside what the survey found, `ask` a message that tries the same thing in the chat.
export {matches} from './rules'

const use=(n:string)=>{try{return Promise.resolve((globalThis as any).claude?.use?.(n)??null).catch(()=>null)}catch{return Promise.resolve(null)}}
const comments:Promise<any>=use('comments')
const db:Promise<any>=use('db')
export const canSend=async()=>{try{return (await (await comments)?.canSendToClaude())==='available'}catch{return false}}
type All={[id:string]:any}
/** The database may answer first with what this device kept from an earlier visit, or with only a part of a large collection (`fromCache`), and with the whole of it later. */
const WAIT=10000
type Heard={all?:All;to:((all:All)=>void)[];first:Promise<boolean>}
const heard:{[name:string]:Heard}={}
// What a press has just written comes back at once. The screen takes it in only after 保存しました has been seen.
let holding=false
const late=new Set<()=>void>()
export function hold(on:boolean){holding=on;if(!on){const all=[...late];late.clear();all.forEach(f=>f())}}
/** Starts reading a collection. Done before the page is shown, so that the data comes while the rules are being made ready. */
export function begin(name:string):Heard{
 const had=heard[name];if(had)return had
 // `first` is true once it has come whole (or, where only a part has come, after WAIT), or where the page has no database, and false where it could not be read after three tries.
 let came=(_:boolean)=>{},tries=0,due:any,part:any,whole=false
 const h:Heard=heard[name]={to:[],first:new Promise(r=>came=r)}
 // Many changes at once are shown once: each showing works the whole page out anew.
 const tell=()=>{due=undefined;if(holding){late.add(tell);return}for(const f of h.to)f(h.all!)}
 const failed=()=>{if(whole)return;if(++tries<3)setTimeout(listen,1500*tries);else came(false)}
 const listen=()=>db.then(d=>{if(!d)return came(true);d.collection(name).onSnapshot((s:any)=>{const first=!h.all;h.all=Object.fromEntries(s.docs.map((d:any)=>[d.id,readable(name,d.id,d.data())]));if(first)tell();else due||=setTimeout(tell,50)
  if(!s.metadata?.fromCache){whole=true;came(true)}else if(s.docs.length)part??=setTimeout(()=>came(true),WAIT)},failed)}).catch(failed)
 listen()
 return h
}
export function watch<T>(name:string,cb:(all:{[id:string]:T})=>void){const h=begin(name);h.to.push(cb);if(h.all)cb(h.all)}
const why:{[code:string]:string}={consent_required:'送信が許可されていないため、送信できませんでした。',rate_limited:'送信回数の上限に達しました。時間をおいて、もう一度押してください。'}
async function say(text:string,el:Element):Promise<string>{
 const c=await comments; if(!c) return 'この画面からは送信できません。プロジェクトのチャットで連絡してください。'
 // A button that has gone from the screen by now cannot be anchored to, so the page stands in for it.
 try{await c.sendToClaude({anchor:await c.anchorFor(el.isConnected?el:document.querySelector('#app')!),text});return ''}
 catch(e:any){return why[e?.code]??'送信を確認できませんでした。プロジェクトのチャットで連絡してください。'}
}
/** One press: tell Claude, then keep what the command says. Claude starts only after the comment, so nothing is written unless it went out. `bad` is why it did not, `lost` the documents that could not be kept. */
export async function carry(text:string,el:Element,writes:Write[]):Promise<{bad:string;lost:string[]}>{
 const bad=await say(text,el); if(bad) return{bad,lost:[]}
 return{bad:'',lost:await keep(writes)}
}
/** Keeps what a command says, and tells what could not be kept. */
export async function keep(writes:Write[]):Promise<string[]>{
 const d=await db,lost:string[]=[]; if(d)for(const w of writes)try{await(w.op==='delete'?d.doc(w.path).delete():d.doc(w.path)[w.op](w.data))}catch{lost.push(w.path)}
 return lost
}
/** What follows from a press that has already been sent. A document someone made meanwhile is only added to, never replaced. */
export async function put(path:string,save:object){try{await (await db)?.doc(path).update(save);return true}catch{return false}}
/** Any document as it is stored now, read the same way as the ones on the screen, so that the two can be compared. Null where there is none, or undefined where it cannot be read. */
export async function stored<T>(path:string):Promise<T|null|undefined>{try{const s=await (await db)?.doc(path).get(),[c,id]=path.split('/');return s?(s.exists?readable(c,id,s.data()) as T:null):undefined}catch{return undefined}}
/** The documents of a collection with this value, or undefined where they cannot be read. */
export async function among<T>(name:string,field:string,value:string):Promise<{[id:string]:T}|undefined>{try{const s=await (await db)?.collection(name).where(field,'==',value).get();return s&&Object.fromEntries(s.docs.map((d:any)=>[d.id,readable(name,d.id,d.data())]))}catch{return undefined}}
/** A document that is no longer needed. Where it can't be removed, it stays. */
export async function drop(path:string){try{await (await db)?.doc(path).delete()}catch{}}
/** A wish that names its own subject: sent to Claude, then kept with the others until it is sorted. */
export async function ask(text:string,w:Omit<Wish,'id'>,el:Element):Promise<{bad:string;note:string}>{
 const {bad,lost}=await carry(text,el,[{op:'set',path:'wishes/m'+w.at,data:w}])
 return{bad,note:lost.length?'送信しましたが、この画面に保存できませんでした。返信はプロジェクトのチャットで確認してください。':''}
}
/** The person has looked at what came back. */
export async function saw(id:string,where='answers'){try{await (await db)?.doc(where+'/'+id).update({seen:Date.now()})}catch{}}

// One line of the conversation. The page writes what was said; Claude adds `got` when it starts, then `reply` and the ids of any items made from it.
export type Said=StoredSaid&{id:string}
// `of` is what the conversation is about: the id of an item, or `product` / `harness` for a whole backlog. `about` is its name at that time, for whoever answers.
// `page` is when Claude inside the page began to answer, `fail` why it could not, `code` the reason as it was given to the page, `tries` the attempts that brought no reply. `request` is the title it gave a wish, and `handed` when the person sent that wish on to the thread.
/** Keep one line, or part of it, in the database. */
export async function keepSaid(id:string,save:object,fresh=false){try{const d=(await db)?.doc('talk/'+id);if(!d)return false;await (fresh?d.set(save):d.update(save));return true}catch{return false}}
/** What was measured on a phone, one document for each kind. */
export async function keepDevice(name:string,d:object){try{await (await db)?.doc('device/'+name).set(d)}catch{}}
/** The same for what must not be lost, such as a finished reply: tried again while the connection comes back. */
export async function keepSurely(id:string,save:object){for(const wait of[0,2000,6000]){if(wait)await new Promise(r=>setTimeout(r,wait));if(await keepSaid(id,save))return true}return false}
/** The person passes one line on to the thread: a wish to be organised, or a message Claude inside the page could not answer. */
export async function hand(s:Said,el:Element):Promise<string>{
 const bad=await say(s.request?`${s.about?`「${s.about}」への`:''}要望「${s.request}」を${s.of&&/^[A-Z]+-/.test(s.of)?'このアイテムの案に含めて':'アイテムに整理して'}ください：${s.said}${s.reply?`\n\n画面内のClaudeが理解した内容：${s.reply}`:''}`:(s.about?`「${s.about}」について：`:'')+s.said,el); if(bad) return bad
 await keepSaid(s.id,{handed:Date.now()})
 // A wish stands in the list of wishes from the moment it was sent, with what it is about.
 if(s.request)try{await (await db)?.doc('wishes/'+s.id).set({at:s.at,said:s.said,...(s.of?{of:s.of}:{})})}catch{}
 return ''
}
export async function talk(s:Said,el:Element):Promise<string>{
 const d=await db; if(!d) return 'この画面からは送信できません。プロジェクトのチャットで連絡してください。'
 const bad=await say((s.about?`「${s.about}」について：`:'')+s.said,el); if(bad) return bad
 const {id,...rest}=s
 try{await d.doc('talk/'+id).set({...rest,sent:Date.now()});return ''}catch{return '送信しましたが、この画面に保存できませんでした。返信はプロジェクトのチャットで確認してください。'}
}
export async function hear(id:string){try{await (await db)?.doc('talk/'+id).update({shown:Date.now()})}catch{}}
