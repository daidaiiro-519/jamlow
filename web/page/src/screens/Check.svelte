<script lang="ts">
 import Why from '../Why.svelte'
 import Finish from '../Finish.svelte'
 import Ask from '../Ask.svelte'
 import {mark,step1,stopWalk,verdict} from '../check.svelte'
 import {app} from '../state.svelte'
</script>
{#snippet again()}<button class="sub again" onclick={()=>step1(app.walk!.id,0)}>最初から確認</button>{/snippet}
{#if app.walk&&app.stop&&!app.talking&&!app.asking}
 {#if app.frame}{@const f=app.frame}{@const cut=f.y<Math.max(18,f.top)}{@const over=app.stop.on?.startsWith('.walk')}<div class="room" class:over style={`top:${f.top}px;height:${Math.max(0,f.end-f.top)}px`}><div class="frame" style={`left:${f.x}px;top:${f.y-f.top}px;width:${f.w}px;height:${f.h}px`}></div></div>
  {#if !over&&f.y<f.end-10&&f.y+f.h>f.top+20}<u class="no" style={`left:${Math.min(f.x+f.w-16,innerWidth-28)}px;top:${cut?Math.min(f.y+f.h-10,f.end-30):f.y-16}px`}>{app.stop.i+1}</u>{/if}{/if}
 <div class="band walk" role="group" aria-label="受け入れ条件の確認"><div class="top"><p><small>受け入れ条件 {app.walk.n+1} / {app.v.stops(app.walk.id).length}</small></p><button class="quiet end" onclick={()=>app.telling?(app.telling=false):stopWalk()}>{app.telling?'戻る':'終了'}</button></div>
  <div class="mid2" aria-live="polite"><p class="cond"><u>{app.stop.i+1}</u>{app.stop.name}</p>{#if app.telling}<div class="tell"><Why bind:text={()=>app.notes[app.stop!.i]??'',v=>app.notes={...app.notes,[app.stop!.i]:v}} label="要望" hint="任意" place="どう変えたいかを入力"/></div>{#if app.problem}<p class="problem" role="alert">{app.problem}</p>{/if}{:else}<dl><dt>操作</dt><dd>{app.stop.do}</dd><dt>期待する結果</dt><dd>{app.stop.see}</dd></dl>{/if}</div>
  <div class="acts">{#if app.telling}<button class="sub" data-hold={!!app.sending||undefined} disabled={!app.ready} onclick={e=>verdict(false,e)}>差し戻す</button><button class="main" data-hold={!!app.sending||undefined} onclick={()=>mark(false)}>{app.walk.n<app.v.stops(app.walk.id).length-1?'次の条件へ':'結果へ'}</button>{:else}<Ask/>{#if app.judge}<button class="sub" onclick={()=>mark(false)}>満たしていない</button><button class="main" onclick={()=>mark(true)}>満たしている</button>
   {:else if app.walk.n}<button class="sub" onclick={()=>step1(app.walk!.id,app.walk!.n-1)}>前へ</button>{/if}{#if !app.judge}{#if app.walk.n<app.v.stops(app.walk.id).length-1}<button class="main" onclick={()=>step1(app.walk!.id,app.walk!.n+1)}>次の条件へ</button>{:else}<button class="main" onclick={stopWalk}>確認を終了</button>{/if}{/if}{/if}</div></div>{/if}
{#if app.walk&&app.over&&!app.asking&&!app.talking}<div class="band walk" role="group" aria-label="確認の結果"><div class="top"><p><small>確認の結果</small></p><button class="quiet end" onclick={stopWalk}>終了</button></div>
  <div class="mid2" aria-live="polite"><Finish stops={app.v.stops(app.walk.id).map(c=>c.i)} missed={app.missed.map(c=>c.i)}/>{#each app.missed as c}<p class="cond miss"><u>{c.i+1}</u><span>{c.name}{#if app.notes[c.i]?.trim()}<small>{app.notes[c.i]}</small>{/if}</span></p>{/each}{#if app.problem}<p class="problem" role="alert">{app.problem}</p>{/if}</div>
  <div class="acts">{#if app.missed.length}{@render again()}<button class="main" data-hold={!!app.sending||undefined} disabled={!app.ready} onclick={e=>verdict(false,e)}>差し戻す</button>{:else}<Ask/>{@render again()}<button class="main" data-hold={!!app.sending||undefined} disabled={!app.ready} onclick={e=>verdict(true,e)}>受け入れる</button>{/if}</div></div>{/if}

<style common>
 .acts :global(button){min-height:48px;margin:0}.room{position:fixed;left:0;right:0;z-index:29;overflow:hidden;pointer-events:none}.room.over{z-index:31}.frame{position:absolute;border:3px solid var(--notice);border-radius:14px;box-sizing:border-box}
 .no{position:fixed;z-index:29;width:26px;height:26px;margin:0;background:var(--notice);pointer-events:none}
 .walk .mid2{max-width:596px;margin:auto}.walk .top small{font-size:var(--size-small);font-weight:400;color:var(--sub)}.walk .cond{display:flex;gap:9px;align-items:flex-start;font-size:var(--size-head);line-height:1.5}
 .walk .miss{font-size:var(--size-text);margin-top:6px}.walk .miss small{display:block;font-weight:400;color:var(--sub)}.walk .end{flex:none}.tell{margin-top:10px}
 .tell :global(small){display:inline!important;margin-left:8px}.walk .cond u{background:var(--notice);box-shadow:none;margin:0}
 .walk dl{margin:8px 0 0;display:grid;grid-template-columns:auto 1fr;gap:4px 12px;font-size:var(--size-text);line-height:1.5}.walk dt{color:var(--sub)}.walk dd{margin:0}
 .walk .acts{max-width:596px;margin:12px auto 0;display:flex;gap:9px}.walk .acts :global(button){min-height:50px;border-radius:26px}
 .walk .main{flex:2 0 auto;white-space:nowrap;padding:0 10px;background:var(--main)!important;color:var(--white)!important;font-size:var(--size-head)}
 .walk .sub{flex:1 0 auto;white-space:nowrap;padding:0 10px;box-shadow:inset 0 0 0 1px var(--outline)}@media(max-width:350px){.walk .acts{gap:6px}.walk .acts :global(button.sub),.walk .acts :global(button.main){padding:0 6px;font-size:var(--size-text)}}.walk .acts button:disabled{opacity:.5}
 .band :global(button){font:inherit;font-weight:700;font-size:var(--size-body);min-height:44px;border:0;border-radius:11px;background:none;color:var(--main)}
</style>
