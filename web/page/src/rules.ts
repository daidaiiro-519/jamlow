// The rules of the backlog run here as they do in the local app: they are written in Go (jamlow, internal/rules) and built into this page as WebAssembly.
// This file only carries questions and answers across, as JSON. What a press changes and when it is refused is decided there, never here.
import './wasm_exec.js'
import packed from './rules.wasm.gz?url'
import type {Goal,Press,Of} from './goal'
import type {Words} from './words'
import type {Update,Security,Principles,Doing,Playback,Events,Event as Happened,Pending} from './format'
import type {StatusName} from './statuses'
import type {Stage} from './query'
import type {Status,Entry,Order,Run,Mix,Wish} from './send'
export type Stored={words:{[id:string]:Words};sent:{[id:string]:Status};entries:Entry[];order:Order;runs:{[id:string]:{list:Run[]}};goals:{[k in Of]?:Goal};mixes?:Mix[];wishes?:Wish[];doing?:{[id:string]:Doing};update?:Update;security?:Security;principles?:Principles;playback?:Playback;events?:{[id:string]:Events}}
/** One document. `set` replaces it, `update` changes the given fields only, `delete` takes it away. */
export type Write={op:'set'|'update'|'delete';path:string;data?:any}
/** `text` is what Claude is told; the first of the writes goes with it, the others follow from it. `event` tells what happened, and is kept with them. */
export type Command={text:string;writes:Write[];event?:Happened}
/** What happened to an item, as the person reads it. `kind` is what the rules and the counts go by, never the words. */
export type Moment={id:string;at:number;kind:string;by:'person'|'claude';via?:'page'|'chat';name:string;plan?:string;said?:string;reason?:string}
export type Refused={refused:string}
export const refused=(c:Command|Refused):c is Refused=>'refused' in c
declare const Go:any
/** Holds once the rules can be asked; the page is shown only then. */
export const ready:Promise<void>=(async()=>{
 // Compiled while it is still being unpacked, and unpacked by a plain loop: both are what takes the time on a phone.
 const text=atob(packed.slice(packed.indexOf(',')+1)),bytes=new Uint8Array(text.length),go=new Go()
 for(let i=0;i<text.length;i++)bytes[i]=text.charCodeAt(i)
 const wasm=new Blob([bytes]).stream().pipeThrough(new DecompressionStream('gzip'))
 go.run((await WebAssembly.instantiateStreaming(new Response(wasm,{headers:{'content-type':'application/wasm'}}),go.importObject)).instance)
})()
const ask=(q:object)=>{const a=JSON.parse((globalThis as any).jamlowRules(JSON.stringify(q)));if(a?.error)throw new Error(a.error);return a}
/** Pictures and texts of a plan are of no concern to a rule, and would only make the question long. */
const slim=(w:Words)=>({ask:w.ask,trouble:w.trouble,answers:w.answers.map(named),accept:w.accept.map(({id,name})=>({id,name}))})
const named=({name,said}:Words['answers'][number])=>({name,said})
let plans:Stored['words'],short:object
const wordsOf=(w:Stored['words'])=>{if(w!==plans){plans=w;short=Object.fromEntries(Object.entries(w).map(([id,x])=>[id,slim(x)]))}return short}
const press=(s:Stored,p:object):Command|Refused=>ask({state:{...s,words:wordsOf(s.words),events:eventsOf(s.events)},press:{...p,via:'page'}})
/** Every document that has to be read before a command is kept: those it changes, and those of its events. */
export const touchOf=({event,writes}:Command):string[]=>event?ask({touch:{event,writes}}):[...new Set(writes.map(w=>w.path))]
/** All writes of a command in the order they are made, with its event: it is noted first and kept last. */
export const withEvent=({text,event,writes}:Command,was:{[path:string]:any}):Write[]=>event?ask({keep:{event,text,writes,was}}):writes
/** What is left of an operation that stopped halfway. */
export const restOf=(of:string,pending:Pending,now:{[path:string]:any}):Write[]=>ask({rest:{of,pending,now}})

export type With={reason?:string;olds?:string[];folds?:string[];t:number}
export const adoptPlan=(s:Stored,id:string,name:string,{reason,olds,folds,t}:With)=>press(s,{do:'adopt',id,name,text:reason,olds,folds,t})
export const keepOld=(s:Stored,id:string,old:string,t:number)=>press(s,{do:'keep',id,old,t})
export const mix=(s:Stored,id:string,what:'mix'|'apart'|'undo',t:number)=>press(s,{do:'mix',id,what,t})
export const adoptMix=(s:Stored,id:string,picks:{[id:string]:string},folds:{[id:string]:string[]},t:number)=>press(s,{do:'adoptMix',id,picks,each:folds,t})
export const restore=(s:Stored,id:string,t:number)=>press(s,{do:'restore',id,t})
export type Step='redo'|'undone'|'reopen'|'why'|'accept'|'refuse'
export const step=(s:Stored,id:string,what:Step,{text,t}:{text?:string;t:number})=>press(s,{do:'step',id,what,text,t,zone:-new Date().getTimezoneOffset()})
/** What the page itself has seen working ends the work on it, where every condition has its result. */
export const finishWork=(s:Stored,id:string,t:number):Command|Refused=>ask({state:{...s,words:wordsOf(s.words),events:eventsOf(s.events)},work:{do:'finish',id,t}})
export const reorder=(s:Stored,ids:string[],moved:string[],t:number)=>press(s,{do:'reorder',ids,moved,t})
export const correct=(s:Stored,id:string,text:string)=>press(s,{do:'correct',id,text})
export const hurry=(s:Stored,id:string,t:number)=>press(s,{do:'hurry',id,t})
export const goOn=(s:Stored,id:string,t:number)=>press(s,{do:'goOn',id,t})
export const resume=(s:Stored,id:string,stage:string,t:number)=>press(s,{do:'resume',id,text:stage,t})
export const renew=(s:Stored,t:number)=>press(s,{do:'renew',t})
export const guard=(s:Stored,t:number)=>press(s,{do:'guard',t})
export const mend=(s:Stored,name:string,t:number)=>press(s,{do:'mend',name,t})
/** Adds what is proposed to the product's principles, or leaves it out. `all` adds every proposal at once. */
export const principle=(s:Stored,id:string,what:'add'|'decline'|'all',t:number)=>press(s,{do:'principle',id,what,t})
/** Takes back what the last look back hands to the works that follow. */
export const cancelNext=(s:Stored,t:number)=>press(s,{do:'playback',what:'cancel',t})
export const takeBack=(s:Stored,id:string,t:number)=>press(s,{do:'takeBack',id,t})
/** Puts what somebody sent on GitHub into the backlog, or leaves it out. */
export const triage=(s:Stored,id:string,what:'add'|'decline',t:number)=>press(s,{do:'triage',id,what,t})
export const pressGoal=(s:Stored,k:Of,what:Press,said:string,t:number)=>press(s,{do:'goal',id:k,what,text:said,t})

/** What the lists need from the rules: what is not compared yet, what checks left open, which adoptions contradict a plan, what an adoption takes in, which items can be put together, how far the goals are, which wishes hold up an item, what the work on an item is expected to use, how much finished work usually takes, in which stage every item is, what an adopted one waits for before it begins, which result stands for each condition (-1 for none), where the conditions of an item are written that took in others, and what happened to every item, the oldest first. */
export type Facts={uncompared:{[id:string]:string[]};left:{[id:string]:{accept:number;rest:string}[]};clash:{[id:string]:{[plan:string]:string[]}};folds:{[id:string]:string[]};mixes:{[id:string]:{mixable:boolean;merged:boolean}};goals:{[k in Of]?:{met:boolean[];ripe:boolean}};held:{[id:string]:string[]};estimates:{[id:string]:Estimate};usual:Usual;items:{[id:string]:{stage:Stage;status:StatusName}};starts:{[id:string]:Start};proof:{[id:string]:number[]};conditions:{[id:string]:{item:string;at:number}[]};history:{[id:string]:Moment[]}}
/** When the work on an adopted item can begin: `on` are the items whose completion it waits for, `ask` what only the person can decide, `line` either in words. With none of them it can begin since `at`. */
export type Start={on?:string[];ask?:string;line?:string;at:number}
/** What the work on an item is expected to use, in tokens, and how many finished items tell so. */
export type Estimate={tokens:number;items:number}
/** What one finished item took: all tokens, those of the conversations and of the checks outside of them, how often Claude was asked, the tokens of one request, and the requests of each stage. What isn't known is left out. */
export type Amount={total?:number;used?:number;checks?:number;requests?:number;each?:number;plan?:number;build?:number;after?:number}
/** A finished work beside the usual one. `runs` is how often there were checks, and `part` says that the total is at least so much. */
export type Load=Amount&{items:string[];runs?:number;part?:boolean;times?:number;by?:'used'|'requests';heavy?:boolean;cause?:'requests'|'each'|'checks';causeTimes?:number;also?:boolean}
export type Usual=Amount&{works:Load[];time:Paces}
/** How long the checks of a work took, in seconds: `again` is the part for those that had run before, and `by` tells it by reason, without one for the first run. `untold` says that the results on GitHub could not be read. */
export type Pace={items:string[];total:number;again:number;by?:{why?:'main'|'fix'|'again'|'local';took:number}[];slow?:Slow[];untold?:boolean}
export type Slow={name:string;took:number;usual:number;times:number}
/** The last works together and each of them. `lasting` are the last ones where every one repeated checks. */
export type Paces=Pace&{works:Pace[];usual?:Slow[];lasting?:Pace}
let last='',known:Facts
/** What an event changed is told by the names of the documents only. */
const brief=new WeakMap<object,object>()
const eventsOf=(all:Stored['events']={})=>Object.fromEntries(Object.entries(all).map(([id,d])=>{let b=brief.get(d);if(!b)brief.set(d,b={list:Object.fromEntries(Object.entries(d.list).map(([k,e])=>[k,{...e,mark:undefined,changes:e.changes?.map(c=>({path:c.path}))}]))});return[id,b]}))
export function factsOf({words,sent,entries,runs,goals,mixes,wishes,events}:Pick<Stored,'words'|'sent'|'entries'|'runs'|'goals'|'mixes'|'wishes'|'events'>):Facts{
 const q=JSON.stringify({state:{words:wordsOf(words),sent:Object.fromEntries(Object.entries(sent).map(([id,{answer,at,since,state,by,step,miss,doneAt,reason,log}])=>[id,{answer,at,since,state,by,step,miss,doneAt,reason,log}])),events:eventsOf(events),entries,mixes,wishes:wishes?.filter(w=>w.of).map(({id,of,done,answered,off})=>({id,of,done,answered,off})),runs:Object.fromEntries(Object.entries(runs).map(([id,r])=>[id,{list:r.list?.map(({accept,of,at,want,got,rest})=>({accept,of,at,want,got,rest}))}])),
  goals:Object.fromEntries(Object.entries(goals).map(([k,g])=>[k,g&&{...g,log:undefined,conds:g.conds?.map(({name,items,now})=>({name,items,now:now&&{level:now.level,left:now.left.map(l=>({text:l.text}))}})),next:g.next&&{text:g.next.text,fresh:g.next.fresh,conds:g.next.conds?.map(({name,items})=>({name,items}))}}]))}})
 if(q!==last){known=JSON.parse((globalThis as any).jamlowRules(q));last=q}
 return known
}
/** What a goal says about itself. */
export type Draft={usable:boolean;sort:'fresh'|'add'|'change'|'';added:string[];removed:string[]}
const drafts=new WeakMap<object,Draft>()
export const draftOf=(g:Goal|undefined|null):Draft=>{if(!g)return{usable:false,sort:'',added:[],removed:[]};let d=drafts.get(g);if(!d)drafts.set(g,d=ask({goal:{text:g.text,conds:g.conds?.map(c=>({name:c.name,items:c.items})),next:g.next&&{text:g.next.text,fresh:g.next.fresh,conds:g.next.conds?.map(c=>({name:c.name,items:c.items}))}}}) as Draft);return d}
const told=new Map<string,string[]>()
/** Who takes each step of a work, and so whose document Claude works by. `on` says what the work is about. */
export const takersOf=(steps:string[],on:'wish'|'goal'|'plan'|'build'):string[]=>{const k=JSON.stringify([on,steps]);let l=told.get(k);if(!l)told.set(k,l=ask({takes:{steps,on}}) as string[]);return l}
/** How a work is at `now`, and since when: `until` is the time its next word is announced for, and a silent one is `asked` where the person wants it to go on. `asked` in the question is when they last let it go on. */
export type Stands={state:'you'|'hold'|'play'|'stop';since:number;until?:number;asked?:boolean}
const stood=new Map<string,Stands>()
export const standsOf=({at,beat,until,wait}:Pick<Doing,'at'|'beat'|'until'|'wait'>,now:number,asked=0):Stands=>{const q={at,beat,until,wait,now,asked},k=JSON.stringify(q);let x=stood.get(k);if(stood.size>500)stood.clear();if(!x)stood.set(k,x=ask({stands:q}) as Stands);return x}
/** Whether what came out of a check is what was expected. */
export const matches=({want,got}:{want:string;got:string}):boolean=>ask({run:{want,got}})
