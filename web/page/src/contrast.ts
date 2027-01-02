// Which parts of a structure a change leaves as they are: a part is the same where the other side has one of the same name and explanation.
import type {Block} from './format-change'
export const plainBlock=(b:Block,other:Block[][])=>other.some(row=>row.some(o=>o.name===b.name&&o.sub===b.sub))
