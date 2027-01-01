<script lang="ts">
 import Dino from './Dino.svelte'
 // The conversation with Jamlow (Claude writes the replies, and the head says so), opened over the screen it was called from. Closing it returns to that same screen.
 // What was typed is kept word for word; the reply is written to the database by Claude and appears here by itself.
 import {tick} from 'svelte'
 import {app} from './state.svelte'
 import {face} from './Parts.svelte'
 import Who from './Who.svelte'
 import {hold,talk,hear,type Said,type Entry} from './send'
 import {hand} from './operate'
 import {saving} from './saving'
 import type {Talking} from './query'
 import {wholeName} from './shape'
 let {settled,said:every,entries,at=$bindable(),talks,targetOf,about,close,go,live,respond,inPage}:{settled:boolean;live:{[id:string]:string};respond:(s:Said)=>Promise<boolean>;inPage:()=>boolean;said:Said[];entries:Entry[];at:string;talks:Talking[];targetOf:(s:Said)=>string;about?:string;close:()=>void;go:(id:string)=>void}=$props()
 // One conversation for each item, and one for each whole backlog, so that it is always clear what a wish is about.
 let said=$derived(every.filter(s=>targetOf(s)===at)), here=$derived(talks.find(t=>t.id===at)??talks[0]), whole=$derived(!!wholeName(at)), picking=$state(false), elsewhere=$derived(talks.some(t=>t.id!==at&&t.news))
 let text=$state(''), problem=$state(''), going=$state<Said>(), clock=$state(Date.now()), box=$state<HTMLTextAreaElement>(), list=$state<HTMLElement>()
 let all=$derived(going&&going.of===at&&!said.some(s=>s.id===going!.id)?[...said,going]:said)
 $effect(()=>{const t=setInterval(()=>clock=Date.now(),5000);box?.focus({preventScroll:true});return()=>clearInterval(t)})
 // On a wide screen it stands beside what is shown, which stays in use.
 $effect(()=>{if(app.wide)return;document.documentElement.style.overflow='hidden';return()=>{document.documentElement.style.overflow=''}})
 // Follow the newest line, and note that a reply has been read once it is really on the screen.
 $effect(()=>{all.length;Object.values(live).join('');said.filter(s=>s.reply).length;tick().then(()=>{if(list)list.scrollTop=list.scrollHeight});if(document.visibilityState==='visible')said.filter(s=>s.reply&&!s.shown).forEach(s=>hear(s.id))})
 const grow=()=>{if(box){box.style.height='auto';box.style.height=text?box.scrollHeight+'px':''}}
 async function submit(ev:Event){
  ev.preventDefault();const words=text.trim();if(!words||going)return
  const t=Date.now(),s:Said={id:'m'+t,said:words,at:t,of:at,about:about??here.title};problem='';going=s;text='';await tick();grow()
  if(inPage()){const el=ev.currentTarget as Element;respond(s).then(async ok=>{if(!ok){const bad=await talk(s,el);if(bad){problem=bad;text=words}}going=undefined});return}
  const bad=await talk(s,ev.currentTarget as Element);going=undefined
  if(bad){problem=bad;text=words;await tick();grow()}
 }
 // One line goes on to the thread only by the person's own press.
 let handing=$state('')
 async function pass(s:Said,ev:Event){if(handing)return;handing=s.id;const el=ev.currentTarget as Element,shows=saving(el);hold(true);problem=await hand(s,el);if(!problem)await shows.done();hold(false);shows.end();handing=''}
 const broken=(s:Said)=>!s.reply&&!s.handed&&!(s.id in live)&&(!!s.fail||settled&&!!s.page&&clock-s.page>90000)
 const standing=(s:Said)=>s.tries?.some(a=>a.at>=(s.page??0))&&s.id in live?'返信が届かないため、再試行しています。':s.page||s.id in live?'Jamlowが返信を作成中です。':s===going||s.id===going?.id&&!s.sent?'送信中':clock-s.at>60000?'送信済み。返信に時間がかかっています。画面を閉じても、返信が届くと通知します。':s.got?'送信済み。Jamlowが返信を作成中です。':'送信済み。返信を待っています。'
</script>
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
{#if !app.wide}<div class="veil" onclick={close}></div>{/if}
<div class="talk" role="dialog" aria-modal={!app.wide} aria-label="Jamlowとの会話">
 <div class="head"><h2>Jamlowとの会話<small>返信の作成：Claude</small></h2><button onclick={close}>閉じる</button></div>
 <button class="target" aria-expanded={picking} onclick={()=>picking=!picking}><i class="who"><Who id={here.id}/></i><span><small>対象</small><b>{here.title}</b></span>{#if elsewhere&&!picking}<i aria-label="ほかの会話に新しい返信"></i>{/if}<svg viewBox="0 0 12 8" aria-hidden="true"><path d="M1 1l5 5 5-5" fill="none" stroke="currentColor" stroke-width="2"/></svg></button>
 {#if picking}<div class="targets">{#each talks as t (t.id)}<button aria-pressed={t.id===at} onclick={()=>{at=t.id;picking=false;problem=''}}><i class="who"><Who id={t.id}/></i><b>{t.title}</b>{#if t.news}<i>{t.news}</i>{/if}</button>{/each}</div>{/if}
 <div class="list" bind:this={list} aria-live="polite">
  {#if !all.length}<div class="row ai"><Dino s={0}/><div><p>{whole?"新しい要望や質問を送信してください。要望はアイテムに整理し、バックログに追加します。":"このアイテムへの要望や質問を送信してください。"}</p></div></div>{/if}
  {#each all as s (s.id)}
   <!-- `count` marks the summary that stands for the finished item's conversation; its full text is in the backup. -->
   {#if s.count}<div class="row ai"><Dino s={0} still/><div><small>会話の要約（{s.count}件）</small><p>{s.reply}</p></div></div>{:else}
   <div class="row"><svg viewBox="-12 -12 24 24" aria-hidden="true">{@render face(0)}</svg><div>{#if s.about&&s.about!==here.title}<small>{s.about}</small>{/if}<p>{s.said}</p></div></div>
   {#if s.reply}<div class="row ai"><Dino s={0} still/><div><p>{s.reply}</p>
     {#if s.request&&!s.items?.length}{#if s.handed}<small class="sent">要望として送信済み。整理が完了すると通知します。</small>{:else}<button class="pass" disabled={!!handing} onclick={e=>pass(s,e)}><small>要望</small><b>{s.request}</b><strong>要望として送信</strong></button>{/if}{/if}
     {#each entries.filter(e=>s.items?.includes(e.id)) as e (e.id)}<button class="to" onclick={()=>go(e.id)}><i class="who"><Who id={e.id}/></i><span><small>バックログに追加しました</small><b>{e.title}</b></span></button>{/each}</div></div>
   {:else if live[s.id]}<div class="row ai"><Dino s={0}/><div><p>{live[s.id]}</p></div></div>
   {:else if broken(s)}<div class="failed"><p>メッセージは送信済みです。{s.fail??'返信の作成が中断されました。'}</p><button onclick={()=>respond(s)}>再試行</button><button disabled={!!handing} onclick={e=>pass(s,e)}>スレッドに送信</button></div>
   {:else}<div class="row ai"><Dino s={0} still={s!==all.at(-1)}/><div><p class="state">{standing(s)}</p></div></div>{/if}{/if}{/each}
 </div>
 {#if problem}<p class="problem" role="alert">{problem}</p>{/if}
 <form onsubmit={submit}><textarea bind:this={box} bind:value={text} oninput={grow} onkeydown={e=>{if(e.key==='Enter'&&(e.ctrlKey||e.metaKey))(e.currentTarget as any).form.requestSubmit()}} rows="1" maxlength="1500" aria-label="Jamlowに送る内容" placeholder={whole?`${here.title}への要望を入力`:"このアイテムへの要望を入力"}></textarea>
  <button aria-label="送信" disabled={!text.trim()||!!going}><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 19V6M6 11l6-6 6 6" fill="none" stroke="var(--white)" stroke-width="2.600" stroke-linecap="round" stroke-linejoin="round"/></svg></button></form>
</div>
<style>
 .veil{position:fixed;inset:0;z-index:24;background:var(--veil)}
 .talk{position:fixed;z-index:25;left:0;right:0;bottom:0;top:52px;display:flex;flex-direction:column;background:var(--white);border-radius:22px 22px 0 0;box-shadow:0 -10px 34px var(--shade);padding:4px 14px calc(12px + env(safe-area-inset-bottom));box-sizing:border-box;animation:show .2s}
 button{font:inherit;cursor:pointer;color:var(--main)}button:focus-visible{outline:2px solid var(--focus);outline-offset:1px}
 h2{font-size:var(--size-title);margin:8px 0;line-height:1.35}h2 small{font-weight:400}p{margin:0}small{display:block;font-size:var(--size-small);color:var(--sub);line-height:1.5}
 .head{display:flex;justify-content:space-between;align-items:center;flex:none}.head button{border:0;background:none;min-height:44px;padding:0 8px;font-size:var(--size-text);font-weight:600}
 .target,.targets button{display:flex;align-items:center;gap:12px;width:100%;text-align:left;background:var(--white);color:var(--ink);line-height:1.45;min-height:52px}.target{flex:none;border:1px solid var(--main);border-radius:16px;padding:5px 14px 5px 7px}.who{display:grid!important;place-items:center;flex:none;width:44px!important;height:42px!important;min-width:0!important;border-radius:10px!important;background:var(--cream)!important}.who :global(.bd){width:40px;height:39px}.who :global(.ok){width:26px;height:26px}.target span{flex:1;min-width:0}.target b{display:block;font-size:var(--size-body);color:var(--main)}.target>svg:last-child{width:13px;color:var(--main);flex:none;transition:transform .2s}.target[aria-expanded=true]>svg:last-child{transform:rotate(180deg)}.target i{width:10px;height:10px;border-radius:50%;background:var(--notice-ink)}
 .targets{flex:0 1 auto;max-height:46vh;overflow:auto;border:1px solid var(--line);border-radius:16px;margin-top:6px}.targets button{border:0;padding:5px 14px 5px 7px}.targets button+button{border-top:1px solid var(--line)}.targets button[aria-pressed=true]{background:var(--active)}.targets b{flex:1;min-width:0;font-size:var(--size-text);font-weight:600}.targets i{font:700 var(--size-small)/22px sans-serif;min-width:22px;text-align:center;border-radius:11px;background:var(--notice-ink);color:var(--white)}
 .list{flex:1;min-height:0;overflow:auto;overscroll-behavior:contain;margin:12px -14px;padding:4px 14px 16px;border:solid var(--line);border-width:1px 0}
 .row.ai{--dino:52px;gap:0}.row{display:flex;gap:10px;align-items:flex-start;margin-top:12px}.row>svg{width:42px;height:42px;flex:none}.row>div{flex:1;min-width:0;background:var(--cream);border-radius:4px 18px 18px;padding:10px 15px}.row.ai>div{background:var(--active)}.row p{white-space:pre-wrap;overflow-wrap:anywhere}
 .to{display:flex;align-items:center;gap:10px;width:100%;text-align:left;background:var(--white);border:1px solid var(--line);border-radius:14px;padding:9px 11px;margin-top:9px;line-height:1.5}.to b{font-size:var(--size-body);display:block}.to small{color:var(--main);font-weight:700}
 .pass{display:grid;grid-template-columns:1fr auto;align-items:center;gap:0 10px;width:100%;text-align:left;background:var(--white);border:1px solid var(--line);border-radius:14px;padding:9px 11px;margin-top:10px;line-height:1.5}.pass b{font-size:var(--size-body);grid-column:1}.pass strong{grid-column:2;grid-row:1/3;background:var(--main);color:var(--white);border-radius:20px;padding:9px 14px;font-size:var(--size-small)}.sent{margin-top:8px}.failed{margin:8px 0 0 52px;font-size:var(--size-text)}.failed button{border:1px solid var(--outline);background:var(--white);border-radius:12px;min-height:44px;padding:0 14px;margin:8px 8px 0 0;font-size:var(--size-text);font-weight:600}
 .state{font-size:var(--size-text);color:var(--sub)}
 .problem{flex:none;background:var(--cream);color:var(--notice-ink);border-radius:12px;padding:9px 14px;margin:0 0 8px;font-size:var(--size-text)}
 form{flex:none;display:flex;align-items:flex-end;gap:8px;border:1px solid var(--outline);border-radius:26px;padding:4px 5px 4px 6px}form:focus-within{outline:2px solid var(--focus);outline-offset:-1px}
 textarea{flex:1;min-width:0;font:inherit;font-size:var(--size-head);border:0;outline:0;background:none;resize:none;padding:8px 10px;max-height:130px}form button{width:44px;height:44px;flex:none;border:0;padding:0;border-radius:50%;background:var(--main);display:grid;place-items:center}form button:disabled{background:var(--gray);cursor:not-allowed}form svg{width:24px}
 @keyframes show{from{opacity:0}}@media(prefers-reduced-motion:reduce){.talk{animation:none}}
</style>
