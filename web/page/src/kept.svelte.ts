// What the database of this page holds, a collection at a time, for the picture of its structure. A collection that no other screen needs is read only when it is asked for.
import {begin,watch} from './send'
type Docs={[id:string]:{[key:string]:unknown}}
class Kept{all=$state.raw<{[name:string]:Docs}>({})}
export const kept=new Kept()
const asked=new Set<string>()
export function follow(name:string){
 if(asked.has(name))return
 asked.add(name)
 // A part of a collection must not be told as its number of documents, so it waits for the whole.
 begin(name).first.then(whole=>{if(whole)watch<Docs[string]>(name,all=>kept.all={...kept.all,[name]:all})})
}
