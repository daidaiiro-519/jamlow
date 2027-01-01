// A link that opens one screen of the page: #P-12 for an item, #goal-product and #goal-harness for a goal, #session for the session. The iPhone's widget uses them.
// claude.ai passes only a plain name on to the page, when it opens and when it changes while the page is open.
import {go} from './go.svelte'
import {app} from './state.svelte'
const NAMED=/^([A-Z]{1,4}-\d+|goal-(product|harness)|session)$/
function open(name:string){
 // A press that is still being stored ends first: its item must not change under it.
 if(app.sending){setTimeout(open,300,name);return}
 const goal=name.match(/^goal-(product|harness)$/)?.[1] as 'product'|'harness'|undefined
 if(goal)app.kind=goal
 // What no longer exists leads home, where the rest stands.
 app.reading=false
 const to=goal?'goal':name==='session'||app.v.item(name)?name:''
 if(to===app.open&&!goal)return
 app.walk=null;app.sides=[];go(to)
}
/** Opens what the address names, and tells whether it named something. The name is taken away, so that the same link works again. */
export function linked(){
 const name=location.hash.slice(1)
 if(!NAMED.test(name))return false
 try{history.replaceState(null,'',location.pathname+location.search)}catch{}
 open(name);return true
}
