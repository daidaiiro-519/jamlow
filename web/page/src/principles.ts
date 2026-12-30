// The principles, in one file for each group. They hold the text of the repository's Principles.md.
import type {Principle} from './format-run'
import index from './principles/index.json'
import purpose from './principles/purpose.json'
import together from './principles/together.json'
import improve from './principles/improve.json'
import focus from './principles/focus.json'
/** The principles as the page shows them. */
export const all={...index,groups:[purpose,together,improve,focus]}
const names=Object.fromEntries(all.words.map(w=>[w.id,w.name]))
/** The words a principle belongs to, as shown. */
export const tagsOf=(words:string[])=>words.map(w=>names[w]??'すべてに関係')
/** Whether a principle belongs to this word. One that belongs to all of them always does. */
export const about=(words:string[],word:string)=>!word||words.includes(word)||words.includes('all')

/** What a principle of the product says: what it is for, what comes first, what must not happen. */
export type Says={aim:string;first:string;never?:string}
/** Older principles say it in one text. */
export const saysOf=(p:Principle):{text:string[];points?:Says}=>p.aim?{text:[],points:{aim:p.aim,first:p.first??'',never:p.never}}:{text:p.text?[p.text]:[]}
/** The same for Claude, under the names on the screen. */
export const toldOf=(p:Principle)=>p.aim?{実現したいこと:p.aim,大事にすること:p.first,してはいけないこと:p.never}:{説明:p.text}
