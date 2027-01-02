// How the plans of an item are read. Nothing here decides or changes anything.
import type {Words,Answer} from './words'
/** The plan of an item by its present or its former name. */
export const planOf=(w:Words|undefined,name?:string):Answer|undefined=>w?.answers.find(a=>a.name===name)
