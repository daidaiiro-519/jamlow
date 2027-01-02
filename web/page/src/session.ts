// The session: who of the six takes a work, and the words for it. Which works there are and where each stands comes from the rules (rules.ts, Facts.works).
import six from '../../../internal/format/members.json' with {type:'json'}
import {reasonOf} from './doing'
import type {Act} from './statuses'
import type {Situation,Work} from './rules'
export type {Work}
export type Member='dig'|'jam'|'mix'|'flow'|'live'|'tune'
/** `watch` stands without the instrument and looks at the one who speaks. */
export type Look='play'|'hold'|'watch'|'rest'|'sad'
/** Who each of the six is: the one definition, from which the documents of the skill are made too. */
export type Person=Omit<(typeof six)[number],'id'>
export const members=Object.fromEntries(six.map(m=>[m.id,m])) as unknown as Record<Member,Person>
export const ids=Object.keys(members) as Member[]
/** What the button of each turn says. */
export const does:Record<NonNullable<Situation['turn']>,string>={採用:'案を確認',受け入れ:'結果を確認',操作:'操作を確認',達成の判断:'ゴールを確認'}
export const count=(l:Work[],act:Act)=>l.filter(w=>w.act===act).length
/** One line of a work among those of the others: who has it, how far it is, and why it is like that. What waits for the person says only what they have to do. */
export const lineOf=(w:Work,now:number,mark='')=>w.act==='you'?w.for!:[members[w.who].name,mark,w.status,reasonOf(w.task===w.status?{...w,task:''}:w,now)].filter(Boolean).join('・')
/** The page's title is the name of the product, or 「Jamlow」 until somebody gives it another one. */
export const sessionName=()=>document.title.replace(/の?\s*[（(]?検証環境[）)]?/,'').replace(/(.)の?\s*Jamlow\s*$/,'$1').trim()||'Jamlow'
