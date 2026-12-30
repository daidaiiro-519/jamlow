<script lang="ts">
 import {untrack} from 'svelte'
 import {shape} from '../shape'
 import {stateOf} from '../query'
 import {added} from '../goal'
 import Top from '../Top.svelte'
 import Art from '../Art.svelte'
 import {yoursToMove} from '../statuses'
 import {saw} from '../send'
 import {clockOf,app} from '../state.svelte'
 import {openChanges,go,quiet,talkTo} from '../go.svelte'
 // A wish that became no item has no screen of its own: what was said unfolds under the notice, which counts as read once the notices are closed.
 let read=$state<string[]>([])
 $effect(()=>()=>untrack(()=>read.forEach(id=>saw(id,'wishes'))))
</script>
{#snippet oneBody(art:number,what:string,title:string,at:number|undefined,act:()=>void,you=false)}<button onclick={act}><Art kind={art}/><span><small><em class:you>{what}</em>{clockOf(at)}</small><b>{title}</b></span></button>{/snippet}
{#snippet one(art:number,what:string,title:string,at:number|undefined,act:()=>void,you=false)}<div class="one fresh">{@render oneBody(art,what,title,at,act,you)}</div>{/snippet}
{#snippet past2(i:any,isNew:boolean)}{@const told=i.reason}{@const s=i.stage==='done'?'完了':stateOf(i)}<div class="one" class:fresh={isNew}>{@render oneBody(i.art,s,i.title,i.at,()=>go(i.id),yoursToMove(s))}
   {#if told}<div class="because"><small>採用理由</small><p>{told}</p></div>{/if}</div>{/snippet}
 <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
 <div class="veil" onclick={quiet}></div>
 <div class="news" role="dialog" aria-label="通知"><div class="head"><h2>通知</h2><button bind:this={app.shut} onclick={quiet}>閉じる</button></div>
  <Top sub={app.v.count?`新着 ${app.v.count}件`:'新着はありません'} long/>
  {#if app.v.count||app.fresh.length||app.newer}<h3>新着</h3>{/if}
  {#if app.newer}{@render one(9,'更新',`Jamlow ${app.newer.version}の変更を確認`,app.newer.at,openChanges,true)}{/if}
  {#if app.v.own.set.length}{@render one(1,'原則の追加案',`${app.v.own.set.length}件の原則の案`,app.v.own.set[0].at,()=>{app.news=false;app.reading=true},true)}{/if}
  {#if app.v.own.proposed}{@render one(1,app.v.change?'原則の変更案':'原則の追加案',app.v.own.proposed.name,app.v.own.proposed.at,()=>{app.news=false;app.reading=true},true)}{/if}
  {#if app.v.answered.length}{@render one(7,'返信',app.v.answered.at(-1)!.reply!.split('\n')[0],app.v.answered.at(-1)!.replyAt,()=>{app.news=false;talkTo(app.v.targetOf(app.v.answered.at(-1)!))})}{/if}
  {#each app.v.drafted as d (d.kind)}{@render one(4,d.news,d.ripe?'ゴールを達成できましたか？':d.sort==='add'?added(d.goal!).map(c=>c.name).join('、'):d.goal!.next!.text,d.goal!.next?.at,()=>{app.kind=d.kind;go('goal')},true)}{/each}
  {#each app.v.offered as m (m.id)}{@render one(m.items[0].art,'提案',`「${m.name}」の${m.items.length}件をまとめて検討`,m.at,()=>go(m.id),true)}{/each}
  {#each app.v.arrived as e (e.id)}{@render one(app.words[e.id].art??e.art??1,yoursToMove(stateOf(app.v.list.find(i=>i.id===e.id)!))?stateOf(app.v.list.find(i=>i.id===e.id)!):'案の作成完了',app.words[e.id].ask,e.madeAt,()=>go(e.id),yoursToMove(stateOf(app.v.list.find(i=>i.id===e.id)!)))}{/each}
  {#each app.v.met1 as m (m.id)}{@const to=app.v.itemOf(m)}<div class="one fresh">{@render oneBody(4,shape(m,[],{}).state,m.note??m.said,m.doneAt,()=>{if(to)go(to);else if(!read.includes(m.id))read=[...read,m.id]},!m.done)}{#if read.includes(m.id)}<div class="because"><small>要望</small><p>{m.said}</p></div>{/if}</div>{/each}
  {#each app.v.sorted as i (i.id)}{@render one(i.art,'整理済み',i.title,i.e?.at,()=>go(i.id))}{/each}
  {#each app.v.back.filter(i=>app.fresh.includes(i.id)) as i (i.id)}{@render past2(i,true)}{/each}
  {#if !app.v.back.length&&!app.v.sorted.length&&!app.v.answered.length&&!app.v.arrived.length&&!app.v.drafted.length&&!app.v.met1.length&&!app.v.offered.length&&!app.newer&&!app.v.own.proposed&&!app.v.own.set.length}<p>まだありません。</p>{/if}
  {#if app.old.length}<h3>過去の通知</h3>{#each app.allNews?app.old:app.old.slice(0,5) as i (i.id)}{@render past2(i,false)}{/each}
   {#if app.old.length>5}<button class="quiet all" onclick={()=>app.allNews=!app.allNews}>{app.allNews?'折りたたむ':`すべて表示（${app.old.length}件）`}</button>{/if}{/if}</div>

<style common>
 :global(.walking) .news{max-height:calc(100dvh - 300px)}
 .news{position:fixed;z-index:20;top:8px;right:8px;left:8px;max-width:460px;margin-left:auto;max-height:calc(100dvh - 24px);overflow:auto;background:var(--white);border-radius:20px;padding:8px 14px 16px;box-shadow:0 10px 34px var(--shade);animation:show .2s}
 .head{display:flex;justify-content:space-between;align-items:center}.head h2{margin:8px 0}.head button{min-height:44px;border:0!important;background:none}
 .news h3{font-size:var(--size-text);margin:12px 0 4px;color:var(--main)}.one{border-top:1px solid var(--line);padding:7px 0}.news h3+.one{border-top:0}
 .one>button{display:flex;align-items:center;gap:11px;border:0!important;background:none!important;width:100%;text-align:left;padding:4px 0!important;min-height:52px;color:inherit}
 .one>button :global(>svg){width:40px;height:40px;flex:none}.one>button span{flex:1;min-width:0}.one>button small{display:flex;align-items:center;gap:8px;color:var(--sub);font-size:var(--size-small);font-weight:400}
 .because small{display:block;color:var(--main);font-size:var(--size-small);font-weight:700}.one>button b{display:block;font-size:var(--size-body);line-height:1.5;margin-top:2px}
 .one>button em{font:700 var(--size-note)/1.6 sans-serif;border-radius:9px;padding:1px 8px;background:var(--canvas);color:var(--ink)}.one>button em.you{background:var(--notice);color:var(--white)}.one:not(.fresh)>button b{font-weight:400}
 .because{background:var(--active);border-radius:12px;padding:8px 14px;margin-top:4px;overflow:hidden}.because p{margin:0;white-space:pre-line;overflow-wrap:anywhere}
 @media(prefers-reduced-motion:reduce){.news{animation:none}}
</style>
