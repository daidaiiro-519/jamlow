// The names of a wish for the lists, beside what became of it. That is decided by the rules (rules.ts, Outcome), never here.
import type {Wish} from './send'
import {placeName} from './scenes'
import type {Outcome} from './rules'
/** What the lists show of an item: `stage` names how far it is, `state` also what goes on. */
export type Look={title:string;art:number;stage:string;state:string;yours:boolean;done:boolean}
export type Shaped=Wish&{target:string;title:string;items:(Look&{id:string})[];is:Outcome;became:string}
/** The words of a wish to read: in Japanese, where somebody wrote in another language. */
export const saidOf=(w:Wish)=>w.issue?.ja??w.said
/** The conversations and wishes that belong to no item, one for each backlog. */
export const wholes=[{id:'product',title:'プロダクト全体',art:8},{id:'harness',title:'作り方全体',art:6}]
export const wholeName=(id?:string)=>wholes.find(w=>w.id===id)?.title??''
export function shape(w:Wish,is:Outcome,looks:{[id:string]:Look}):Shaped{
 const items=(is.items??[]).map(id=>({id,...looks[id]})),main=items.find(i=>i.id===is.turn)
 return{...w,is,target:(w.place&&placeName(w.place,looks[w.place.item]?.title??w.place.item))||wholeName(w.of)||(w.of&&looks[w.of]?.title)||'',items,title:w.name??(main?main.title:w.note)??'アイテムに整理しています',became:is.kind==='withdrawn'?'要望を取り消しました':is.kind==='met'&&w.note||!main?w.note??'アイテムに整理しています':main.title+(items.length>1?` ほか${items.length-1}件`:'')}
}
