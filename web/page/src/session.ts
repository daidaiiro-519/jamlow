// The session: the work going on now and who of the six takes it. It is worked out from the items, the wishes and what Claude says of its stage (doing.ts); nothing of it is stored.
import type {Item,Kind} from './query'
import type {Shaped} from './shape'
import {ago,unbegun,askedOf,late,lineOf,stopOf,waitOf,wishWork,itemWork,draftWork,goalWorkName,type Doing} from './doing'
import {goalName,sortOf,usable,type Goal} from './goal'
export type Member='dig'|'jam'|'mix'|'flow'|'live'|'tune'
export type Look='play'|'hold'|'rest'
/** play 作業中, you あなたの操作待ち, stop 更新なし, wait 開始前: nobody takes it yet. */
export type State='play'|'you'|'stop'|'wait'
/** What the person has to do. */
export type Turn='採用'|'受け入れ'|'操作'
/** `task` is the step in one word, `line` the same with what is known of it. `turn` and `to` stand where the person has to act: what kind it is, and the screen it is done on. `asked` tells whether a stopped work was asked to go on, and is absent where nobody can ask; `begin` that it never began. */
export type Work={id:string;who:Member;state:State;title:string;task:string;line:string;at:number;turn?:Turn;to?:string;kind:Kind;asked?:boolean;begin?:boolean}
export type Person={name:string;role:string;part:string;means:string;plays:string;is:string;says:string}
export const members:Record<Member,Person>={
 dig:{name:'ディゴ',role:'Dig',part:'要望の確認',means:'課題と中身を深く知る',plays:'ウッドベース',is:'「なんで？」と聞きたがる、聞き上手',says:'なんで？'},
 jam:{name:'ジャム',role:'Jam',part:'案の作成',means:'仲間とAIで、即興で創る',plays:'ギター',is:'ひらめき担当',says:'ひらめいた！'},
 mix:{name:'ミック',role:'Mix',part:'案の比較',means:'案を比べて整理し、決める',plays:'ピアノ',is:'落ち着いたまとめ役',says:'まとめるね'},
 flow:{name:'フロウ',role:'Flow',part:'実装',means:'夢中になれる時間',plays:'ドラム',is:'夢中になると止まらない、リズムの要',says:'いい感じ！'},
 live:{name:'リブ',role:'Live',part:'検証',means:'届けて、反応を見る',plays:'ボーカル',is:'使う人の反応をよく見る、本番に強い人',says:'どうだった？'},
 tune:{name:'チュン',role:'Tune',part:'作り方',means:'作り方を見直す',plays:'サックス',is:'ズレに気づく、耳のいい人',says:'ズレてる？'}}
export const ids=Object.keys(members) as Member[]
/** What the button of each turn says. */
export const does:Record<Turn,string>={採用:'案を確認',受け入れ:'結果を確認',操作:'操作を確認'}
/** Who takes a stage, by the name Claude gave it; `usual` where the name says nothing. 「実装案の検証」 is a check, so what is done comes before what it is done to. */
const ofStep=(name:string,usual:Member):Member=>/要望|調査/.test(name)?'dig':/検証|検査|テスト|受け入れ/.test(name)?'live':/比較/.test(name)?'mix':/設計|実装|修正/.test(name)?'flow':/案/.test(name)?'jam':/変更/.test(name)?'flow':usual
type Goals={[k in Kind]?:Goal}
type From={list:Item[];shaped:Shaped[];goals:Goals;doing:{[id:string]:Doing};leftOf:(id:string)=>string[];testing:string[];heldBy:(id:string)=>{id:string}[];planned:(id:string)=>boolean}
/** Every work that is not finished, the newest first within each state. */
export function worksOf({list,shaped,goals,doing,leftOf,testing,heldBy,planned}:From,now:number):Work[]{
 const out:Work[]=[],step=(d:Doing)=>d.steps[d.step]
 const told=(d:Doing,to:string)=>d.wait?{state:'you' as State,task:step(d),line:d.wait.text,at:d.wait.at,turn:'操作' as Turn,to}:{state:(late(d,now)?'stop':'play') as State,task:step(d),line:lineOf(d,now),at:d.beat}
 const held=new Set<string>(),begun=(id:string)=>testing.includes(id)?'検証':'実装'
 for(const i of list){
  if(!['wait','choose','making','check','decided'].includes(i.stage))continue
  const add=(who:Member,w:Omit<Work,'id'|'who'|'title'|'kind'>)=>out.push({id:i.id,title:i.title,kind:i.kind,...w,who:i.kind==='harness'?'tune':who})
  const wishes=heldBy(i.id),wish=wishes.map(w=>doing[w.id]).find(Boolean),d=itemWork(i,doing)??wish;for(const w of wishes)held.add(w.id)
  const usual:Member=i.stage==='wait'?'jam':testing.includes(i.id)?'live':'flow',who=d?ofStep(step(d),usual):usual,asks=waitOf(i,doing),stop=stopOf(i,doing,now)
  if(asks)add(who,{state:'you',task:d?step(d):begun(i.id),line:asks.text,at:asks.at,turn:'操作',to:i.id})
  else if(i.stage==='choose')add('mix',{state:'you',task:'案の採用',line:'案を比較し、採用する案を判断',at:i.at,turn:'採用',to:i.id})
  else if(i.stage==='check')add('live',{state:'you',task:'結果の受け入れ',line:'結果を確認し、受け入れるか、差し戻すかを判断',at:i.at,turn:'受け入れ',to:i.id})
  else if(d)add(who,{...told(d,i.id),asked:askedOf(i,d.beat,now)})
  else if(wishes.length)add('dig',{state:'wait',task:'要望の確認',line:'要望の確認は未開始',at:i.at})
  else if(i.stage==='wait')add(planned(i.id)?'mix':'jam',{state:'wait',task:planned(i.id)?'案の比較':'案の作成',line:planned(i.id)?'案の比較は未開始':'案の作成は未開始',at:i.at})
  else if(stop)add(who,{state:'stop',begin:i.stage==='decided',asked:stop.asked,task:begun(i.id),line:i.stage==='decided'?unbegun(stop.at,now):`${begun(i.id)}・${ago({steps:[],step:0,at:stop.at,beat:stop.at},now)}`,at:stop.at})
  else add(who,{state:'wait',task:begun(i.id),line:i.start?.line||i.a?.later||i.st?.note||leftOf(i.id)[0]||`${begun(i.id)}は未開始`,at:i.at})
 }
 for(const w of shaped){
  if(held.has(w.id))continue
  const d=wishWork(w,doing),title=w.name??w.said,kind:Kind=w.of==='harness'?'harness':'product'
  if(d&&!w.done&&!w.off)out.push({id:w.id,title,kind,who:ofStep(step(d),'dig'),...told(d,'')})
  else if(w.state==='整理中')out.push({id:w.id,title,kind,who:'dig',state:'wait',task:'要望の確認',line:'要望の確認は未開始',at:w.at})
 }
 for(const k of ['product','harness'] as Kind[]){const g=goals[k],d=draftWork(k,g,doing),who=(m:Member)=>k==='harness'?'tune' as const:m
  // The draft of a goal waits for its adoption like the plans of an item.
  if(usable(g)&&g.next)out.push({id:k,kind:k,title:sortOf(g)==='add'?'達成条件の追加案':sortOf(g)==='change'?'ゴールの変更案':g.text?'次のゴール案':`${goalName(k)}案`,who:who('mix'),state:'you',task:'ゴール案の採用',line:'内容を確認し、採用するかを判断',at:g.next.at??0,turn:'採用',to:'goal'})
  else if(d)out.push({id:k,kind:k,title:goalWorkName(!!g?.done),who:who(ofStep(step(d),'jam')),...told(d,'goal')})}
 return out.sort((a,b)=>b.at-a.at)
}
export const count=(l:Work[],...s:State[])=>l.filter(w=>s.includes(w.state)).length
/** Work that has not begun is nobody's yet, so it moves no one. */
export const lookOf=(l:Work[]):Look=>l.some(w=>w.state==='play')?'play':count(l,'you','stop')?'hold':'rest'
/** What stands above a character: the person's turn first, then what goes on, then what stopped. */
export const topOf=(l:Work[])=>{const on=(['you','play','stop'] as const).flatMap(s=>l.filter(w=>w.state===s));return on.length?{work:on[0],more:on.length-1}:undefined}
export const signOf=(w:Work)=>w.state==='you'?`${w.turn}待ち`:w.state==='stop'?`${w.task}・更新なし`:w.task
/** The page's title is the name of the product, or 「Jamlow」 until somebody gives it another one. */
export const sessionName=()=>document.title.replace(/の?\s*[（(]?検証環境[）)]?/,'').replace(/(.)の?\s*Jamlow\s*$/,'$1').trim()||'Jamlow'
