<script lang="ts">
 import {stateOf} from '../query'
 import {takeBack} from '../rules'
 import DoingView from '../Doing.svelte'
 import Scope from '../Scope.svelte'
 import Waiting from '../Waiting.svelte'
 import {stopOf,itemWork,unbegun} from '../doing'
 import InsideView from '../Inside.svelte'
 import Changed from '../Changed.svelte'
 import More from '../More.svelte'
 import Why from '../Why.svelte'
 import Dino from '../Dino.svelte'
 import StatusIcon from '../StatusIcon.svelte'
 import {yoursToMove} from '../statuses'
 import Result from '../Result.svelte'
 import Picture from '../Picture.svelte'
 import Accept from '../Accept.svelte'
 import Ask from '../Ask.svelte'
 import Undo from '../Undo.svelte'
 import ItemStory from '../ItemStory.svelte'
 import Bar from '../Bar.svelte'
 import {doingOf,workOf,backTo,app} from '../state.svelte'
 import {goBack,go,seeing,ask} from '../go.svelte'
 import {base,perform,change,undone,keep,copy} from '../act.svelte'
 import {step1} from '../check.svelte'
 import Art from '../Art.svelte'
 import Steps from '../Steps.svelte'
 let {it,w}:{it:NonNullable<typeof app.it>;w:NonNullable<typeof app.w>}=$props()
 let waits=$derived(app.v.waits(it)), late=$derived(stopOf(it,app.doing,app.clock)), stops=$derived(!app.wished&&late), idle=$derived(late&&!late.asked?unbegun(late.at,app.clock):'')
 // What is asked of the person, and why the work stands still, comes first; the button for it stands at the bottom.
 let early=$derived(!!waits||!!stops||!!itemWork(it,app.doing)?.wait)
 let own=$derived(app.fixed&&!app.single)
 // Before the adoption the person looks at the finished picture first, and at the conditions after it.
 let first=$derived(it.stage==='choose'&&!app.ended)
 // What is going on stays above the picture too.
 let above=$derived(early||first&&(!!doingOf(it)||!!app.wished))
</script>
 {#snippet working()}{#if doingOf(it)&&!waits}<div class="now2"><DoingView title={app.wished?'要望に対応中':it.stage==='wait'?'案を作成中':stateOf(it)} d={doingOf(it)!} now={app.clock} wish={app.wished&&{said:app.wished.said,more:app.holding.length-1}}/></div>{/if}
  {#if !doingOf(it)&&!waits&&(app.fixed||app.wished)&&!['check','done','void'].includes(it.stage)}<div class="stage" aria-live="polite">
  {#if app.wished}<Dino s={workOf(it)<0?0:workOf(it)}/><p><b>要望に対応中</b>完了後に通知します<small class="wish">要望：{app.wished.said}</small>{#if app.holding.length>1}<small>ほか{app.holding.length-1}件</small>{/if}</p>
  {:else if it.stage==='wait'}<Dino s={0}/><p><b>案の作成待ち</b>Claudeが新しい案を作成しています。完了後に通知します<small>フィードバック：{app.st?.miss}</small></p>
  {:else if app.v.testing.includes(it.id)}<Dino s={2}/><p><b>実装中</b>{it.a!.works}返信が届くと「受け入れ待ち」になります。</p>
  {:else if it.stage==='making'}<Dino s={workOf(it)}/><p><b>実装中</b>{app.st?.note||(app.v.leftOf(app.open).length&&`残りの検証：${app.v.leftOf(app.open).join('、')}`)||(stops?'10分以上、更新がありません':app.st?.step?'Claudeが実装しています':'Claudeに依頼しました')}{#if app.st?.miss}<small>フィードバック：{app.st.miss}</small>{/if}</p>
  {:else}<p><b>実装待ち</b>{#if idle}{idle}{:else}{it.start?.line||it.a!.later?(it.start?.line||it.a!.later)+'。':''}実装後に検証します{/if}</p>{/if}</div>{/if}
  {#if early}<Waiting {it}/>{/if}{/snippet}
 <Bar to={app.fromMix?'まとめた案':backTo(app.fromList)} back={goBack}/>
 <div>
 {#if app.fixed&&!app.ended}<ol class="steps">{#each app.steps as t,i}<li class:past={i<app.step} class:cur={i===app.step} class:idle={i===app.step&&!app.busy} class:beat={i===app.step&&app.busy}><span>{i<app.step?'✓':i+1}</span>{t}</li>{/each}</ol>{/if}
 {#if it.stage==='check'||it.stage==='done'}<div class="named"><h1>{w.ask}</h1><Dino s={workOf(it)}/></div>{:else}<h1>{w.ask}</h1>{/if}<p class="trouble">{w.trouble}</p>
 {#if app.replied&&!app.wished&&!app.ended&&['choose','check'].includes(it.stage)}<p class="reason"><small>要望への対応</small>{app.replied.note}</p>{/if}
 {#if app.ended}<div class="list end"><div class="ended"><p><StatusIcon name={stateOf(it)}/>{app.v.endOf(it).note}</p><Undo id={app.open}/></div></div>{/if}
 {#if above}<div class="early">{@render working()}</div>{/if}
 {#if it.e?.scope&&w.change&&!app.ended&&['wait','choose','decided','making'].includes(it.stage)}{#key it.id+w.change.now}<Scope s={it.e.scope} c={w.change}/>{/key}{/if}
 {#if app.inside}{#key app.open}<Changed shots={app.shots[app.open]} s={app.structure} inside={app.inside}/>{/key}{/if}
 {#snippet plans()}
 {#if w.aim?.say&&!app.inside}<p class="aim"><b>目的{w.aim.from?.length?'':'（推測）'}</b>{w.aim.say}</p>{/if}
 {#if !app.single}
 {#key app.open}{#if app.inside}<details class="flow"><summary><Art kind={10}/><span>採用時の完成イメージ<small>{it.a?.name??''}</small></span></summary><Picture w={w} {seeing} start={app.fixed?it.a?.name:w.pick?.name} current={app.fixed&&!app.ended?it.a?.name:''} pick={app.fixed||app.ended?'':w.pick?.name}/></details>{:else}<Picture w={w} {seeing} start={app.fixed?it.a?.name:w.pick?.name} current={app.fixed&&!app.ended?it.a?.name:''} pick={app.fixed||app.ended?'':w.pick?.name}/>{/if}{/key}
 {/if}
 {/snippet}
 {#snippet choice()}
 {#if !app.single}
  {@const a=app.v.answerOf(app.open,app.seen)??w.answers[0]}
  {#if !app.ended&&!app.fixed&&it.stage==='wait'}{#if !app.wished}<div class="work"><Dino s={0}/><p>重複の照合中<small>ほかのアイテムとの照合後に、採用できます</small></p></div>{/if}{:else if !app.ended&&(!app.fixed||it.a?.name!==a.name&&it.stage!=='wait')}<div class="deck choice"><p>{a.out}</p>{#if app.ready}<div class="acts duo"><Ask/><button class="go" onclick={()=>ask(a.name)}><span>「{a.name}」</span><span>{app.fixed?'に変更する':'を採用する'}</span></button></div>
   {:else}<button class="go" onclick={()=>copy(a.say)}>{app.copied===a.say?'コピー済み':`「${a.say}」をコピー`}</button>{/if}</div>{/if}
 {/if}
 {#if app.copied}<p class="problem">コピーした文を、プロジェクトのチャットに送信してください。</p>{/if}
 {/snippet}
 {#if first}{@render plans()}{/if}
 <section class="fixed" id="conds" class:wait={!app.fixed||app.ended}><h2><svg class="land" viewBox="0 0 360 96" preserveAspectRatio="none" aria-hidden="true"><path d="M0 62Q80 40 180 54T360 44V96H0Z" fill="var(--sand)"/><path d="M0 80Q90 66 190 76T360 70V96H0Z" fill="var(--hill)"/></svg><b>受け入れ条件<small>{w.accept.length}件</small></b><i class={it.stage==='done'?'ok':yoursToMove(stateOf(it))?'you':''}><StatusIcon name={stateOf(it)}/> {stateOf(it)}</i>{#if !app.ended&&!app.wished&&!app.fixed}<Dino s={0}/>{/if}</h2>
  {#if app.stop?.own&&app.walk!.id===app.open}{#key app.stop.i}<Result shots={app.shots[app.open]} run={app.v.runOf(app.open,app.stop.i)} how={app.stop.how} see={app.stop.see} framed/>{/key}{:else}{#key app.open}<Accept accept={w.accept}/>{/key}{/if}
  {#if !above}{@render working()}{/if}
  {#if app.wished&&['wait','making'].includes(it.stage)}<button class="wide" data-hold={!!app.sending||undefined} disabled={!app.ready} onclick={e=>perform('takeBack',takeBack(base(),app.open,Date.now()),e.currentTarget as Element)}>要望を取り消す</button>
  {:else if it.stage==='check'}
  {:else if it.stage==='wait'}<button class="wide" data-hold={!!app.sending||undefined} disabled={!app.ready} onclick={undone}>新しい案の依頼を取り消す</button>
  {:else if app.proven&&app.v.stops(app.open).length}<button class="wide" onclick={()=>step1(app.open,0)}>実際の画面で確認</button>{/if}</section>
 {#if app.inside}<More inside={app.inside} principles={app.principles?.list} keep={it.stage==='check'?it.e?.scope?.keep:[]}><InsideView shots={app.shots[app.open]} s={app.structure} inside={app.inside} principles={app.principles?.list}/></More>{/if}
 {#if !own}{#if !first}{@render plans()}{/if}{@render choice()}{/if}
 <!-- What follows the change: the adopted plan, where the road goes next, and how it came here. -->
 {#if own||app.fixed&&app.v.next&&it.stage!=='check'||it.e?.from?.length||app.fixed&&app.v.logOf(app.open).length}
 <section class="after" class:only={!own}><svg class="hills" viewBox="0 0 360 60" preserveAspectRatio="none" aria-hidden="true"><path d="M0 24Q80 0 180 18T360 8V60H0Z" fill="var(--sand)"/><path d="M0 42Q90 24 190 36T360 28V60H0Z" fill="var(--hill)"/></svg>
 {#if own}<div class="plans adopted"><h2><small>採用した案</small>{it.a!.name}</h2>{#if app.ready&&app.st&&!['wait','making','void'].includes(it.stage)&&!app.writing}<button class="re" aria-haspopup="dialog" onclick={()=>app.altering=true}>変更</button>{/if}</div>
  {#if app.writing}<Why bind:text={app.why} label="採用理由" hint=""/>
   <div class="two"><button class="re" onclick={()=>{app.writing=false;app.why=''}}>キャンセル</button><button class="go" data-hold={!!app.sending||undefined} disabled={!app.why.trim()||app.why.trim()===it.reason} onclick={keep}>採用理由を保存</button></div><br/>
  {:else if it.reason}<p class="reason"><small>採用理由</small>{it.reason}</p>{/if}
 {@render plans()}{@render choice()}{/if}
 {#if app.fixed&&app.v.next&&it.stage!=='check'}<button class="wide nextq" onclick={()=>go(app.v.next!.id)}><small>次に対応するアイテム</small><b>{app.words[app.v.next.id].ask}</b></button>{/if}
 <!-- Nothing here asks for an operation: one row that only shows. What can be changed stands beside the adopted plan. -->
 {#if it.e?.from?.length||app.fixed&&app.v.logOf(app.open).length}{@const n=app.fixed?app.v.logOf(app.open).map(p=>p.said):[]}<details class="flow"><summary><Steps/><span>これまでの流れ<small>{[it.e?.from?.length&&'要望',n.some(x=>x!=='受け入れ')&&'採用',it.stage==='done'&&n.includes('受け入れ')&&'受け入れ'].filter(Boolean).join('、')}</small></span></summary><ItemStory/></details>{/if}</section>{/if}
 {#if app.problem&&!app.walk&&!app.asking}<p class="problem" role="alert">{app.problem}</p>{/if}
 </div>

<style common>
 .aim{margin:12px 0 10px;padding:9px 13px;border-radius:14px;background:var(--cream);font-size:var(--size-text);line-height:1.5}.aim b{display:block;font-size:var(--size-small);color:var(--main)}
 .list.end{margin:12px 0}.ended :global(.undo){flex:none}.ended p{flex:1;display:flex;align-items:center;margin:0;padding:12px 0 12px 14px;font-size:var(--size-text);line-height:1.55;color:var(--ink)}
 .ended p :global(svg){width:22px;height:22px;margin-right:9px;color:var(--main)}.flow{margin-top:18px;border:1px solid var(--line);border-radius:18px;background:var(--white);padding:0 14px}.flow[open]{padding-bottom:14px}
 .flow summary{display:flex;align-items:center;gap:11px;min-height:60px}.flow summary :global(svg){width:24px;height:24px}.flow summary span{flex:1;font-size:var(--size-body);font-weight:700;line-height:1.45}
 .flow summary small{display:block;font-size:var(--size-small);font-weight:400;color:var(--sub)}.past{min-height:52px}.steps{list-style:none;display:flex;margin:14px 0 14px;padding:0;gap:0}
 .steps li{flex:1;display:flex;flex-direction:column;align-items:center;gap:3px;font-size:var(--size-small);color:var(--sub);position:relative}
 .steps li+li:before{content:'';position:absolute;top:13px;right:calc(50% + 17px);left:calc(-50% + 17px);height:3px;background:var(--line)}.steps li.past+li:before{background:var(--main)}
 .steps span{width:28px;height:28px;box-sizing:border-box;border-radius:50%;border:2px solid var(--outline);display:grid;place-items:center;font-weight:700}.steps .cur{color:var(--ink);font-weight:700}
 .steps .cur span{background:var(--notice);border-color:var(--notice);color:var(--white)}.steps .past span{background:var(--main);border-color:var(--main);color:var(--white)}
 .deck p{margin:0 0 7px;font-size:var(--size-text);text-align:center}.duo{display:grid;grid-template-columns:auto 1fr;gap:9px}.acts :global(button){min-height:48px;margin:0}.acts .go{width:100%;line-height:1.4}
 .acts .go span{display:inline-block}.fixed{border:2px solid var(--main);border-radius:20px;padding:12px 14px 14px;background:var(--white)}
 .stage{display:flex;align-items:center;gap:10px;background:var(--cream);border-radius:14px;padding:9px 13px;margin-top:12px}.stage p{margin:0;font-size:var(--size-text);line-height:1.55}
 .stage b{display:block;font-size:var(--size-body);color:var(--ink)}.stage small{display:block;color:var(--sub);font-size:var(--size-small)}.fixed.wait{border:1px solid var(--line)}
 .fixed>h2{position:relative;isolation:isolate;display:flex;align-items:flex-start;justify-content:space-between;gap:8px;min-height:104px;box-sizing:border-box;margin:-12px -14px 6px;padding:13px 14px;font-size:var(--size-title);background:var(--cream);border-radius:18px 18px 0 0;overflow:hidden}
 .land{position:absolute;z-index:-1;left:0;bottom:0;width:100%;height:78px}.fixed>h2 b{white-space:nowrap}.fixed>h2 b small{margin-left:8px;font-size:var(--size-small);font-weight:400}
 .fixed>h2 :global(.dino){position:absolute;left:50%;bottom:6px;margin-left:-32px;--dino:64px}.fixed>h2:not(:has(.dino)){min-height:80px}.fixed>h2:not(:has(.dino)) .land{height:56px}
 .fixed h2 i{font:700 var(--size-note)/1.6 sans-serif;border-radius:10px;padding:2px 9px;background:var(--canvas);color:var(--ink)}.fixed h2 i{white-space:nowrap}@media(max-width:374px){.fixed>h2{gap:4px;padding:13px 10px}.fixed>h2 b small{margin-left:4px}.fixed h2 i{padding:2px 7px}}.fixed h2 i.ok{background:var(--main);color:var(--white)}.fixed h2 i.you{background:var(--notice);color:var(--white)}
 .mid{display:block;margin:4px auto 0}
 .reason{background:var(--active);border-radius:14px;padding:8px 14px;margin:0 0 12px}.reason small{display:block;font-size:var(--size-small);color:var(--sub)}
 .early{margin:0 0 12px}.early>:global(:first-child){margin-top:0}.stage{--dino:76px}.named{display:flex;align-items:flex-end;justify-content:space-between;gap:8px;--dino:78px}.named h1{flex:1;min-width:0}.plans{margin:26px 0 10px}
 .adopted{display:flex;align-items:center;justify-content:space-between;gap:12px}.adopted h2{margin:0}.adopted .re{flex:none;min-height:44px;padding:6px 16px!important;border-radius:22px!important}
 .steps .idle span{background:var(--white);border-color:var(--notice);color:var(--notice)}.out{margin:0;flex:1;font-size:var(--size-text);line-height:1.55}
 .stage .wish{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2;line-clamp:2;overflow:hidden}
 .nextq{margin:20px 0 0!important;text-align:left;border:1px solid var(--line)!important;border-radius:16px!important;padding:11px 15px!important;margin:0}.nextq small{display:block;font-size:var(--size-small)}
 .nextq b{font-size:var(--size-body);line-height:1.5}
 .after{position:relative;margin:14px 0;padding:14px;border-radius:20px;background:linear-gradient(var(--sky) 107px,var(--hill) 107px);overflow:clip}.after.only{margin:4px 0 0;padding:22px 10px 8px;background:linear-gradient(var(--sky) 57px,var(--hill) 57px)}.only .hills{top:0}.hills{position:absolute;z-index:-1;left:0;top:50px;width:100%;height:60px}.after{isolation:isolate}
 .after .adopted{margin:0 0 16px;align-items:flex-start}.after .adopted h2{font-size:var(--size-title);line-height:1.4;color:var(--mascot-ink)}.after .adopted h2 small{display:block;font-size:var(--size-small);font-weight:700;color:var(--sub)}.after .re{background:var(--white)}
 .after .flow{margin:0;border:0;box-shadow:0 2px 8px var(--shade-soft)}.after .flow summary{min-height:68px}.after .flow summary>:global(svg:first-child){width:50px;height:auto;flex:none}
 .after .nextq{position:relative;display:block;width:calc(100% - 22px);margin:14px 0 34px!important;padding:12px 30px 13px 16px!important;border:0!important;border-radius:14px 0 0 14px!important;background:var(--peach)!important;color:var(--ink)!important}.after .nextq::before{content:'';position:absolute;left:calc(100% - 1px);top:0;bottom:0;width:22px;background:var(--peach);clip-path:polygon(0 0,100% 50%,0 100%)}.after .nextq::after{content:'';position:absolute;left:46px;top:100%;width:10px;height:22px;border-radius:0 0 5px 5px;background:var(--wood)}.after .nextq small{font-weight:700;color:var(--sub)}.after .nextq b{color:var(--ink);word-break:auto-phrase}.after .flow summary span{word-break:auto-phrase}
 .after .flow+.flow{margin-top:14px}
 .only .flow summary{min-height:60px}
</style>
