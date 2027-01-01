// Makes the tables of a product's data structure (`product/structure` → made.data.tables) from a JSON Schema whose fields say their name in `x-name`.
//   node web/page/tables.mjs schema.json '{"item":"#/properties/items/additionalProperties"}' '{"#/$defs/ref":"アイテム","^(W-":"要望"}'
// The second argument says which kind is where in the schema. The third says which kind an id points to, by the definition it refers to or by how its pattern starts.
import {readFileSync} from 'node:fs'
import {pathToFileURL} from 'node:url'
const BASIC={string:'文字列',integer:'整数',number:'数値',boolean:'真偽値'}
export function tables(S,kinds,points={}){
 const at=path=>path.slice(2).split('/').reduce((n,k)=>n[k],S),made={}
 const real=n=>{let o={...n};while(o.$ref){const ref=o.$ref;delete o.$ref;o={...at(ref),...o,ref}}if(o.anyOf&&!o.properties){const a=real(o.anyOf.find(x=>x.type!=='null'));delete o.anyOf;o={...a,...o}}return o}
 const type=(n,path)=>{n=real(n);const t=[n.type].flat().find(t=>t!=='null')
  if(n.minimum>=1e12)return{type:'日時（ミリ秒の整数）'}
  const to=points[n.ref]??points[Object.keys(points).find(p=>p[0]==='^'&&n.pattern?.startsWith(p))]
  if(to)return{type:`${to}のID`,to}
  if(n.enum)return{type:n.enum.filter(v=>v!==null).join(' / ')}
  if(t==='array'){const i=type(n.prefixItems?.[0]??n.items??{},path);return{...i,type:i.of?'オブジェクトの配列':`${i.type}の配列`}}
  if(t==='object'){if(!n.properties)return{type:'オブジェクト'};const id=n.ref?'_'+n.ref.split('/').pop():path.join('/');table(id,n,path);return{type:'オブジェクト',of:id}}
  return{type:(BASIC[t]??'文字列')+(n.maxLength<1000?`（${n.maxLength}文字以内）`:'')}}
 const table=(id,n,path)=>{if(made[id])return;made[id]=[];made[id]=Object.entries(n.properties).map(([key,v])=>({name:v['x-name']??real(v)['x-name']??key,key,...type(v,[...path,key]),...(n.required?.includes(key)&&{must:true})})).sort((a,b)=>!!b.must-!!a.must)}
 for(const[id,path]of Object.entries(kinds)){const n=real(at(path));if(n.properties)table(id,n,[id]);else made[id]=[{name:'（名前）',key:'（名前）',type:type(n,[id]).type,must:true}]}
 return made}
if(import.meta.url===pathToFileURL(process.argv[1]??'').href){const[,,file,kinds,points='{}']=process.argv;console.log(JSON.stringify(tables(JSON.parse(readFileSync(file,'utf8')),JSON.parse(kinds),JSON.parse(points)),null,1))}
