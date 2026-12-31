<script lang="ts">
 // Why a work used far more than usual: what there was more of, in which stage, and what came of it.
 import Level from './Level.svelte'
 import Dino from './Dino.svelte'
 import {amount,totalOf,timesOf,CAUSES,type Work} from './usage'
 import type {Amount} from './rules'
 import {app} from './state.svelte'
 let {w,usual,open}:{w:Work;usual:Amount;open:(id:string)=>void}=$props()
 // From half as much again on, a number is one to look at.
 const much=1.5, short=(n:number)=>amount(n).replace('トークン','')
 let l=$derived(w.load!), stages=$derived([{name:'案の作成',n:l.plan??0,usual:usual.plan},{name:'実装と検証',n:l.build??0,usual:usual.build},{name:'受け入れの後',n:l.after??0,usual:usual.after}])
 let most=$derived(Math.max(1,...stages.flatMap(s=>[s.n,s.usual??0]))*1.05)
 let boxes=$derived([{key:'requests' as const,name:CAUSES.requests,n:l.requests&&`${Math.round(l.requests)}回`,was:usual.requests&&`${Math.round(usual.requests)}回`,times:timesOf(l.requests,usual.requests)},{key:'each' as const,name:'1回あたり',n:l.each&&short(l.each),was:usual.each&&short(usual.each),times:timesOf(l.each,usual.each)}])
 let ideas=$derived(app.v.list.filter(i=>i.e?.improve?.of&&l.items.includes(i.e.improve.of)&&i.stage!=='out'))
</script>
{#snippet checks()}<div class="card"><h2>原因：{CAUSES.checks}</h2><ul class="two one"><li class="over"><span><b>{l.runs?`${Math.round(l.runs)}回の合計`:'合計'}</b>{#if usual.checks}<i class="over">{timesOf(l.checks,usual.checks)}</i>{/if}</span><strong>{short(l.checks!)}</strong><small>{usual.checks?`いつも：${short(usual.checks)}`:'トークン数。いつも：0'}</small></li></ul></div>{/snippet}
<div class="card"><div class="mean">{w.more?'1件あたりの':''}{l.by==='used'?'使用量':'応答の回数'}<b>{l.by==='used'?totalOf(l):`${Math.round(l.requests!)}回`}<i class="over">いつもの{l.times!.toFixed(1)}倍</i></b></div>{#if l.by==='used'}<Level n={l.total!} usual={usual.total} most={l.total} over/><Level/>{/if}</div>
{#if l.cause==='checks'}{@render checks()}{/if}
{#if l.requests}<div class="card"><h2>{l.cause==='checks'?'会話での作業':`原因：${CAUSES[l.cause??'requests']}`}</h2>
 <ul class="two">{#each boxes as b (b.key)}<li class:over={b.key===l.cause}><span><b>{b.name}</b>{#if b.times}<i class:over={b.key===l.cause}>{b.times}</i>{/if}</span><strong>{b.n||'未計測'}</strong>{#if b.was}<small>いつも：{b.was}</small>{/if}</li>{/each}</ul>
 <h2>段階ごとの回数</h2><ul class="stages">{#each stages as s (s.name)}<li><span><b>{s.name}</b><em>{Math.round(s.n)}回</em></span><Level n={s.n} usual={s.usual} {most} over={!!s.usual&&s.n>=much*s.usual}/>{#if s.usual}<small>いつも：{Math.round(s.usual)}回</small>{/if}</li>{/each}
 {#if l.checks&&l.cause!=='checks'&&!l.also}<li class="apart"><span><b>GitHubでの検証</b><em>{short(l.checks)}</em></span><small>{l.runs&&l.runs>1?`${Math.round(l.runs)}回の合計。`:''}トークン数で、上の使用量に含む</small></li>{/if}</ul></div>{/if}{#if l.also}{@render checks()}{/if}
<div class="card">{#if ideas.length}<h2>Claudeの改善案</h2>{#each ideas as i (i.id)}<div class="idea"><Dino s={0}/><p><b>{i.title}</b>{app.words[i.id]?.trouble??i.e?.trouble}</p></div><button class="main" data-id={i.id} onclick={()=>open(i.id)}>案を確認</button>{/each}
 {:else if w.needed}<h2>必要と判断した理由</h2><p>{w.needed}</p>{:else}<h2>Claudeの改善案</h2><p>次の作業の後に、原因を調べて追加します</p>{/if}</div>
<style>
 .card{margin-bottom:12px;padding:0 14px 14px;border:1px solid var(--line);border-radius:18px;background:var(--white);overflow:hidden}
 .mean{margin:0 -14px 12px;padding:12px 14px;background:var(--active);font-size:var(--size-small);color:var(--sub)}.mean b{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:8px;font-size:var(--size-title);color:var(--ink)}
 h2{margin:0 0 8px;padding-top:12px;font-size:var(--size-body);line-height:1.45;color:var(--main)}p{margin:0;font-size:var(--size-text);line-height:1.6;word-break:auto-phrase}p b{display:block;font-size:var(--size-body);color:var(--ink)}
 ul{display:grid;gap:12px;margin:0;padding:0;list-style:none}span{display:flex;align-items:center;justify-content:space-between;gap:4px}li b{white-space:nowrap;font-size:var(--size-small);color:var(--ink)}small{display:block;font-size:var(--size-small);line-height:1.5;color:var(--sub);word-break:auto-phrase}
 i{flex:none;padding:1px 9px;border-radius:11px;background:var(--active);color:var(--main);font:700 var(--size-small)/1.6 sans-serif;white-space:nowrap}i.over{background:var(--notice);color:var(--white)}
 .mean:last-child{margin-bottom:-14px}.two span{flex-wrap:wrap}
 .two{grid-template-columns:1fr 1fr;gap:10px}.one{grid-template-columns:1fr}.two li{padding:10px;border:1px solid var(--line);border-radius:14px}.two .over:not(i){border:2px solid var(--notice)}strong{display:block;font-size:var(--size-top);line-height:1.5;color:var(--main)}.over strong{color:var(--notice-ink)}
 em{font:700 var(--size-text)/1.5 sans-serif;color:var(--main)}.apart{padding-top:10px;border-top:1px solid var(--line)}
 .idea{display:flex;align-items:center;gap:10px}.idea :global(.dino){--dino:58px;position:static;flex:none}.main{width:100%;min-height:48px;margin-top:10px;background:var(--main);color:var(--white)}
</style>
