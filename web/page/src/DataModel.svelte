<script lang="ts">
 // How the data is kept: the kinds and how they belong together as a picture, and below it the schema of the pressed one, or what is really stored in one document of it.
 import Map from './Map.svelte'
 import Seg from './Seg.svelte'
 import {kept,follow} from './kept.svelte'
 import {told} from './value'
 import type {Model,Field} from './structure'
 let {m}:{m:Model}=$props()
 $effect(()=>{if(m.live)m.kinds.forEach(k=>follow(k.path))})
 let id=$state(''), real=$state(0), all=$state(false), into=$state<Field[]>([])
 const k=$derived(m.kinds.find(k=>k.id===id)??m.kinds.reduce((a,b)=>ties(b.id)>ties(a.id)?b:a)), docs=$derived(m.live?kept.all[k.path]:undefined)
 // The kind that a value leads to by its id, itself or one step inside it. Such a value is never folded away: it is how the kinds belong together.
 function leads(f:Field){return f.to??m.tables[f.of??'']?.find(i=>i.to)?.to}
 // The one that most others belong to is open at first.
 function ties(id:string){return m.links.filter(l=>l.ends.includes(id)).length}
 const count=(path:string)=>!m.live?undefined:kept.all[path]?`${Object.keys(kept.all[path]).length}件`:'読み込み中'
 const map=$derived({areas:m.areas,links:m.links,parts:m.kinds.map(k=>({id:k.id,name:k.name,box:k.box,sub:count(k.path)}))})
 const one=$derived(docs&&(k.example&&docs[k.example]?k.example:Object.keys(docs).at(-1)))
 const at=$derived(into.at(-1)), list=$derived(m.tables[at?.of??k.id]??[]), must=$derived(list.filter(f=>f.must||leads(f))), more=$derived(must.length?list.length-must.length:0), rows=$derived(all||!must.length?list:must)
 // The value the open table stands for: a list shows its first.
 const steps=$derived(into.reduce<{v:any;n:number}>(({v},f)=>{const next=v?.[f.key];return Array.isArray(next)?{v:next[0],n:next.length}:{v:next,n:0}},{v:one&&docs?.[one],n:0}))
 // Where every document has names of its own, the names themselves are told.
 const value=(f:Field)=>f.key.startsWith('（')?told(Object.keys(steps.v??{})):told(steps.v?.[f.key],f.type)
 const opens=(f:Field)=>!!f.of&&!!m.tables[f.of]&&(!real||value(f)!=='値なし')
 function show(next:string){id=next;into=[];all=false;real=0}
</script>
<div class="model"><Map s={map} now={k.id} press={show} label="データの関係図"/>
{#if at}<button class="back" onclick={()=>{into=into.slice(0,-1);all=false}}>‹ {into.length>1?into.at(-2)!.name:k.name}</button><h5>{at.name}{#if real&&steps.n>1}<small>{steps.n}件中の1件目</small>{/if}</h5>
{:else}<h5>{k.name}<code>{k.path}</code></h5>{#if k.key||k.rel||k.join}<dl class="key">{#if k.key}<div><dt>ID</dt><dd>{k.key}</dd></div>{/if}{#if k.rel}<div><dt>関係</dt><dd>{k.rel}</dd></div>{/if}{#if k.join}<div><dt>つなぎ方</dt><dd>{k.join}</dd></div>{/if}</dl>{/if}{/if}
{#if m.live}<Seg label="スキーマと実際の値の切り替え" name="both" items={['スキーマ','実際の値']} at={real} turn={i=>real=i}/>{/if}
{#if real&&!docs}<p>読み込み中</p>{:else if real&&!one}<p>保存されているデータはありません</p>{:else}
<div class="rows">{#if real&&!at}<div class="row"><span><b>ID</b></span><small>{one}</small></div>{/if}{#each rows as f (f.key)}{#snippet cell()}<span><b>{f.name}</b> <code>{f.key}</code></span><i>{#if !real&&f.must}必須{/if}{#if opens(f)}<em aria-hidden="true">›</em>{/if}</i><small>{#if real}{value(f)}{:else}{f.type}{#if leads(f)}<strong>→ {leads(f)}</strong>{/if}{/if}</small>{/snippet}
 {#if opens(f)}<button class="row" onclick={()=>{into=[...into,f];all=false}}>{@render cell()}</button>{:else}<div class="row">{@render cell()}</div>{/if}{/each}</div>
{#if more}<button class="more" aria-expanded={all} onclick={()=>all=!all}>{all?'任意の値を隠す':`任意の値 ${more}種類を表示`}</button>{/if}{/if}</div>
<style>
 .model{margin-top:10px}h5{margin:14px 0 0;font-size:var(--size-title);color:var(--ink)}h5 small{margin-left:8px;font-size:var(--size-small);font-weight:400;color:var(--sub)}code{font:600 var(--size-small) ui-monospace,Menlo,monospace;color:var(--main)}h5 code{margin-left:8px}
 .key{margin:8px 0;padding:9px 13px;border-radius:14px;background:var(--cream);font-size:var(--size-text);line-height:1.55}.key div{display:grid;grid-template-columns:4.6em 1fr;gap:8px}dt{font-weight:700;color:var(--ink)}dd{margin:0;color:var(--sub)}.model :global(.both){margin:10px 0 8px}
 .row{display:grid;grid-template-columns:1fr auto;gap:0 8px;width:100%;box-sizing:border-box;padding:9px 2px!important;border:0!important;border-top:1px solid var(--outline)!important;border-radius:0!important;background:none;text-align:left;font-size:var(--size-text);font-weight:400;line-height:1.45;color:var(--ink)!important}.row:first-child{border-top:0!important}button.row{min-height:52px}.row b{color:var(--ink)!important}
 .row>small{grid-column:1/3;font-size:var(--size-small);color:var(--sub);overflow-wrap:anywhere}i{align-self:center;font-style:normal;font-size:var(--size-note);font-weight:700;color:var(--main)}em{margin-left:6px;font-style:normal;font-size:var(--size-head)}strong{margin-left:6px;color:var(--main)}
 .more{width:100%;min-height:44px;margin-top:6px;border:1px solid var(--outline)!important;border-radius:14px!important;background:var(--white);color:var(--main)!important;font-size:var(--size-text)}.back{min-height:44px;margin-top:8px;padding:0!important;border:0!important;background:none!important;color:var(--main)!important;font-size:var(--size-text);font-weight:700}.back+h5{margin:0 0 8px}p{margin:8px 0;font-size:var(--size-text);color:var(--sub)}
 button:focus-visible{outline:2px solid var(--focus);outline-offset:1px}
</style>
