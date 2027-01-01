<script lang="ts">
 // How far each condition of the goal has got, in one list: the condition, the items it takes, and where each of them stands.
 // The status is the item's own, so nothing here can say something else than the backlog. A condition that is met is folded.
 import {untrack} from 'svelte'
 import ItemTicket from './ItemTicket.svelte'
 import Ticket from './Ticket.svelte'
 import StructureView from './Structure.svelte'
 import Things from './Things.svelte'
 import Sign from './Sign.svelte'
 import Dino from './Dino.svelte'
 import {phrases} from './phrases'
 import {yoursToMove} from './statuses'
 import type {Cond} from './goal'
 type Look={id:string;title:string;art:number;state:string}
 // `ask` is what the person can always talk about here; the character says how it stands and offers it in one place.
 let {conds,items,met,go,draft=false,ask,apart=false,rank=()=>0}:{apart?:boolean;rank?:(id:string)=>number;ask?:{label:string;go:()=>void};draft?:boolean;conds:Cond[];items:(c:Cond)=>Look[];met:boolean[];go:(id:string)=>void}=$props()
 let seen=$state<{[n:string]:boolean}>({})
 let all=$derived(conds.map((c,i)=>{const its=items(c),bare=(c.now?.left??[]).filter(l=>!l.item);return{c,n:c.now,met:met[i],its:[...its.filter(x=>x.state!=='完了'),...its.filter(x=>x.state==='完了')],bare,done:its.filter(x=>x.state==='完了').length,of:its.length+bare.length}}))
 let left=$derived([...new Map(all.flatMap(a=>a.its).filter(x=>x.state!=='完了').map(x=>[x.id,x])).values()]), yours=$derived(left.filter(x=>yoursToMove(x.state)).length), rest=$derived(left.length+all.reduce((n,a)=>n+a.bare.length,0))
 // What comes next, in the words of the statuses themselves: nothing is said to be under way that isn't.
 let next=$derived(left.toSorted((x,y)=>rank(x.id)-rank(y.id))[0]), says=$derived(!rest?'達成条件は、すべて達成しました':yours===rest?`残り${rest}件は、あなたの確認待ちです`:yours?`残り${rest}件のうち、${yours}件があなたの確認待ちです`:`残りは${rest}件です`), then=$derived(!next||yours?'':next.state==='案の作成待ち'?`次は「${next.title}」の案を作成します`:`「${next.title}」は${next.state}です`)
 const levelOf=(t:typeof all[number])=>t.met?'達成':t.n?.level==='none'?'未着手':'途中'
 // One stands open, the first that isn't met yet, so that it can be seen what the others hold.
 let open=$state(untrack(()=>Math.max(0,all.findIndex(a=>!a.met)))), a=$derived(all[open])
</script>
<section class="conds" aria-label="達成状況"><h2>達成状況<small>{conds.length}件中{met.filter(Boolean).length}件を達成</small></h2>
<div class="tiles" style:--n={Math.min(conds.length,4)}>{#each all as t,i (t.c.name)}<button aria-expanded={open===i} class:on={open===i} aria-label={`${t.c.name}：${levelOf(t)}`} onclick={()=>open=open===i?-1:i}><Sign icon={t.n?.icon} level={t.met?'good':t.n?.level==='none'?'none':'part'}/><b>{t.n?.short??t.c.name}</b><i class={t.met?'good':t.n?.level==='none'?'none':'part'}>{levelOf(t)}</i><svg class="chev" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg></button>{/each}</div>
{#if a}{#key a.c.name}<div class="cond"><h3>{a.c.name}<small>{a.of?a.met?`${a.of}件すべて完了`:`${a.of}件中${a.done}件が完了`:a.met?'調査で確認済み':'アイテムを準備中'}</small></h3>
 <div class="tickets">{#each a.its as i (i.id)}<ItemTicket id={i.id} title={i.title} state={i.state} line={i.state==='完了'?'':i.state} onclick={()=>go(i.id)}/>{/each}{#each a.bare as l}<Ticket who="dig" title={l.text} line="未着手"/>{/each}</div>
 {#if a.n?.map||a.n?.made?.length}{#if a.of}<button class="see1" aria-expanded={!!seen[a.c.name]} onclick={()=>seen={...seen,[a.c.name]:!seen[a.c.name]}}>{a.n.short}の仕組みを{seen[a.c.name]?'閉じる':'表示'}</button>{/if}{#if !a.of||seen[a.c.name]}<div class="now1">{#if a.n.map}<StructureView s={a.n.map} {go} hot={a.n.hot} made={a.n.made} title={a.n.short}/>{:else}<Things title={a.n.short} list={a.n.made!}/>{/if}</div>{/if}{:else if !a.of&&a.n?.have.length}<ul>{#each a.n.have as t}<li>{t}</li>{/each}</ul>{/if}</div>{/key}{/if}
{#if ask&&!draft}<div class="talk"><svg viewBox="0 0 360 84" preserveAspectRatio="none" aria-hidden="true"><path d="M0 26Q80 4 180 20T360 12V84H0Z" fill="var(--sand)"/><path d="M0 44Q90 26 190 38T360 30V84H0Z" fill="var(--hill)"/></svg><p class:you={yours}><b>{says}</b>{#if then}<small>{#each phrases(then) as t}<span>{t}</span>{/each}</small>{/if}</p><Dino s={!rest?4:yours?3:0}/>{#if !apart}<button onclick={ask.go}>{ask.label}</button>{/if}</div>{:else if rest&&!draft}<p class="turn" class:you={yours}>{says}</p>{/if}</section>
<style>
 .conds{margin-top:18px}h2{display:flex;justify-content:space-between;align-items:baseline;font-size:var(--size-head);color:var(--main);margin:0 0 8px}h2 small{font-size:var(--size-small);font-weight:400;color:var(--ink)}
 .turn{margin:10px 0 0;padding:10px 14px;border-radius:14px;background:var(--tint);font-size:var(--size-text);line-height:1.5;color:var(--ink)}.turn.you{background:var(--cream);color:var(--notice-ink);font-weight:700}
 .tiles{display:grid;grid-template-columns:repeat(var(--n),1fr);gap:6px}.tiles button{display:grid;justify-items:center;align-content:start;gap:4px;min-width:0;border:1px solid var(--line)!important;border-radius:16px!important;background:var(--white);overflow:hidden;padding:0 0 9px!important;color:var(--ink)}.tiles button.on{border-color:var(--main)!important;background:var(--tint);box-shadow:inset 0 0 0 1px var(--main)}
 .talk{position:relative;display:grid;grid-template-columns:auto 1fr;gap:12px 14px;align-items:center;margin-top:12px;padding:14px;border-radius:20px;background:var(--cream);overflow:hidden;--dino:78px}.talk>*{position:relative}.talk>svg{position:absolute;inset:auto 0 0;width:100%;height:96px}.talk>:global(.dino){grid-area:1/1}.talk p{grid-area:1/2;margin:0;padding:11px 14px;border-radius:16px;background:var(--white);font-size:var(--size-text);line-height:1.55;color:var(--ink)}.talk b{display:block;font-size:var(--size-head);color:var(--main)!important;text-wrap:balance}.talk small{display:block;font-size:var(--size-text)}.talk p:before{content:'';position:absolute;right:100%;top:50%;margin-top:-7px;border:7px solid transparent;border-right:11px solid var(--white);border-left:0}.talk span{display:inline-block}.talk .you b{color:var(--notice-ink)!important}.talk button{grid-column:1/3;min-height:48px;border-radius:24px!important;font-size:var(--size-body)!important;background:var(--white)}
 .tiles .chev{width:18px;margin-top:-1px;transition:transform .2s}.tiles .on .chev{transform:rotate(180deg)}.chev path{fill:none;stroke:var(--main);stroke-width:2.4;stroke-linecap:round;stroke-linejoin:round}.tiles b{font-size:var(--size-small);line-height:1.4;color:var(--ink)!important;text-wrap:balance}
 .tiles i{font:700 var(--size-note)/1.6 sans-serif;border-radius:9px;padding:1px 8px;white-space:nowrap}.good{background:var(--main);color:var(--white)}.part{background:var(--cream);color:var(--notice-ink)}.none{background:var(--white);color:var(--sub);box-shadow:inset 0 0 0 1.5px var(--outline)}ul{margin:0;padding:0 14px 12px 32px;font-size:var(--size-text);line-height:1.55}
 .cond{margin-top:16px}.tickets{display:grid;gap:8px}h3{display:flex;justify-content:space-between;align-items:baseline;gap:8px;margin:0;padding:0 2px 9px;font-size:var(--size-head);color:var(--main)}h3 small{flex:none;font-size:var(--size-small);font-weight:400;color:var(--sub)}
 .now1{padding:10px 0}.see1{display:block;width:100%;min-height:44px;margin:10px 0;border:1px solid var(--outline)!important;border-radius:22px!important;background:var(--white)!important;font-size:var(--size-text)!important;font-weight:700!important;color:var(--main)!important}
</style>
