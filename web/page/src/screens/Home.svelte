<script lang="ts">
 import {stateOf,type Item,type Kind} from '../query'
 import {flip} from 'svelte/animate'
 import GoalHead from '../GoalHead.svelte'
 import DoingView from '../Doing.svelte'
 import {goalWorkName,lineOf,stopOf,unbegun} from '../doing'
 import {goalName} from '../goal'
 import Wishes from '../Wishes.svelte'
 import Start from '../Start.svelte'
 import Art from '../Art.svelte'
 import Who from '../Who.svelte'
 import Tabs from '../Tabs.svelte'
 import {fig} from '../band'
 import Dino from '../Dino.svelte'
 import SessionDoor from '../SessionDoor.svelte'
 import StatusIcon from '../StatusIcon.svelte'
 import {yoursToMove} from '../statuses'
 import {who,face} from '../Parts.svelte'
 import Card from '../Card.svelte'
 import Ticket from '../Ticket.svelte'
 import {longer} from '../land'
 import {doingOf,tabOf,calm,workOf,app} from '../state.svelte'
 import {openFrom,openSide,go,ring} from '../go.svelte'
 import {edit,move,resume,saveOrder} from '../act.svelte'
 // On a wide screen the goal and the backlog stand side by side: the backlog's picture follows the goal's height and the place of its road (wide.css).
 let halves:HTMLElement, width=$state(0), W=$derived(longer(width)), ground=$derived(`translate(${(360-W)/2}) scale(${W/360} 1)`)
 $effect(()=>{app.kind;app.goal;const top=app.wide&&halves.querySelector<HTMLElement>('.withgoal');if(!top)return;const see=()=>{const b=top.getBoundingClientRect(),dot=top.querySelector('.land circle')?.getBoundingClientRect();halves.style.setProperty('--tall',b.height+'px');halves.style.setProperty('--scale',String((top.querySelector('.land svg')?.clientHeight||115)/92));if(dot)halves.style.setProperty('--road',b.bottom-dot.top-dot.height/2+'px')},o=new ResizeObserver(see);o.observe(top);for(const e of top.children)o.observe(e);see();return()=>o.disconnect()})
 const lateOf=(i:Item)=>i.stage==='decided'&&!app.v.heldBy(i.id).length?stopOf(i,app.doing,app.clock):undefined
 /** How far an item is, in one line. */
 const standing=(i:Item)=>{const w=app.v.waits(i),d=doingOf(i),late=lateOf(i);return w?`あなたの操作待ち：${w.text}`:i.stage==='choose'?'案を選んで採用する':i.stage==='check'?'結果を確認して受け入れる':d?lineOf(d,app.clock):late&&!late.asked?unbegun(late.at,app.clock):i.stage==='decided'?i.start?.line||i.a?.later||'':''}
</script>
{#snippet ticket(i:Item)}{@const late=lateOf(i)}<Ticket id={i.id} title={i.title} line={standing(i)} late={!!late&&!late.asked} work={app.works.find(w=>w.id===i.id)} onclick={()=>go(i.id)}/>{/snippet}
{#snippet bellButton()}<button class="bell" bind:this={app.bell} aria-label={app.v.count?`通知 ${app.v.count}件`:'通知'} onclick={ring}><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 17V11a6 6 0 0 1 12 0v6l1.500 1.500H4.500zM10 21h4" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"/></svg>{#if app.v.count}<i>{app.v.count}</i>{/if}</button>{/snippet}
 <Tabs at={app.kind}/>
 <div class="halves" bind:this={halves}>
 {#if app.goal}<h2 class="whose">{goalName(app.kind)}</h2>{/if}
 {#if app.goal}<header class="withgoal">{#if app.drafting&&app.goal.done}<DoingView title={goalWorkName(true)} d={app.drafting} now={app.clock} onclick={()=>go('goal')}/>{:else}<GoalHead goal={app.goal.text?app.goal:{...app.goal,text:app.goal.next!.text,conds:app.goal.next!.conds??[]}} met={app.goal.text?app.v.met:(app.goal.next!.conds??[]).map(()=>false)} of={goalName(app.kind)} label={app.goal.text?'':app.v.goalNews} tag={!app.goal.text?'採用待ち':app.v.goalNews&&(app.v.ripe?'達成の判断待ち':`${app.v.goalNews}あり`)} names={app.goal.text&&app.goal.conds.length?app.goal.conds.map(c=>c.now?.short??c.name):undefined} onclick={()=>go('goal')}/>{/if}{@render bellButton()}</header>
 {:else if app.wide}<h2 class="whose">{goalName(app.kind)}</h2><header class="withgoal nogoal"><p><b>ゴールはまだありません</b>Claudeとの会話で、{app.kind==='product'?'実現したいこと':'改善の目的'}を伝えてください</p><i class="land" bind:clientWidth={width}><svg viewBox="{(360-W)/2} 0 {W} 92" aria-hidden="true"><g transform={ground}><path d="M0 58Q80 36 180 52T360 42V82H0Z" fill="var(--sand)"/><path d="M0 74Q90 58 190 70T360 64V92H0Z" fill="var(--hill)"/></g><circle cx="180" cy="70" r="0"/></svg><Dino s={0}/></i>{@render bellButton()}</header>
 {:else}<header bind:clientWidth={width}><h1>{app.kind==='product'?'プロダクトバックログ':'作り方の改善バックログ'}</h1>{#if app.v.path.length}<p>{app.v.path.length}件中{app.v.done.length}件が完了</p>{/if}{@render bellButton()}
  <svg viewBox="{(360-W)/2} 0 {W} 96" aria-hidden="true"><g transform={ground}><path d="M0 62Q80 40 180 56T360 46V96H0Z" fill="var(--sand)"/><path d="M0 78Q90 62 190 74T360 68V96H0Z" fill="var(--hill)"/></g><circle cx="330" cy="22" r="10" fill="var(--sun)"/>
   <path d="M52 72H308" stroke="var(--white)" stroke-width="7" stroke-linecap="round"/>{#if app.v.path.length}<path d={`M52 72H${52+app.gap*Math.max(0,(app.here<0?app.v.path.length:app.here)-(app.here<0?1:0))}`} stroke="var(--main)" stroke-width="7" stroke-linecap="round"/>{/if}
   {#each app.v.path as p,i}{@const x=52+app.gap*i}<circle cx={x} cy="72" r={app.dot} fill={p.stage==='done'?'var(--main)':p.stage==='making'?'var(--notice)':'var(--white)'} stroke={['choose','wait'].includes(p.stage)?'var(--outline)':p.stage==='making'||p.stage==='check'?'var(--notice)':'var(--main)'} stroke-width={app.dot?3:0} class:beat={p.stage==='making'}/>{#if app.dot&&p.stage==='done'}<path d={`M${x-5.500} 72l4 4 7.500-8`} fill="none" stroke="var(--white)" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>{/if}{/each}
   <g transform={`translate(${52+app.gap*Math.max(0,app.here<0?app.v.path.length-1:app.here)-(app.here<0?20:0)} 52)`}>{@render who(0)}</g>{#if app.v.path.length&&(app.v.making.length||app.here<0)}<g transform={`translate(${52+app.gap*(app.v.making.length?app.v.path.indexOf(app.v.making[0]):app.v.path.length-1)+(app.here<0?20:0)} 50)`}>{@render who(1)}</g>{/if}</svg></header>{/if}
  {#if (app.goal||app.wide)&&!app.draft&&(app.v.list.some(i=>i.kind===app.kind)||app.wide&&(app.v.shaped.length||app.works.length))}<h2 class="whose backlog">{app.kind==='product'?'プロダクトバックログ':'作り方の改善バックログ'}{#if app.v.path.length}<small>{app.v.path.length}件中{app.v.done.length}件が完了</small>{/if}</h2>{/if}
  {#if app.v.lead&&!app.draft}<button class="item first" data-id={app.v.lead.id} onclick={()=>go(app.v.lead!.id)}><small class="tag">次に対応するアイテム<i><StatusIcon name={stateOf(app.v.lead)}/> {stateOf(app.v.lead)}</i></small>{#if workOf(app.v.lead)>=0}<Dino s={workOf(app.v.lead)}/>{/if}<Art kind={app.v.lead.art}/><span><b>{app.v.lead.title}</b>{#if app.v.waits(app.v.lead)}<small>あなたの操作待ち：{app.v.waits(app.v.lead)!.text}</small>{:else if app.v.lead.stage!=='check'&&app.v.lead.rank}<small>{app.v.lead.rank}</small>{/if}</span></button>{/if}
  <div class="rest">
 {#if !app.v.list.some(i=>i.kind===app.kind)&&app.kind==='product'}<h2 class="whose">最初のアイテムまで</h2><Start draft={!!app.goal&&!app.goal.text} adopted={!!app.goal?.text} told={app.mine.length>0} open={()=>go('goal')}/>{:else if !app.v.list.some(i=>i.kind===app.kind)}<div class="work none"><Dino s={0}/><p>まだアイテムはありません<small>Claudeとの会話で、{app.kind==='product'?'作りたいプロダクト':'改善したいこと'}を伝えてください</small></p></div>{/if}
  {#if (app.v.list.some(i=>i.kind===app.kind)||app.v.shaped.length)&&!app.draft}<div class="strip" role="group" aria-label="ステータス"><svg class="hill" viewBox="0 0 360 150" preserveAspectRatio="none" aria-hidden="true"><path d="M0 76Q80 54 180 70T360 60V150H0Z" fill="var(--sand)"/><path d="M0 104Q90 88 190 100T360 94V150H0Z" fill="var(--hill)"/></svg><div class="voice"><svg class="sky" viewBox="0 0 334 84" aria-hidden="true"><circle cx="238" cy="18" r="10" fill="var(--sand)"/></svg><button aria-pressed={app.tab==='要望'} onclick={()=>app.tabs1={...app.tabs1,[app.kind]:'要望'}}><svg viewBox="0 0 206 78" aria-hidden="true"><path d="M30 74Q5 74 5 54Q5 37 22 34Q22 14 44 13Q53 3 70 7Q84-1 99 7Q121 1 133 15Q153 10 162 26Q182 23 188 38Q201 42 201 56Q201 74 180 74Z"/><g transform="translate(47 47) scale(1.6)">{@render face(0)}</g></svg><b>要望</b><small>対応中 {app.wants}件</small></button>{#if app.tab==='要望'}<i class="rider">{@html fig('dig','play')}</i>{/if}</div><SessionDoor works={app.works} up={['受け入れ待ち','完了'].includes(app.tab)} open={()=>go('session')}/>{#each app.tabs as s,n (s.name)}<button aria-pressed={app.tab===s.name} aria-label={`${s.name} ${s.n}件`} class:you={yoursToMove(s.name)&&s.n>0} onclick={()=>app.tabs1={...app.tabs1,[app.kind]:s.name}}><i class="stage1">{#if app.tab===s.name}{@html fig(app.kind==='harness'?'tune':(['jam','mix','flow','live','live'] as const)[n],'play')}{/if}</i><b>{s.n}</b><span>{s.name}</span></button>{/each}</div>{:else if app.works.length&&!app.draft}<div class="only"><svg viewBox="0 0 360 150" preserveAspectRatio="none" aria-hidden="true"><path d="M0 76Q80 54 180 70T360 60V150H0Z" fill="var(--sand)"/><path d="M0 104Q90 88 190 100T360 94V150H0Z" fill="var(--hill)"/></svg><SessionDoor works={app.works} up={false} open={()=>go('session')}/></div>{/if}
  {#if app.reviews&&!app.draft}<h2 class="whose">振り返り</h2><Card name="今週" look="week" onclick={()=>openSide('review')}><span class="nums">{#each [{...app.v.counted.rows[2],name:'受け入れ'},app.v.counted.again,app.v.counted.back] as r (r.name)}<span class:ng={r.name==='再発'&&r.week}><b>{r.week}</b>{r.name}</span>{/each}</span></Card>{/if}
  {#if !app.draft&&app.tab==='要望'}{#if app.openWishes.length}<Wishes doing={app.wishDoing} list={app.openWishes} go={openFrom} bind:all={app.allWishes}/>{:else}<div class="work none"><Dino s={0}/><p>対応中の要望はありません</p></div>{/if}{/if}
  {#if app.draft}<div class="lead"><h2>優先順位</h2></div>
   {#each app.shown as i,n (i.id)}<div animate:flip={{duration:calm()?0:220}}><div class="item row"><em>{n+1}</em><i class="who"><Who id={i.id}/></i><span><b>{i.title}</b></span><button aria-label={`${i.title}を上へ`} disabled={!n} onclick={e=>move(i.id,-1,e)}>↑</button><button aria-label={`${i.title}を下へ`} disabled={n===app.shown.length-1} onclick={e=>move(i.id,1,e)}>↓</button></div></div>{/each}
   <div class="deck two"><button class="re" onclick={()=>{app.draft=null;app.problem=''}}>キャンセル</button><button class="go" data-hold={!!app.sending||undefined} onclick={saveOrder}>優先順位を保存</button></div>
  {:else}<div class="groups">{#if app.v.lead&&tabOf(stateOf(app.v.lead))===app.tab&&!app.v.groups.some(g=>g.name===stateOf(app.v.lead!))}<div class="lead"><h2 class="group" class:you={yoursToMove(app.tab)}><StatusIcon name={stateOf(app.v.lead)}/>{stateOf(app.v.lead)}</h2>{#if workOf(app.v.lead)>=0}<Dino s={workOf(app.v.lead)} still/>{/if}</div><div class="tickets">{@render ticket(app.v.lead)}</div>{/if}{#if !['要望','完了'].includes(app.tab)&&!app.tabs.find(s=>s.name===app.tab)?.n}<div class="work none"><Dino s={0}/><p>{app.tab}のアイテムはありません</p></div>{/if}{#each app.v.groups.filter(g=>tabOf(g.name)===app.tab) as g (g.name)}<div class="lead"><h2 class="group" class:you={yoursToMove(g.name)}><StatusIcon name={g.name}/>{g.name}</h2>{#if !g.items.length}<Dino s={0} still/>{:else if workOf(g.items[0])>=0}<Dino s={workOf(g.items[0])} still={g.items[0].stage!=='making'}/>{/if}{#if g.name===app.v.sorts&&app.v.queue.length>1&&app.ready}<button class="quiet" onclick={edit}>優先順位を変更</button>{/if}</div>
   {#each g.mixes as m (m.id)}<button class="offer" class:joined={m.on} onclick={()=>go(m.id)}><i>{#each m.items.slice(0,2) as i (i.id)}<Art kind={i.art}/>{/each}</i><span><small>{m.on?`${m.items.length}件をまとめて検討`:`まとめて検討できる${m.items.length}件`}</small><b>{m.name}</b>{#if !m.on}<em>{m.why}</em>{/if}</span><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 5l7 7-7 7" fill="none" stroke="currentColor" stroke-width="2.600" stroke-linecap="round" stroke-linejoin="round"/></svg></button>{/each}
   <div class="tickets">{#each app.v.lead&&stateOf(app.v.lead)===g.name?[app.v.lead,...g.items]:g.items as i (i.id)}{@const late=lateOf(i)}{@render ticket(i)}{#if late}<div class="begin">{#if late.asked}<p role="status">開始を依頼しました</p>{:else}<button data-hold={!!app.sending||undefined} disabled={!app.ready} onclick={e=>resume('',e,i.id)}>開始を依頼</button>{/if}</div>{/if}{/each}</div>{/each}</div>{/if}
  {#if app.problem}<p class="problem" role="alert">{app.problem}</p>{/if}
  {#if !app.draft&&app.tab==='完了'}{#if app.v.done.length}<div class="lead"><h2 class="group"><StatusIcon name="完了"/>完了<small>{app.v.done.length}件</small></h2><Dino s={4} still/></div><div class="tickets">{#each app.all?app.v.done:app.v.done.slice(0,5) as i (i.id)}<Ticket id={i.id} title={i.title} unread={i.unread} onclick={()=>go(i.id)}/>{/each}</div>
    {#if app.v.done.length>5}<button class="quiet all" onclick={()=>app.all=!app.all}>{app.all?'折りたたむ':`すべて表示（${app.v.done.length}件）`}</button>{/if}{/if}
  {/if}
 </div></div>

<style common>
 .nogoal p{margin:14px 70px 0 16px;display:block;line-height:1.6}.nogoal p b{display:block;font-size:var(--size-head)}.nogoal .land{display:block;position:relative;margin-top:auto;padding-bottom:33px;background:linear-gradient(transparent 60%,var(--hill) 60%);--dino:78px}.nogoal .land :global(.dino){position:absolute;left:50%;bottom:44px;transform:translateX(-50%)}
 .withgoal{padding:0;min-height:0}.bell{position:absolute;right:10px;top:10px;width:46px;height:46px;border-radius:50%!important;padding:0!important;display:grid;place-items:center;background:var(--white)}
 .bell svg{width:24px;height:24px}
 .bell i{position:absolute;right:-4px;top:-3px;min-width:21px;height:21px;box-sizing:border-box;padding:0 5px;border-radius:11px;background:var(--cloth);color:var(--white);font:700 var(--size-small)/21px sans-serif;text-align:center}
 .item{display:flex;align-items:center;gap:12px;width:100%;text-align:left;border:1px solid var(--line)!important;border-radius:16px!important;background:var(--white);color:var(--ink);padding:13px!important;margin-top:9px;min-height:72px;line-height:1.5}
 .item :global(>svg){width:44px;height:44px;flex:none}.item span{flex:1;min-width:0}.item b{font-size:var(--size-body);display:block}.item small{color:var(--sub);font-size:var(--size-small);font-weight:400}
 .offer{display:flex!important;align-items:center;gap:12px;width:100%;text-align:left;background:var(--cream);border:2px solid var(--mascot)!important;border-radius:18px!important;padding:9px 13px!important;margin:9px 0;min-height:72px;color:var(--ink);line-height:1.45}
 .offer.joined{background:var(--white);border-color:var(--main)!important}.offer i{display:flex;flex:none}.offer i :global(svg){width:40px;height:40px;border-radius:11px;border:2px solid var(--white);box-sizing:border-box}
 .offer i :global(svg+svg){margin-left:-14px;margin-top:9px}.offer span{flex:1;min-width:0}.offer small{display:block;font-size:var(--size-small);color:var(--main);font-weight:700}.offer b{font-size:var(--size-head)}
 .offer em{display:block;font-size:var(--size-small);font-style:normal;font-weight:400;color:var(--ink)}.offer>svg{width:22px;flex:none;color:var(--main)}
 .nums{display:grid;grid-template-columns:repeat(3,1fr);text-align:center;font-size:var(--size-small);color:var(--sub)}.nums b{display:block;font-size:var(--size-top);line-height:1.3;color:var(--ink)}.nums .ng b{color:var(--notice-ink)}.nums span+span{border-left:1px solid var(--line)}
 .lead{display:flex;justify-content:space-between;align-items:center;margin-top:18px;min-height:44px}.lead:has(button)+.tickets{margin-top:10px}.lead h2{margin:0}.item{gap:10px}.item :global(>svg){width:40px!important;height:40px!important}
 .item em{font:700 var(--size-title) Georgia,serif;color:var(--main);flex:none;min-width:20px;text-align:center}.row{min-height:52px;padding:6px 13px!important}.row b{font-size:var(--size-body)}div.item{box-sizing:border-box}
 .row .who{display:grid;place-items:center;flex:none;width:44px;height:42px;border-radius:10px;background:var(--cream)}.who :global(.bd){width:40px;height:39px}.who :global(.ok){width:26px;height:26px}
 div.row button{flex:none;width:44px;min-height:44px;font-size:var(--size-title);padding:0}.first{flex-wrap:wrap;border:2px solid var(--main)!important;border-radius:20px!important;padding:13px 14px 14px!important;margin-top:12px}
 .first :global(>svg){width:60px!important;height:60px!important}.first .tag{flex:1 0 100%;color:var(--main);font-weight:700;font-size:var(--size-text)}.first b{font-size:var(--size-title)}
 .whose{display:flex;flex-wrap:wrap;align-items:baseline;justify-content:space-between;gap:0 10px;margin:22px 2px 8px;font-size:var(--size-title);line-height:1.4;color:var(--main)}.whose small{white-space:nowrap;font-size:var(--size-small);font-weight:400;color:var(--sub)}
 .halves>.whose:first-child,.kinds+.halves>.rest:first-child>.whose:first-child{margin-top:16px}.whose+.withgoal,.whose+.rest>.strip:first-child,.whose+.first{margin-top:0}
 .strip{position:relative;display:grid;grid-template-columns:repeat(5,1fr);margin-top:12px;padding:8px 6px 10px;border-radius:18px;overflow:hidden;background:var(--cream);--dino:58px}
 /* Work goes on before the first item, or only in the other backlog: the way into the session stands alone on the hills. */
 .only{position:relative;height:154px;margin-top:12px;border-radius:18px;overflow:hidden;background:var(--cream)}.only>svg{position:absolute;inset:auto 0 0;width:100%;height:110px}
 .strip .hill{position:absolute;inset:auto 0 0;width:100%;height:150px}.strip:after{content:'';position:absolute;left:calc(10% + 4px);right:calc(10% + 4px);bottom:69px;height:7px;border-radius:4px;background:var(--white)}
 .strip>button{position:relative;z-index:1;display:grid;justify-items:center;grid-template-rows:56px 44px 1fr;border:0!important;border-radius:0!important;background:none!important;box-shadow:none!important;padding:0!important;color:var(--ink)}
 .voice{position:relative;z-index:1;grid-column:1/-1;height:80px;margin-bottom:-2px}.sky{position:absolute;inset:0;width:100%;height:100%}
 .voice button{box-shadow:none!important;position:absolute;left:4px;top:0;width:206px;height:78px;padding:0!important;border:0!important;border-radius:30px!important;background:none!important;text-align:left}
 .voice button svg{position:absolute;inset:0;width:206px;height:78px;overflow:visible}.voice button svg>path{fill:var(--white);stroke:var(--white);stroke-width:3;stroke-linejoin:round}
 .voice button[aria-pressed=true] svg>path{fill:var(--mint);stroke:var(--main)}.strip .voice b,.voice small{position:absolute;left:73px;display:block;width:auto;height:auto;margin:0;border:0;background:none;text-align:left}
 .strip .voice b{top:27px;font-size:var(--size-title);line-height:1.3;color:var(--main)}.voice small{top:49px;font-size:var(--size-small);line-height:1.3;font-weight:400;color:var(--ink)}.rider{position:absolute;left:146px;bottom:4px}
 .stage1 :global(.bd){position:absolute;left:50%;bottom:-3px;width:62px;transform:translateX(-50%)}.rider :global(.bd){width:62px}
 .stage1{position:relative;display:block;width:100%;height:56px}.stage1 :global(.dino){position:absolute;left:50%;bottom:-3px;transform:translateX(-50%)}
 .strip~.lead :global(.dino),.strip~.groups .lead :global(.dino),.strip~.groups .none :global(.dino),.strip~.none :global(.dino){display:none}
 .strip b{display:grid;place-items:center;width:40px;height:40px;margin:2px;box-sizing:border-box;border-radius:50%;border:3px solid var(--outline);background:var(--white);font-size:var(--size-title);line-height:1;color:var(--main)}
 .strip .you b{border-color:var(--notice);color:var(--notice-ink)}
 .strip span{display:grid;place-items:center;min-height:36px;box-sizing:border-box;width:calc(100% - 4px);margin-top:3px;padding:1px 2px;border-radius:10px;background:var(--glass);font-size:var(--size-note);line-height:1.3;text-align:center}
 .strip span{word-break:keep-all;overflow-wrap:anywhere}.strip>button[aria-pressed=true] b{background:var(--main);border-color:var(--main);color:var(--white)}
 .strip>button[aria-pressed=true] span{background:var(--main);color:var(--white)}
 .tag i{margin-left:9px}.group{--dino:48px}.group :global(.dino){margin:-10px 0 -4px auto}.lead :global(.dino){--dino:52px;margin:-10px 6px -2px auto}
 .first :global(.dino){position:absolute;right:8px;top:-6px;--dino:74px}.first{position:relative}.first b{text-wrap:balance}.first :global(.dino ~ span){padding-right:70px}@media(max-width:374px){.first .tag{display:flex;flex-wrap:wrap;align-items:center;gap:4px 9px;box-sizing:border-box}.first .tag:has(+:global(.dino)){padding-right:64px}.first .tag i{margin-left:0;white-space:nowrap;line-height:1.45}}
 .group{display:flex;align-items:center;gap:7px;color:var(--main)}.group.you{color:var(--notice-ink)}.tickets{display:grid;gap:8px}.group small{font-size:var(--size-small);font-weight:400;color:var(--sub)}
 .begin button{width:100%;min-height:44px;margin:0}.begin p{margin:0;text-align:center;font-weight:700;font-size:var(--size-text);color:var(--main)}
 .list b i{font:700 var(--size-note)/1.6 sans-serif;color:var(--white);background:var(--cloth);border-radius:9px;padding:1px 8px;margin-left:7px;display:inline-block;white-space:nowrap}.list .mini{width:44px}.mini{width:58px;flex:none}
 .tag i{font:700 var(--size-note)/1.6 sans-serif;border-radius:10px;padding:2px 9px;background:var(--canvas);color:var(--ink)}.tag i{background:var(--notice);color:var(--white)}
</style>
