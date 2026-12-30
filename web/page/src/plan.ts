// How a plan and the earlier decisions of an item are read. Nothing here decides or changes anything.
import type {Words,Answer} from './words'
import type {Status,Past} from './send'
/** The plan of an item by its present or its former name. */
export const planOf=(w:Words|undefined,name?:string):Answer|undefined=>w?.answers.find(a=>a.name===name)
/** Every decision about an item so far. One stored before there was a log stands for itself. */
export const pastOf=(w:Words|undefined,s?:Status):Past[]=>{const a=s?.answer?planOf(w,s.answer):undefined;return s?.log??(s&&a?[{at:s.at,said:a.said,reason:s.reason??''}]:[])}
/** Whether an entry of the log is an adoption. Every other entry is one of these fixed sentences, written by the business rules. */
export const adoptedIn=(said:string)=>said!=='受け入れ'&&!/^(差し戻し|採用待ちに戻す|新しい案の|新しい案を|採用理由を更新|実装を依頼|採用を有効)|により無効$/.test(said)
