<script module lang="ts">
 import type {Security} from './format'
 /** What the daily check found, and what the person can press. */
 export type Guard=Partial<Security>&{ready:boolean;busy:boolean;problem:string;start:(e:Event)=>void;mend:(name:string,e:Event)=>void}
</script>
<script lang="ts">
 // What the product is built with, drawn in the same world as the map of its parts (Map.svelte): the hills, a dark frame for each group, var(--white) cards.
 // A card says everything it has to; only one that holds more (rows, a link) can be pressed, and opens right below itself.
 import Art from './Art.svelte'
 import Dino from './Dino.svelte'
 import {clockOf} from './state.svelte'
 import type {Made} from './structure'
 let {groups:all,label,guard}:{groups:{name?:string;list:Made[]}[];label:string;guard?:Guard}=$props()
 let W=$state(330), H=$state(600), open=$state('')
 // A technology that only another one brings in stands in a group of its own, so that nothing found is left out.
 let weak=$derived(guard?.list??[]), hits=$derived(weak.filter(v=>v.hit))
 const same=(a:string,b:string)=>a.toLowerCase()===b.toLowerCase(), of=(m:Made)=>weak.find(v=>same(v.name,m.name))
 let groups=$derived.by(():{name?:string;list:Made[]}[]=>{const rest=weak.filter(v=>!all.some(g=>g.list.some(m=>same(m.name,v.name))));return rest.length?[...all,{name:'ほかの技術が使用する技術',list:rest.map(({name,version})=>({name,version}))}]:all})
 let day=$derived(!guard?.asked?{work:0,name:'脆弱性は未検査',note:'使用中の技術を毎日検査'}:!guard.at?{work:1,name:'最初の検査を実行中',note:`開始：${clockOf(guard.asked)}`}:{work:hits.length?hits.every(v=>v.url)?3:1:4,name:hits.length?hits.every(v=>v.url)?`脆弱性${hits.length}件を修正`:`脆弱性${hits.length}件を修正中`:'影響のある脆弱性は0件',note:`検査：${clockOf(guard.at)}`})
 const web=(u?:string)=>u&&/^https:\/\//.test(u)?u:undefined
</script>
{#snippet inside(m:Made)}{#if m.art}<i><Art kind={m.art}/></i>{/if}<span><b>{m.name}</b>{#if m.version}<em>{m.version}</em>{/if}{#if of(m)}<em class:ng={of(m)!.hit}>{of(m)!.hit?'影響あり':'影響なし'}</em>{:else if m.note&&!m.rows?.length}<small>{m.note}</small>{/if}</span>{/snippet}
<div class="world" bind:clientWidth={W} bind:clientHeight={H} role="group" aria-label={label}>
 <svg class="land" viewBox={`0 0 ${W} ${H}`} aria-hidden="true"><circle cx={W*.88} cy="24" r="11" fill="var(--sun)"/><path d={`M0 52Q${W*.3} 22 ${W*.6} 40T${W} 36V${H}H0Z`} fill="var(--sand)"/><path d={`M0 ${H-34}Q${W*.28} ${H-52} ${W*.6} ${H-34}T${W} ${H-42}V${H}H0Z`} fill="var(--hill)"/></svg>
 {#if guard}<div class="day" class:bad={hits.length}><Dino s={day.work}/><div><b>{day.name}</b><small>{day.note}</small></div>{#if !guard.asked}{#if guard.ready}<button class="go" data-hold={guard.busy||undefined} onclick={guard.start}>毎日の検査を開始</button>{:else}<p>Claudeとの会話で「脆弱性の毎日の検査を開始して」と送信してください。</p>{/if}{/if}{#if guard.problem}<p role="alert">{guard.problem}</p>{/if}</div>{/if}
 {#each groups as g (g.name)}<section class={{frame:g.name}}>{#if g.name}<h4>{g.name}</h4>{/if}<div class="cards">{#each g.list as m (m.name)}{@const v=of(m)}{#if v||m.rows?.length||web(m.url)}<button class={{card:true,up:m.art,bad:v?.hit}} aria-expanded={open===m.name} onclick={()=>open=open===m.name?'':m.name}>{@render inside(m)}</button>
  {#if open===m.name}<div class="more" class:bad={v?.hit}>{#if v}<dl class="weak">{#if m.note}<div class="use"><dt>用途</dt><dd>{m.note}</dd></div>{/if}<div class="why"><dt>影響</dt><dd>{v.why}</dd></div><div><dt>修正</dt><dd>{v.fixed?`${v.version} → ${v.fixed}`:'修正済みのバージョンなし'}</dd></div>{#if v.check}<div><dt>自動検査</dt><dd>{v.check}</dd></div>{/if}</dl>{/if}{#if m.note&&!v}<p>{m.note}</p>{/if}{#if m.rows?.length}<dl>{#each m.rows as r}<div><dt>{r.name}</dt>{#if r.note}<dd>{r.note}</dd>{/if}</div>{/each}</dl>{/if}{#if web(v?.hit?v.url:undefined)}<a href={v!.url} target="_blank" rel="noopener">修正の内容をGitHubで開く</a>{/if}{#if v}{#if v.hit&&guard}{#if v.merge}<p class="now">マージ中<small>Claudeに依頼：{clockOf(v.merge)}</small></p>{:else if v.url}{#if guard.ready}<button class="go" data-hold={guard.busy||undefined} onclick={e=>guard.mend(v.name,e)}>マージ</button>{:else}<p class="now">Claudeとの会話で「{v.name}の修正をマージして」と送信してください。</p>{/if}{/if}{/if}{/if}{#if web(m.url)}<a href={m.url} target="_blank" rel="noopener">GitHubで開く</a>{/if}</div>{/if}
  {:else}<div class="card">{@render inside(m)}</div>{/if}{/each}</div></section>{/each}
</div>
<style>
 .world{position:relative;overflow:hidden;display:grid;gap:14px;margin:0 -9px;padding:44px 10px 30px;border-radius:16px;background:var(--cream)}.land{position:absolute;inset:0;width:100%;height:100%}
 section{position:relative;min-width:0}.frame{padding:3px 8px 10px;border:4px solid var(--area);border-radius:20px;background:var(--mint)}h4{margin:2px 0 6px;font-size:var(--size-text);text-align:center;color:var(--ink)}
 .cards{display:grid;grid-template-columns:1fr 1fr;grid-auto-flow:dense;gap:8px}
 .card{display:flex;align-items:center;justify-content:center;gap:7px;min-width:0;min-height:60px;box-sizing:border-box;padding:6px 7px!important;border:3px solid var(--mascot)!important;border-radius:15px!important;background:var(--white);color:var(--ink)!important;text-align:center;line-height:1.35}
 .up{flex-direction:column;gap:5px;padding:9px 6px!important}i{width:44px}span{min-width:0}b{display:block;font-size:var(--size-text);color:inherit!important;overflow-wrap:anywhere}small{display:block;margin-top:2px;font-size:var(--size-note);font-weight:400;word-break:auto-phrase}
 em{display:inline-block;margin-inline:2px;margin-top:2px;padding:1px 9px;border-radius:12px;background:var(--mint-deep);color:var(--main);font:700 var(--size-note)/1.5 sans-serif}
 .card[aria-expanded=true]{border:4px solid var(--main)!important;background:var(--mint-deep);box-shadow:none!important}button:focus-visible,a:focus-visible{outline:2px solid var(--focus);outline-offset:2px}
 .more{grid-column:1/-1;padding:10px 13px;border:3px solid var(--main);border-radius:15px;background:var(--white)}p{margin:0;font-size:var(--size-text);font-weight:700;line-height:1.5;color:var(--ink)}dl{margin:4px 0 0}dl div{display:grid;grid-template-columns:minmax(0,9.5em) 1fr;gap:10px;padding:4px 0;font-size:var(--size-text);line-height:1.5}dt{font-weight:700;overflow-wrap:anywhere}dd{margin:0;color:var(--sub)}
 a{display:flex;align-items:center;justify-content:center;min-height:44px;margin-top:9px;border:1px solid var(--outline);border-radius:14px;background:var(--white);color:var(--main);font-size:var(--size-text);font-weight:700;text-decoration:none}
 .day{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:4px 8px;padding:8px 12px 10px 6px;border:3px solid var(--mascot);border-radius:18px;background:var(--white);--dino:62px}.day.bad{border-color:var(--notice)}.day>div{flex:1;min-width:0}.day b{font-size:var(--size-title);line-height:1.4}.day small{font-size:var(--size-small);color:var(--ink)}.day.bad b{color:var(--notice-ink)}.day .go{width:100%;margin:4px 0 0 6px}.day p{flex:1 0 100%;padding-left:6px}
 .bad>.ng,.ng{background:var(--notice);color:var(--white)}.card.bad{border-color:var(--notice)!important;background:var(--rose)}.more.bad{border-color:var(--notice)}.weak dd{color:var(--ink);font-weight:700}.weak dt{font-weight:400;color:var(--sub)}.weak div{grid-template-columns:5em 1fr}.bad .why dd{color:var(--notice-ink)}.go{min-height:46px;background:var(--main)!important;color:var(--white)!important;font-weight:700;font-size:var(--size-text);border-radius:26px!important;border:0!important}.more .go{width:100%;margin-top:10px}.now{margin-top:8px}
</style>
