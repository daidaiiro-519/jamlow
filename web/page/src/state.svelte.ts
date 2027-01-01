import type {Update,Remark,Security,Principles,Scenes,Playback,Shown,Data,Events} from './format'
import {later,used} from './commit'
import {wholeName} from './shape'
import {view,stateOf,type Kind} from './query'
import {draftWork,itemWork,lineOf,wishWork,type Doing} from './doing'
import {goalName,type Goal,type Of} from './goal'
import {wishOver} from './Wishes.svelte'
import {worksOf} from './session'
import type {Asked,Me} from './person'
import {weekOf} from './measure'
import {phone,type Device,type Seen} from './device'
import {type Structure,type Inside} from './structure'
import type {Words} from './words'
import type {Operation} from './operate'
import {type Status,type Wish,type Entry,type Order,type Said,type Mix,type Run as RunOf} from './send'

export const label=(i:any)=>i.e?.fix?'整理を修正しています。完了後に通知します':i.e?.want?'Claudeが案を作成しています。完了後に通知します':'優先順位の高いアイテムから作成します'
export const calm=()=>matchMedia('(prefers-reduced-motion:reduce)').matches
// Which work the character shows: talking over plans, making, checking, waiting for the person, or done.
export const workOf=(i:{id:string;stage:string}):number=>({wait:0,choose:0,making:app.v.leftOf(i.id).length||app.v.testing.includes(i.id)?2:1,check:3,done:4} as {[k:string]:number})[i.stage]??-1
export const goes=(id:string,a:any)=>a.works?'実装中':'実装待ち'
// Everything that is over stands in one place, one kind at a time.
export const PAST=['要望','採用','差し戻し','統合・取り下げ']
export const LISTS:{[k:string]:string}={session:'セッション',history:'履歴',review:'振り返り'}
/** The names of the two backlogs, the tabs beside the session. */
export const TABS={product:'プロダクト',harness:'作り方'}
/** Where the way back leads, as it is named on the button: the list an item was opened from, or the backlog of the kind shown. */
export const backTo=(list='')=>LISTS[list]??TABS[app.kind]
/** The same for a screen that lies over another one. */
export const backSide=()=>{const open=app.sides.at(-1)?.open;return open&&open!=='session'?'前の画面':backTo(open)}
// Behind each point of 振り返り stands the table it was taken from, a screen of its own.
export const REVIEW:{[k:string]:string}={'review-playback':'プレイバック','review-week':'判断とやり直し','review-same':'同じ指摘','review-usage':'使用量','review-cause':'使用量の原因','review-next':'次の改善'}
Object.assign(LISTS,REVIEW)
export const tabOf=(s:string)=>['実装待ち','実装中'].includes(s)?'実装中':['受け入れ待ち','完了','案の作成待ち'].includes(s)?s:'採用待ち'
export const clockOf=(t?:number)=>t?new Date(t).toLocaleString('ja-JP',{month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit'}):''
export const doingOf=(i:{id:string;stage:string;st?:Status})=>itemWork(i,app.doing)
export const whole=(w:Words)=>!!w?.ask&&!!w.trouble&&w.accept?.length>0&&w.answers?.length>0&&w.answers.every(a=>a.name&&a.out&&a.said&&a.picture)&&(w.answers.length===1||w.answers.some(a=>a.name===w.pick?.name))
export const stands=()=>new Map(app.v.list.filter(i=>i.kind===app.kind).map(i=>[i.id,i.stage]))
// A wide screen lies on its side and is at least 1024px wide: a tablet turned sideways, a PC. No tablet held upright reaches 1100px, so from there on the width alone decides. Every other screen is one column, as on a phone. Its look is in wide.css.
// The window's own size is asked, whenever it changes: a real iPad on its side once kept the one column, as the notice of a media query had not come.
export const isWide=()=>innerWidth>=1100||innerWidth>=1024&&innerWidth>innerHeight
/** `unsaved`: nothing was kept. `part`: some documents were. `back`: those were taken back. */
/** `seen` is what the screen showed when a press was made that could not even be read for: only then it is not known yet whether somebody else has changed it. */
export type Stuck={seen?:{[path:string]:any};stage:'unsaved'|'part'|'back';what:string;o:Operation;then:()=>void;why?:string}
export class App{
 wide=$state(isWide())
 open=$state('')
 // The work whose usage is explained. After loading again it is the newest one that stands out.
 cause=$state('')
 copied=$state('')
 sent=$state<{[id:string]:Status}>({})
 moved=$state<string[]>([])
 // Plans and conditions of an item are read from the database (`plans/<id>`), so adding an item needs no new version of this page. One that is incomplete is left as 案の作成待ち.
 words=$state.raw<{[id:string]:Words}>({})
 ready=$state(false)
 sending=$state('')
 problem=$state('')
 // A press that could not be kept, or only in part, and what was kept without Claude being told of it (act.svelte.ts, Unkept.svelte).
 stuck=$state.raw<Stuck>()
 unsent=$state.raw<{why:string;texts:string[]}>()
 // How many dialogs show `stuck` themselves; where none does, the page shows it at its lower edge.
 shows=$state(0)
 halfway=$derived(this.stuck?.stage==='part')
 why=$state('')
 writing=$state(false)
 clock=$state(Date.now())
 week=$derived(weekOf(this.clock))
 all=$state(false)
 news=$state(false)
 fresh=$state<string[]>([])
 // Items made from what the person said, and the order to decide them in. Both change without a new version of this page.
 wishes=$state<Wish[]>([])
 entries=$state<Entry[]>([])
 order=$state<Order>({ids:[]})
 kind=$state<Kind>('product')
 draft=$state<string[]|null>(null)
 touched=$state<string[]>([])
 said=$state<Said[]>([])
 talking=$state(false)
 talkAt=$state<string>('product')
 runs=$state.raw<{[id:string]:{list:RunOf[];inside?:Inside}}>({})
 // What the product is made of. It is shown in one place only, on the goal's screen.
 structures=$state.raw<{[k in Of]?:Structure}>({})
 structure=$derived(this.structures[this.kind])
 // Cuts of the real screens are large, so they are fetched with the item that is opened, not at the start.
 shots=$state.raw<{[id:string]:{[name:string]:string}}>({})
 // The person's other products, each with its page, and the name of this one. Nothing where this is the only one.
 products=$state.raw<NonNullable<Data['product']>['products']>()
 // What the product can do, by the scene of use, and its screens as they are now, each read when it is looked at.
 scenes=$state.raw<Scenes>()
 screens=$state.raw<{[name:string]:{[item:string]:Shown}}>({})
 unread=$state.raw<string[]>([])
 // The 検証環境 and the 正式版 run this same file. Only the 検証環境 has place.json beside it, which names the 正式版.
 formal=$state('')
 // On a phone, the 検証環境 measures each screen the person opens, once it has settled, and keeps what it saw. The 正式版 does not.
 devices=$state.raw<{[name:string]:Device}>({})
 found=$state.raw<Seen>()
 device=$derived(this.devices[phone]??Object.values(this.devices).sort((a,b)=>b.at-a.at)[0])
 mixes=$state<Mix[]>([])
 // The goals of the product and of the harness; the switch on home decides which one is shown. Until one is stored, home keeps its plain heading.
 goals=$state.raw<{[k in Of]?:Goal}>({})
 goal=$derived(this.goals[this.kind])
 // The principles and the glossary open over any screen, from the button at its top.
 // They are Jamlow's own and the same whichever product is being made with it, so they belong to the page; the goal and the items are the product's.
 reading=$state(false)
 // What Claude is doing now, and which goal it is making a draft for.
 doing=$state.raw<{[id:string]:Doing}>({})
 // A newer version of this page, which the plugin brings. What this page already holds is no news.
 update=$state.raw<Update>()
 newer=$derived(this.update&&later(this.update.version,used)?this.update:undefined)
 // What the daily check for vulnerabilities found in what the product is built with.
 security=$state.raw<Security>()
 principles=$state.raw<Principles>()
 // The last time the six looked back.
 playback=$state.raw<Playback>()
 // What the person said more than once, and what was done about it.
 remarks=$state.raw<{[id:string]:Remark}>({})
 // How the person wants to be shown in the session, and the picture they asked Claude to fetch.
 me=$state.raw<Me>()
 asked=$state.raw<Asked>()
 wishDoing=$derived(Object.fromEntries(this.wishes.flatMap(x=>{const d=wishWork(x,this.doing);return d?[[x.id,lineOf(d,this.clock)]]:[]})))
 // What happened, a document for each item.
 events=$state.raw<{[id:string]:Events}>({})
 drafting=$derived(draftWork(this.kind,this.goal,this.doing))
 v=$derived(view({words:this.words,sent:this.sent,entries:this.entries,wishes:this.wishes,order:this.order,runs:this.runs,said:this.said,goals:this.goals,structures:this.structures,scenes:this.scenes,mixes:this.mixes,doing:this.doing,newer:this.newer,security:this.security,principles:this.principles,remarks:this.remarks,events:this.events},{open:this.open,kind:this.kind,talking:this.talking,week:this.week}))
 // The work of the session: that of both backlogs, since one character may work on either.
 works=$derived(worksOf({list:this.v.list,shaped:this.v.shaped,goals:this.goals,doing:this.doing,leftOf:this.v.leftOf,testing:this.v.testing,heldBy:this.v.heldBy,planned:id=>!!this.words[id],ripe:this.v.both.filter(b=>b.ripe).map(b=>b.kind)},this.clock))
 old=$derived(this.v.back.filter(i=>!this.fresh.includes(i.id)))
 allNews=$state(false)
 shown=$derived(this.draft?this.draft.map(id=>this.v.list.find(i=>i.id===id)!).filter(Boolean):[])
 here=$derived(this.v.path.findIndex(i=>['check','choose','wait'].includes(i.stage)))
 gap=$derived(this.v.path.length>1?256/(this.v.path.length-1):0)
 dot=$derived(this.v.path.length>8?0:this.v.path.length>5?10:13)
 it=$derived(this.v.item(this.open))
 w=$derived(this.words[this.open]&&{...this.words[this.open],accept:this.v.acceptOf(this.open)})
 st=$derived(this.it?.st)
 // Whether the screen of the structure begins with what the product can do.
 product=$derived(this.kind==='product'&&this.v.scenes.length>0)
 ended=$derived(!!this.it&&['out','void'].includes(this.it.stage))
 // A wish about this item that Claude is still working on, and the newest one it has answered.
 holding=$derived(this.v.heldBy(this.open))
 wished=$derived(this.holding[0])
 replied=$derived(this.wishes.find(w=>w.of===this.open&&w.answered&&w.note&&!w.done))
 // The items made from the same wishes, this one among them.
 beside=$derived(this.v.besideOf(this.it))
 lacking=$state(false)
 // Once decided, an item keeps the screen it was decided on; the decision, its reason and how far it has got are added above the same plans.
 fixed=$derived(!!this.it?.a&&!!this.w&&!['choose','out'].includes(this.it.stage))
 review=$derived(this.fixed)
 busy=$derived(this.it?.stage==='wait'||this.it?.stage==='making'&&!this.v.testing.includes(this.it.id))
 step=$derived(!this.it?0:this.it.stage==='done'?3:this.it.stage==='check'?2:1)
 steps=$derived(['採用',this.step>1?'実装':this.it?.stage==='making'?'実装中':this.it?.stage==='wait'?'案の作成待ち':'実装待ち',this.step===2?'受け入れ待ち':'受け入れ'])
 // How each condition turned out is only shown while the thing that was checked is still in place.
 // Once an item is built and what it changed is known, that and the real screens stand for it; the picture it was adopted on is folded, so that nothing is shown in two versions.
 inside=$derived(this.fixed&&!this.ended&&this.it?.stage!=='making'?this.runs[this.open]?.inside:undefined)
 single=$derived(this.w?.answers.length===1&&!this.w.answers[0].picture)
 proven=$derived(!!this.it&&['check','done'].includes(this.it.stage))
 // An item opened from the list of wishes or from the adoptions leads back to the same place there.
 // Home shows one status at a time: the counts stand in a row, and the pressed one gives the list below.
 tabs1=$state<{[k:string]:string}>({})
 kindOfItem=$derived(Object.fromEntries(this.v.list.map(i=>[i.id,i.kind])))
 mine=$derived(this.v.shaped.filter(w=>(w.items.length?w.items.map(i=>this.kindOfItem[i.id]):['product']).includes(this.kind)))
 hist=$derived(this.v.history.filter(a=>this.kindOfItem[a.id]===this.kind))
 wants=$derived(this.mine.filter(w=>!wishOver(w)).length)
 tabs=$derived(['案の作成待ち','採用待ち','実装中','受け入れ待ち','完了'].map(name=>({name,n:name==='完了'?this.v.done.length:(this.v.lead&&tabOf(stateOf(this.v.lead))===name?1:0)+this.v.groups.filter(g=>tabOf(g.name)===name).reduce((n,g)=>n+g.items.length+g.mixes.reduce((m,x)=>m+x.items.length,0),0)})))
 tab=$derived(this.tabs1[this.kind]??(['受け入れ待ち','実装中','採用待ち','案の作成待ち'].find(n=>this.tabs.find(s=>s.name===n)!.n>(this.v.lead&&tabOf(stateOf(this.v.lead))===n?1:0))??'完了'))
 fromList=$state('')
 allWishes=$state(false)
 pastOpen=$state('')
 // An item opened from the ones it was put together with leads back to them.
 // 履歴 and 構成 open from the top bar of every screen and lead back to that screen and place.
 sides=$state<{open:string;y:number;list:string;kind?:Of}[]>([])
 pastAt=$state<{[k:string]:string}>({})
 pastNow=$derived(this.pastAt[this.kind]??'採用')
 // 振り返り looks back on finished work: before the first item of the harness is done, only a work that took far more than usual is worth looking back on.
 reviews=$derived(this.kind==='harness'&&(this.v.done.length>0||this.v.spent.heavy.length>0||!!this.playback))
 // The improvements Claude found in the data of the work, which wait for the person, in the order of the backlog.
 improving=$derived(this.v.mine.filter(i=>i.kind==='harness'&&i.stage==='choose'&&i.e?.improve))
 overWishes=$derived(this.mine.filter(wishOver))
 openWishes=$derived(this.mine.filter(w=>!wishOver(w)))
 pastN=$derived(({'要望':this.overWishes.length,'採用':this.hist.length,'差し戻し':this.hist.filter(a=>a.back.length).length,'統合・取り下げ':this.v.over.length} as {[k:string]:number})[this.pastNow])
 fromMix=$state('')
 mixed=$derived(this.v.mixes.find(m=>m.id===this.open))
 // On a question drawn as a diagram, the answer being looked at is the one the button below decides.
 seen=$state('')
 bell=$state<HTMLElement>()
 shut=$state<HTMLElement>()
 // A decision: the reason is asked for on the comparing screen, at the moment of deciding, and may be left out.
 told=$state(false)
 altering=$state(false)
 asking=$state('')
 sheet=$state<HTMLElement>()
 // Adopting one plan settles the items it overlaps with in the same press. A plan that contradicts an adopted one asks which of the two stands.
 clash=$derived(this.asking&&this.w?this.v.clashOf(this.open,this.asking):[])
 folds=$derived(this.v.foldsOf(this.open))
 // Checking the finished thing: each condition is taken to the real place, framed there, with what to do and what should come of it.
 walk=$state<{id:string;n:number}|null>(null)
 frame=$state<{x:number;y:number;w:number;h:number;top:number;end:number}|null>(null)
 stop=$derived(this.walk?this.v.stops(this.walk.id)[this.walk.n]:undefined)
 judge=$derived(!!this.walk&&this.v.list.find(i=>i.id===this.walk!.id)?.stage==='check')
 // The person's own judgement of each condition while checking; it only decides what the last button offers.
 marks=$state<{[n:number]:boolean}>({})
 over=$derived(this.judge&&!!this.walk&&this.walk.n>=this.v.stops(this.walk.id).length)
 missed=$derived(this.walk?this.v.stops(this.walk.id).filter((_,n)=>this.marks[n]===false):[])
 // What is missing is asked for right where a condition was found not to be met, and goes along when the item is sent back.
 telling=$state(false)
 notes=$state<{[n:number]:string}>({})
 // Claude inside the page answers here, not in the panel, so closing the panel does not stop a reply.
 live=$state<{[id:string]:string}>({})
 // The conversation of what is on the screen: an item, or the whole backlog. A new reply elsewhere is reached from home and from the notices.
 about=$derived(this.walk?.id??this.it?.id)
 place=$derived(this.about??this.kind as string)
 heard=$derived(this.about?this.v.answered.some(s=>this.v.targetOf(s)===this.about):this.v.heardHere.length>0)
 // One entry for wishes and questions, always at the bottom. A row of its own, or only the character where the bottom already holds an adoption, an acceptance or an order to save.
 taken=$derived(!!this.walk)
 decks=$derived(!!this.it&&!!this.w&&this.it.stage!=='wait'&&!this.single&&!this.ended&&(!this.fixed||this.it.a?.name!==(this.v.answerOf(this.open,this.seen)??this.w.answers[0]).name))
 asks=$derived(!this.taken&&!this.decks&&!this.draft)
 toWhom=$derived(this.it?'このアイテム':this.open==='goal'?this.drafting&&this.goal?.done?'次のゴール':goalName(this.kind):wholeName(this.kind))
 awaited=$derived(this.it?this.said.some(s=>!s.reply&&!s.fail&&this.v.targetOf(s)===this.it!.id):this.v.waiting)
 // A phone stops a page that is left, and the reply with it. One that was being written in this page ends and starts again by itself (reply.ts);
 // one left behind by a page that is gone is written again as soon as somebody opens it. Once for each opening.
 settled=$state(false)
}
export const app=new App()
