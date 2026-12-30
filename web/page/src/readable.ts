// One document with a wrong value must not keep the whole page from being shown. What can't be read as what it should be is left out, and what must be there is empty instead.
// Nothing about it is told on the page: Claude is told each time it reads the data (internal/page), and corrects it.
import {forms,named} from './format-forms'
export type Form=string|{of:{[key:string]:Form};must:string[]}|{each:Form}|{list:Form}|{or:Form}
const object=(v:unknown):v is {[key:string]:unknown}=>!!v&&typeof v==='object'&&!Array.isArray(v)
const real=(f:Form):Form=>typeof f==='string'&&f[0]==='#'?named[f]:f
/** What stands where a value that must be there is missing. */
function none(f:Form):unknown{f=real(f);return typeof f==='string'?{string:'',number:0,boolean:false}[f]:'of' in f?fit(f,{}):'each' in f?{}:'list' in f?[]:null}
/** The value as its form says, undefined where it is something else. The very same object where nothing is wrong. */
function fit(form:Form,v:unknown):unknown{
 const f=real(form)
 if(typeof f==='string')return f==='any'||typeof v===f?v:undefined
 if('or' in f)return v===null?v:fit(f.or,v)
 if('list' in f){if(!Array.isArray(v))return undefined;const l=v.map(x=>fit(f.list,x)??none(f.list));return l.some((x,i)=>x!==v[i])?l:v}
 if(!object(v))return undefined
 const next={...v};let same=true
 const put=(k:string,x:unknown)=>{if(x===v[k])return;same=false;if(x===undefined)delete next[k];else next[k]=x}
 if('each' in f)for(const k in v)put(k,fit(f.each,v[k]))
 else{for(const k in f.of)if(k in v)put(k,fit(f.of[k],v[k])??(f.must.includes(k)?none(f.of[k]):undefined));for(const k of f.must)if(!(k in v))put(k,none(f.of[k]))}
 return same?v:next
}
/** A document as the page can show it. An item without a title is told by its id, and one of an unknown backlog belongs to the product. */
export function readable(collection:string,id:string,doc:unknown):any{
 const c=forms[collection],f=c&&typeof c==='object'&&'by' in c?c.by[id]:c as Form
 if(!f)return doc
 const d=(fit(f,doc)??none(f)) as {[key:string]:unknown}
 return collection!=='items'||d.title&&(d.kind==='harness'||d.kind==='product')?d:{...d,title:d.title||id,kind:d.kind==='harness'?d.kind:'product'}
}
