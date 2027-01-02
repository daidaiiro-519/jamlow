<script lang="ts">
 // How an item came to be: what the person said, what Claude made of it, what was adopted and accepted, on one line from top to bottom.
 // Reading only. Putting Claude's sorting right is offered while the item has not been adopted (`ask`).
 import type {Wish,Entry} from './send'
 import type {Moment} from './rules'
 import {saidOf} from './shape'
 import {face} from './Parts.svelte'
 import Art from './Art.svelte'
 import StatusIcon from './StatusIcon.svelte'
 type Beside={id:string;title:string;art:number}
 let {e,id,wishes,sibs,took=[],past=[],built=0,ready,sending,ask,go}:{e?:Entry;id:string;wishes:Wish[];sibs:Beside[];took?:{title:string;what:string}[];past?:Moment[];built?:number;ready:boolean;sending:boolean;ask?:(text:string,ev:Event)=>void;go:(id:string)=>void}=$props()
 let text=$state(''), open=$state(false)
 let from=$derived((e?.from??[]).map(f=>({...f,w:wishes.find(w=>w.id===f.wish)})).filter(f=>f.w).sort((a,b)=>a.w!.at-b.w!.at))
 let ways=$derived(e?[from.length>1&&'要望ごとに分ける',sibs.length>1&&'分割せず、1つのアイテムにする',e.added&&'Claudeの補足を削除',e.kind==='harness'?'プロダクトのバックログに移動':'作り方のバックログに移動','このアイテムを削除'].filter(Boolean) as string[]:[])
 // The words this item was taken from, marked inside the whole statement.
 const cut=(said:string,part?:string)=>{const i=part?said.indexOf(part):-1;return i<0?['','',said]:[said.slice(0,i),part!,said.slice(i+part!.length)]}
 // Everything in the order it happened: a wish that was added later stands after the sorting it was added to.
 type Step={at:number;wish?:(typeof from)[number];made?:boolean;past?:Moment;claude?:Moment[]}
 // What Claude did between two things the person did stands as one. Where the sorting or the finished work has a step of its own, it is not told twice.
 const own=$derived(past.filter(p=>p.by==='claude'&&!(p.kind==='propose'&&from.length)&&!(built&&p.kind==='finish'&&p===past.findLast(x=>x.kind==='finish'))))
 let shown=$state<number[]>([])
 let steps=$derived(([...from.map(f=>({at:f.w!.at,wish:f})),...(e&&from.length?[{at:Math.max(e.at,from[0].w!.at),made:true}]:[]),...past.filter(p=>p.by==='person').map(p=>({at:p.at,past:p})),...own.map(p=>({at:p.at,claude:[p]}))] as Step[]).sort((a,b)=>a.at-b.at).reduce<Step[]>((l,x)=>{const last=l.at(-1);if(x.claude&&last?.claude)l[l.length-1]={at:x.at,claude:[...last.claude,...x.claude]};else l.push(x);return l},[]))
 let before=$derived(steps.slice(0,steps.findIndex(x=>x.made)).filter(x=>x.wish).length)
 let whole=$state<string[]>([])
 const long=(t:string)=>t.length>44||t.split('\n').length>2
 const when=(t:number)=>new Date(t).toLocaleString('ja-JP',{month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit'})
 const hour=(t:number,end:number)=>new Date(t).toLocaleString('ja-JP',{...new Date(t).toDateString()===new Date(end).toDateString()?{}:{month:'numeric',day:'numeric'},hour:'2-digit',minute:'2-digit'})
 const sort=(k:string)=>k==='accept'?'done':k==='adopt'?'adopt':'other'
 const VIA={page:'画面の操作',chat:'会話での依頼'}
</script>
{#snippet node(k:string)}<i class={k}>{#if k==='you'||k==='claude'}<svg viewBox="-13 -13 26 26" aria-hidden="true">{@render face(k==='you'?0:1)}</svg>{:else}<StatusIcon name={k==='done'?'完了':k==='adopt'?'採用待ち':'履歴'}/>{/if}</i>{/snippet}
<ol class="story">
 {#each steps as x}{#if x.wish}{@const f=x.wish}{@const c=cut(saidOf(f.w!),f.part)}{@const short=long(saidOf(f.w!))&&!whole.includes(f.wish)}<li>{@render node('you')}<div><p class="t"><b>要望</b><time>{when(f.w!.at)}</time></p><blockquote><span class:short>{#if short&&c[1]}<mark>{c[1]}</mark>{:else}{c[0]}{#if c[1]}<mark>{c[1]}</mark>{/if}{c[2]}{/if}</span>{#if short}<button class="quiet" onclick={()=>whole=[...whole,f.wish]}>全文を表示</button>{/if}</blockquote></div></li>
 {:else if x.made&&e}<li>{@render node('claude')}<div><p class="t"><b>{sibs.length>1?`${sibs.length}つのアイテムに整理`:before>1?`${before}件の要望を1つに整理`:'アイテムに整理'}</b><time>{when(x.at)}</time></p>
  {#if sibs.length>1}<div class="sibs">{#each sibs.slice(0,6) as s (s.id)}{#if s.id===id}<span class="me" aria-current="true"><Art kind={s.art}/><small>{s.title}</small></span>{:else}<button onclick={()=>go(s.id)}><Art kind={s.art}/><small>{s.title}</small></button>{/if}{/each}</div>{/if}
  {#if e.added}<p class="n"><small>Claudeの補足</small>{e.added}</p>{/if}{#each took as t}<p class="n"><small>取り込み</small>「{t.title}」の{t.what}</p>{/each}
  {#if e.fix}<p class="n"><small>整理を修正中</small>{e.fix}</p>
  {:else if ask&&!open}<button class="re" onclick={()=>open=true}>整理を修正</button>
  {:else if ask}<div class="ways" role="group" aria-label="修正内容">{#each ways as w}<button aria-pressed={text===w} onclick={()=>text=w}>{w}</button>{/each}</div>
   <textarea bind:value={text} rows="2" maxlength="300" placeholder="修正内容を入力" aria-label="修正内容"></textarea>
   <div class="two"><button class="re" onclick={()=>{open=false;text=''}}>キャンセル</button><button class="go" data-hold={sending||undefined} disabled={!text.trim()||!ready} onclick={ev=>ask(text.trim(),ev)}>修正を依頼</button></div>{/if}</div></li>
 {:else if x.claude}{@const l=x.claude}{@const key=l[0].at}{@const on=shown.includes(key)}<li class="c">{@render node('claude')}<div><p class="t"><b>Claudeの操作 {l.length}件</b><time>{when(x.at)}</time></p>
  {#if on}{#each l as p (p.id)}<p class="n"><small>{hour(p.at,x.at)}</small>{p.name}</p>{/each}{/if}<button class="re" aria-expanded={on} onclick={()=>shown=on?shown.filter(n=>n!==key):[...shown,key]}>{on?'閉じる':'内容を表示'}</button></div></li>
 {:else if x.past}{@const p=x.past}{@const k=sort(p.kind)}<li>{@render node(k)}<div><p class="t"><b>{p.name}</b><time>{when(p.at)}</time></p>{#if p.said}<p class="said">{p.said}</p>{/if}{#if p.reason}<p class="n"><small>{k==='adopt'||p.kind==='why'?'採用理由':'フィードバック'}</small>{p.reason}</p>{/if}{#if p.via}<p class="via">{VIA[p.via]}</p>{/if}</div></li>{/if}{/each}
 {#if built}<li>{@render node('claude')}<div><p class="t"><b>実装と検証が完了</b><time>{when(built)}</time></p></div></li>{/if}
</ol>
<style common>
 .story{list-style:none;margin:0;padding:2px 0 0}li{position:relative;display:grid;grid-template-columns:38px minmax(0,1fr);gap:12px;padding-bottom:20px}li:last-child{padding-bottom:4px}
 li:not(:last-child):before{content:"";position:absolute;left:17.500px;top:38px;bottom:0;width:3px;background:var(--line)}
 i{width:38px;height:38px;box-sizing:border-box;border-radius:50%;display:grid;place-items:center;font-size:var(--size-head);color:var(--main)}i svg{width:30px}.you{background:var(--cream)}.claude{background:var(--active)}.adopt{background:var(--white);border:2px solid var(--main)}.done{background:var(--main);color:var(--white);font-size:var(--size-title)}.other{background:var(--white);border:2px solid var(--notice);color:var(--notice)}
 .t{display:flex;align-items:center;justify-content:space-between;gap:10px;min-height:38px;margin:0}.t b{font-size:var(--size-body);line-height:1.45;color:var(--ink)!important}time{flex:none;font-size:var(--size-small);color:var(--sub)}
 blockquote{position:relative;margin:2px 0 0;background:var(--cream);border-radius:4px 16px 16px 16px;padding:10px 14px;font-size:var(--size-body);line-height:1.7;white-space:pre-wrap;overflow-wrap:anywhere}mark{background:var(--sand);color:inherit;border-radius:3px}
 .said{margin:0;font-size:var(--size-body);line-height:1.65}.n{margin:8px 0 0;font-size:var(--size-body);line-height:1.65}.via{margin:6px 0 0;font-size:var(--size-small);color:var(--sub)}.n small{display:block;font-size:var(--size-small);color:var(--sub)}
 .sibs{display:grid;border:1px solid var(--line);border-radius:14px;overflow:hidden}.sibs>*{display:flex;align-items:center;gap:10px;box-sizing:border-box;width:100%;min-height:50px;padding:6px 11px!important;border:0!important;border-radius:0!important;background:var(--white);text-align:left;font-weight:400!important}.sibs>*+*{border-top:1px solid var(--line)!important}.sibs .me{background:var(--active)}.sibs :global(svg){width:34px;flex:none}.sibs small{font-size:var(--size-text);line-height:1.45;color:var(--ink)}.me small{font-weight:700}
 .short{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2;line-clamp:2;overflow:hidden}.quiet{display:block;margin-top:8px}
 .re{font-size:var(--size-text);min-height:44px;margin-top:10px}.ways{display:grid;gap:7px;margin-top:10px}.ways button{text-align:left;font-size:var(--size-text);min-height:44px;border-radius:14px;padding:8px 14px}
 textarea{font:inherit;font-size:var(--size-head);width:100%;box-sizing:border-box;border:1px solid var(--line);border-radius:14px;padding:10px 13px;resize:vertical;margin-top:8px}.two{display:grid;grid-template-columns:auto 1fr;gap:9px;margin-top:8px}.two .re{margin:0}
 .go{min-height:48px;background:var(--main)!important;color:var(--white)!important;font-weight:700!important;font-size:var(--size-body)!important;border-radius:26px!important;border:0!important}.go:disabled{background:var(--gray)!important}
</style>
