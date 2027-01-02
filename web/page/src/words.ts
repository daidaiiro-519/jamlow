// The words of an item: its plans, its conditions and what is recommended. They are kept in the database (`plans/<id>`).
// `out` is what a plan brings, `said` the sentence it is adopted with. `works` is for a plan built into this page: what to do to see it work. `later` says when it takes effect.
// `picture` is the 完成イメージ of a plan (Picture.svelte); `table` is the comparison of the plans.
export type Answer={name:string;say:string;said:string;out:string;works?:string;later?:string;picture?:string}
// `rank` is why the item sits where it does in the order.
// `pick` is the answer Claude recommends and why; every item with more than one answer needs one (checks/words.py).
// `shows` says where the 完成イメージ is and what it holds, for the Claude inside the page, which cannot see it.
// `accept` says what has to be true for the item to be finished; `how` is what was seen when it was checked, and is left out until then.
// `name` is what happens, as one sentence that is either true or false when checked; it is all a screen shows until it is opened.
// `given` is the situation, `do` the operation, `see` the result that has to come of it. Never 「分かる」 or 「確認できる」: they cannot be judged (checks/words.py).
// `go` and `on` are the screen and the part of it where the check happens, `to` the screen the operation itself leads to;
// a condition without them has nothing to operate, and its record (`how`) is what there is to look at.
import type {Blind} from './format-change'
import type {Accept} from './format'
import type {Change} from './format-change'
import type {Aim} from './format-goal'
export type {Accept}
export type Words={accept:Accept[];pick?:{name:string;why:string};rank?:string;ask:string;shows:string;art:number;trouble:string;answers:Answer[];change?:Change;table?:{head:string[];rows:string[][]};aim?:Aim;checked?:{blind?:Blind[]}}
