// What became of each wish. The home screen and the list of wishes both read it from here.
import type {Wish,Entry} from './send'
import {placeName} from './scenes'
import {named} from './doing'
import {actName} from './statuses'
import type {Situation} from './rules'
/** What the lists show of an item: `stage` names how far it is, `state` also what goes on. */
export type Look={title:string;art:number;stage:string;state:string;yours:boolean;done:boolean}
export type Shaped=Wish&{target:string;title:string;items:(Look&{id:string})[];state:string;yours:boolean;became:string}
/** The words of a wish to read: in Japanese, where somebody wrote in another language. */
export const saidOf=(w:Wish)=>w.issue?.ja??w.said
/** The conversations and wishes that belong to no item, one for each backlog. */
export const wholes=[{id:'product',title:'プロダクト全体',art:8},{id:'harness',title:'作り方全体',art:6}]
export const wholeName=(id?:string)=>wholes.find(w=>w.id===id)?.title??''
/** A wish that was met without an item, and waits for the person to look at it. */
export const SHOWN=`受け入れ・${actName('you')}`
const over=['取り込み済み','取り下げ','無効']
export function shape(w:Wish,entries:Entry[],looks:{[id:string]:Look},own?:Situation):Shaped{
 // An item that was taken into another one says nothing more about the wish, unless it is all there is.
 const every=entries.filter(e=>e.from?.some(f=>f.wish===w.id)&&looks[e.id]).map(e=>({id:e.id,...looks[e.id]})), live=every.filter(i=>!over.includes(i.state)), items=live.length?live:every
 const left=items.filter(i=>!i.done), turn=left.find(i=>i.yours)??left[0], main=turn??items[0]
 // What somebody sent on GitHub waits for the person's decision first.
 // A wish met without an item of its own has a note; `done:false` beside it means it waits to be accepted.
 const state=w.off?'取り下げ':w.done||(items.length&&!left.length)?'完了':turn?turn.state:w.issue&&w.issue.what!=='add'?(w.issue.what?'対応なし':'判断待ち'):w.note?(w.done===false?SHOWN:'対応なし'):own?named(own):'整理中'
 return{...w,yours:!!turn?.yours||own?.act==='you'||state==='判断待ち'||state===SHOWN,target:(w.place&&placeName(w.place,looks[w.place.item]?.title??w.place.item))||wholeName(w.of)||(w.of&&looks[w.of]?.title)||'',items,state,title:w.name??(main?main.title:w.note)??'アイテムに整理しています',became:w.off?'要望を取り消しました':w.done||!main?w.note??'アイテムに整理しています':main.title+(items.length>1?` ほか${items.length-1}件`:'')}
}
