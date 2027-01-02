<script lang="ts">
 // 振り返り of the harness: the points of this week on one screen, and behind each of them the table it was taken from.
 import Card from '../Card.svelte'
 import MeasureView from '../Measure.svelte'
 import Spent from '../Spent.svelte'
 import Cause from '../Cause.svelte'
 import Art from '../Art.svelte'
 import Dino from '../Dino.svelte'
 import Bar from '../Bar.svelte'
 import Playback from '../Playback.svelte'
 import {fig} from '../band'
 import {ids} from '../session'
 import Top from '../Top.svelte'
 import {weeks,type Same} from '../measure'
 import {amount,part as share} from '../usage'
 import {openFrom,openSide,closeReview} from '../go.svelte'
 import {app,backSide,REVIEW} from '../state.svelte'
 let m=$derived(app.v.counted), s=$derived(app.v.spent), part=$derived(REVIEW[app.open])
 let last=$derived((n:number)=>m.had?`${n}`:'−')
 let came=$derived(m.same.filter(r=>r.late.length)), calm=$derived(m.same.filter(r=>r.after===0)), open=$derived(m.same.filter(r=>r.after===undefined))
 let heavy=$derived(s.heavy.find(w=>w.id===app.cause)??s.heavy[0])
 let week=$derived(`${new Date(app.week).toLocaleDateString('ja-JP',{month:'long',day:'numeric'})}からの1週間`)
 // What stands under the title of a table, and what the character does there.
 let head=$derived<[string,number]>(app.open==='review-week'?[week,3]:app.open==='review-same'?[`${m.same.length}種類のうち${calm.length}種類が再発なし`,2]:app.open==='review-usage'?['アイテムごとの実績',1]:app.open==='review-cause'?[heavy?.title??'いつもより多い作業はありません',1]:[`採用の判断 ${app.improving.length}件`,0])
 const when=(r:Same)=>{const w=weeks(r.late,app.week);return[w.week&&`今週${w.week}件`,w.last&&`先週${w.last}件`].filter(Boolean).join('、')||`合計${r.late.length}件`}
</script>
{#if part}
 <Bar to={app.open==='review-cause'?'使用量':'振り返り'} back={closeReview}/>{#if app.open!=='review-playback'}<Top title={part} sub={head[0]} s={head[1]} long wrap={app.open==='review-cause'}/>{/if}<div class="behind">
 {#if app.open==='review-playback'}{#if app.playback}{#key app.playback.at}<Playback p={app.playback}/>{/key}{:else}<div class="work none"><Dino s={0}/><p>振り返りは、まだありません</p></div>{/if}
 {:else if app.open==='review-week'}<MeasureView {m} part="week" go={openFrom}/>
 {:else if app.open==='review-same'}<MeasureView {m} part="same" go={openFrom}/>
 {:else if app.open==='review-usage'}<Spent {s} open={id=>{app.cause=id;openSide('review-cause')}}/>
 {:else if app.open==='review-cause'}{#if heavy}<Cause w={heavy} usual={s.usual} open={openFrom}/>{/if}
 {:else if app.improving.length}<div class="list">{#each app.improving as i (i.id)}<button class="made" data-id={i.id} onclick={()=>openFrom(i.id)}><Art kind={i.art}/><span><b>{i.title}</b></span></button>{/each}</div>
 {:else}<div class="work none"><Dino s={0}/><p>採用を判断する改善案はありません</p></div>{/if}</div>
{:else}
 <Bar to={backSide()} back={closeReview}/>
 <Top title="振り返り" sub={week}/>
 <div class="points">
  <div class="wide1"><Card name="プレイバック" look="playback" onclick={app.playback?()=>openSide('review-playback'):undefined}>
   {#if app.playback}{@const p=app.playback}<span class="f6" aria-hidden="true">{#each ids as m (m)}<i>{@html fig(m)}</i>{/each}</span><b class="big">{p.day}の{p.items.length}件</b>{#if p.next}<span class="row">{p.next.off?'取り消した内容':'次に変えること'}：{p.next.say}</span>{/if}
   {:else}振り返りは、まだありません{/if}
  </Card></div>
  <Card name="今週の進み" look="progress" onclick={()=>openSide('review-week')}>
   <span class="road"><svg viewBox="0 0 360 74" preserveAspectRatio="none" aria-hidden="true"><path d="M0 26Q80 4 180 20T360 10V74H0Z" fill="var(--sand)"/><path d="M0 50Q90 30 190 46T360 36V74H0Z" fill="var(--hill)"/></svg><Dino s={3}/>{#each m.rows as r (r.name)}<span><i>{r.week}</i><b>{r.name}</b><small>先週 {last(r.last)}</small></span>{/each}</span>
   <span class="redo">{m.again.name}<b>{m.again.week}件</b><small>先週 {last(m.again.last)}{m.had?'件':''}</small></span>
  </Card>
  <Card name="同じ指摘" look="same" onclick={m.same.length?()=>openSide('review-same'):undefined}>
   {#if m.same.length}<span class="dots" aria-hidden="true">{#each [...calm,...open,...came] as r (r.id)}<i class:ng={r.late.length} class:open={r.after===undefined}></i>{/each}</span><b class="big">{m.same.length}種類のうち{calm.length}種類が再発なし</b>
    {#each came.slice(0,3) as r (r.id)}<span class="row">再発：{r.name} {when(r)}</span>{/each}{#if came.length>3}<span class="row">ほか{came.length-3}種類が再発</span>{/if}{#if open.length}<span class="row">対策前：{open.length}種類</span>{/if}
   {:else}同じ指摘は、まだありません{/if}
  </Card>
  <Card name="使用量" look="usage" onclick={s.works.length?()=>openSide('review-usage'):undefined}>
   {#if s.heavy.length}<b class="big">いつもより多い作業 {s.heavy.length}件</b>{#each s.heavy.slice(0,3) as w (w.id)}<span class="row">{w.title}：{w.load!.times!.toFixed(1)}倍</span>{/each}{#if s.heavy.length>3}<span class="row">ほか{s.heavy.length-3}件</span>{/if}{#if s.waste}<small>無駄は{share(s.waste.n,s.waste.used)}</small>{/if}{:else if s.waste}<b class="big">無駄は{share(s.waste.n,s.waste.used)}</b>{#if s.waste.n}<small>{s.waste.kinds[0].name}が最も多い</small>{/if}{:else if s.mean}<b class="big">{amount(s.mean)}</b><small>1件あたりの平均（{s.count}件の実績）</small>{:else}計測したアイテムは、まだありません{/if}
  </Card>
  <Card name="次の改善" look="next" onclick={app.improving.length?()=>openSide('review-next'):undefined}>
   {#if app.improving.length}<b class="big">採用の判断 {app.improving.length}件</b>{#each app.improving.slice(0,3) as i (i.id)}<span class="row">{i.title}</span>{/each}{#if app.improving.length>3}<span class="row">ほか{app.improving.length-3}件</span>{/if}
   {:else}採用を判断する改善案はありません{/if}
  </Card>
 </div>
{/if}

<style common>
 .wide1{grid-column:1/-1}.f6{display:grid;grid-template-columns:repeat(6,minmax(0,1fr));gap:4px;max-width:520px;margin-bottom:6px}.f6 i{display:block}
 .behind{margin-top:14px}.points{display:grid;gap:12px;margin-top:14px}.list .made+.made{border-top:1px solid var(--line)!important}.made :global(>svg){width:40px!important;height:40px!important;flex:none}
 .big{display:block;font-size:var(--size-title);line-height:1.5;color:var(--ink)!important}.row{display:block}small{font-size:var(--size-small);color:var(--sub)}
 .road{--dino:46px;position:relative;display:grid;grid-template-columns:repeat(3,1fr);margin:0 -14px;padding:46px 8px 12px;background:var(--cream);text-align:center;line-height:1.5}
 .road>svg{position:absolute;left:0;bottom:0;width:100%;height:78px}.road:after{content:'';position:absolute;left:16.6%;right:16.6%;top:65px;height:6px;background:var(--main)}.road :global(.dino){position:absolute;left:83.4%;top:1px;transform:translateX(-50%)}
 .road span{position:relative;z-index:1}.road i{display:grid;place-items:center;width:max-content;min-width:44px;height:44px;box-sizing:border-box;margin:0 auto 4px;padding:0 8px;border-radius:22px;background:var(--main);color:var(--white);font:700 var(--size-title)/1 sans-serif}.road b,.road small{display:block;font-size:var(--size-small);color:var(--ink)}
 .redo{display:flex;align-items:baseline;gap:8px;margin-top:10px}.redo b{margin-left:auto;color:var(--ink)}
 .dots{display:flex;gap:6px;margin:2px 0 8px}.dots i{flex:1;height:12px;border-radius:6px;background:var(--main)}.dots .open{background:var(--gray)}.dots .ng{background:var(--notice)}
</style>
