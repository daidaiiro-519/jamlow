<script lang="ts">
 // The goal's own screen. The picture on top says the goal, its conditions and how far each has got; below it stands only what is left to do.
 import GoalHead from './GoalHead.svelte'
 import DoingView from './Doing.svelte'
 import {goalWorkName,type Doing} from './doing'
 import Now from './Now.svelte'
 import Conds from './Conds.svelte'
 import Art from './Art.svelte'
 import StatusIcon from './StatusIcon.svelte'
 import {face} from './Parts.svelte'
 import Dino from './Dino.svelte'
 import {app} from './state.svelte'
 import {added,removed,sortOf,history,facing,goalName,type Goal,type Cond,type Of} from './goal'
 import type {Press} from './goal'
 type Look={id:string;title:string;art:number;state:string}
 let {work,now,of='product',goal,items,met,rank,judge,ready,sending,problem,go,consult,press,stateOf}:{rank:(id:string)=>number;work?:Doing;now:number;of?:Of;stateOf:(id:string)=>string;judge:boolean;goal:Goal;items:(c:Cond)=>Look[];met:boolean[];ready:boolean;sending:boolean;problem:string;go:(id:string)=>void;consult:()=>void;press:(what:Press,e:Event)=>void}=$props()
 const day=(t:number)=>new Date(t).toLocaleDateString('ja-JP',{year:'numeric',month:'numeric',day:'numeric'})
 let steps=$derived(goal.conds.map(c=>{const its=items(c);return{name:c.name,count:its.length?`${its.filter(i=>i.state==='完了').length}/${its.length}件 完了`:'アイテム なし'}}))
 let left=$derived([...new Map(goal.conds.flatMap(items).filter(i=>i.state!=='完了').map(i=>[i.id,i])).values()])
 let surveyed=$derived(facing(goal).some(c=>c.now))
 let sort=$derived(sortOf(goal)), past=$derived(history(goal)), won=$derived((goal.log??[]).filter(l=>l.done).toReversed().map(l=>({goal:{...l,why:''} as Goal,met:l.conds.map(()=>true)})))
 // The review of the goal is offered by the character under the conditions, unless a card or the work under way already speaks there.
 let reviewName=$derived(goal.done?'次のゴールを相談':'ゴールの見直しを相談'), talk=$derived(!goal.next&&!judge&&!work&&surveyed)
 // While the next goal is a draft, the achieved one is still the current record; it belongs in the same list as the earlier ones.
 let after=$derived(!!work&&!!goal.done), reachedAll=$derived(sort==='fresh'&&goal.text?[{goal:{...goal,done:goal.done??goal.at,next:null} as Goal,met},...won]:won)
</script>
{#if after}<div class="doing1"><DoingView title={goalWorkName(true)} d={work!} {now}/></div><!-- While the next goal is made, the achieved one stays in sight, with the way back from that judgement in its own card. -->
<section class="latest"><h2>達成したゴール</h2>{@render reached({...goal,done:goal.done??goal.at,next:null},met,undo)}</section>
{:else if sort!=='fresh'}<header><GoalHead of={goalName(of)} {goal} {met} {steps} bare={surveyed&&sort!=='add'}/>{#if app.wide&&!goal.next&&!judge}<button class="review" onclick={consult}>{reviewName}</button>{/if}</header>
<!-- The next goal is drawn the way it will look once adopted; the words it comes from and the achieved goal wait folded below. -->
{:else}{@const next=goal.next!}{@const conds=next.conds??[]}<section class="next"><GoalHead goal={{text:next.text,why:'',at:next.at,conds}} met={conds.map(()=>false)} steps={conds.map(c=>({name:c.name,count:''}))} label={goal.text?'次のゴール案':`${goalName(of)}案`} bare={surveyed}/>
 {#if ready}<div class="pair"><button class="keep" data-hold={sending||undefined} onclick={consult}>相談する</button><button class="go" data-hold={sending||undefined} onclick={e=>press('adopt',e)}>採用する</button></div>{/if}</section>{/if}
{#if problem}<p class="problem" role="alert">{problem}</p>{/if}
{#if surveyed&&!after}<Conds conds={facing(goal)} {items} met={sort==='fresh'?facing(goal).map(c=>!items(c).length&&c.now?.level==='good'&&!c.now.left.length):met} draft={sort==='fresh'} ask={talk?{label:reviewName,go:consult}:undefined} apart={app.wide} {rank} {go}/>{/if}
<!-- Claude speaks in one place, and only one thing is asked at a time: a draft first, then whether the goal is achieved. -->
{#snippet card(title:string,left:string,l:(e:Event)=>void,right:string,r:(e:Event)=>void,inside:any,asks=false)}<section class="draft"><Dino s={asks?3:0}/><div class="says"><b>{title}</b>{@render inside()}</div>
 {#if ready}<button class="keep" data-hold={sending||undefined} onclick={l}>{left}</button><button class="go" data-hold={sending||undefined} onclick={r}>{right}</button>{/if}</section>{/snippet}
{#snippet back(name:string)}<button class="undo" data-hold={sending||undefined} onclick={e=>press('undo',e)}><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 6L4 11l5 5M4 11h10a5 5 0 0 1 0 10h-3" fill="none" stroke="currentColor" stroke-width="2.400" stroke-linecap="round" stroke-linejoin="round"/></svg>{name}</button>{/snippet}
{#snippet undo()}{#if ready}<div class="foot">{@render back('達成の判断を取り消す')}</div>{/if}{/snippet}
{#snippet reached(g:Goal,all:boolean[],foot?:any)}{@const told=g.conds.some(c=>c.now)}<div class="reached"><GoalHead goal={g} met={all} steps={g.conds.map(c=>({name:c.name,count:''}))} bare={told} label={`${day(g.done!)}に達成`}/>{#if told}<Now conds={g.conds} past {stateOf} {go}/>{/if}{@render foot?.()}</div>{/snippet}
{#snippet source()}{#if goal.next?.said?.length}<details class="said"><summary>元にした会話（{goal.next.said.length}件）</summary>{#each goal.next.said as s}<blockquote>{s.text}<small>{day(s.at)}の会話</small></blockquote>{/each}</details>{/if}{/snippet}
{#snippet more()}{#if added(goal).length>1}{#each added(goal) as c}<p>{c.name}</p>{/each}{/if}{#if goal.next!.why}<p>{goal.next!.why}</p>{/if}{@render source()}{/snippet}
{#snippet change()}{#if goal.next!.why}<p>{goal.next!.why}</p>{/if}{#each added(goal) as c}<p><i>追加</i>{c.name}</p>{/each}{#each removed(goal) as c}<p><i>削除</i>{c.name}</p>{/each}{@render source()}{/snippet}
{#snippet real()}<p>達成条件は、すべて達成しました。実際に使って判断してください。</p>{/snippet}
{#if sort==='add'}{@render card('達成条件の追加案','追加しない',e=>press('decline',e),'追加する',e=>press('adopt',e),more)}
{:else if sort==='change'}{@render card('ゴールの変更案','変更しない',e=>press('decline',e),'変更案を採用',e=>press('adopt',e),change)}
{:else if sort==='fresh'}{#if goal.next!.why||goal.next!.said?.length}<details><summary>この案の理由</summary>{#if goal.next!.said?.some(s=>s.for)}<ol class="why">{#each goal.next!.said.filter(s=>s.for) as s}<li><b>{s.for}</b><svg viewBox="-13 -13 26 26" aria-label="あなたの発言">{@render face(0)}</svg><q>{s.text}</q></li>{/each}</ol>{:else}{#if goal.next!.why}<p>{goal.next!.why}</p>{/if}{#each goal.next!.said??[] as s}<blockquote>{s.text}<small>{day(s.at)}の会話</small></blockquote>{/each}{/if}</details>{/if}
{:else if judge}{@render card('ゴールを達成できましたか？','まだ足りない',e=>press('lack',e),'達成した',e=>press('done',e),real,true)}
{:else if work&&goal.lack}<div class="doing1"><DoingView title={goalWorkName(false)} d={work} {now}/></div><blockquote class="lack">{goal.lack.said}<small>{day(goal.lack.at)}に送信した、足りない点</small></blockquote>{#if ready}{@render back('送信を取り消す')}{/if}{/if}
{#if left.length&&!surveyed&&!after}<h2>残りのアイテム</h2><div class="list">{#each left as i (i.id)}<button onclick={()=>go(i.id)}><Art kind={i.art}/><span><b>{i.title}</b><small><StatusIcon name={i.state}/> {i.state}</small></span></button>{/each}</div>{/if}
{#if !goal.next&&!judge&&!talk&&!after&&!app.wide}<button class="wide" onclick={consult}>{reviewName}</button>{/if}
{#snippet pic(k:string,d:string)}<svg class={k} viewBox="0 0 40 36" aria-hidden="true"><rect width="40" height="36" rx="10"/><path {d}/></svg>{/snippet}
<div class="folds">{#if sort!=='fresh'&&!after}<details><summary>{@render pic('y','M10 9h20v13H19l-5 5v-5h-4zM15 14h10M15 17.500h6')}ゴールの背景</summary><p>{goal.why}</p><small>{day(goal.at)}に採用</small></details>{/if}
{#if reachedAll.length}<details class="won"><summary>{@render pic('g','M13 29V8M13 9h15l-4 5 4 5H13')}{after?'以前のゴール':'達成したゴール'}（{reachedAll.length}件）</summary>{#each reachedAll as r}{@render reached(r.goal,r.met)}{/each}</details>{/if}
{#if past.length}<details class="past"><summary>{@render pic('b','M20 8a10 10 0 1 0 .01 0M20 12.500V18l4 2.500')}変更履歴（{past.length}件）</summary>{#each past as p}<p>{p.what}</p><small>{p.from?`${day(p.from)}から${day(p.at)}まで`:day(p.at)}</small>{/each}</details>{/if}</div>
<style>
 .review{position:absolute;right:14px;top:12px;min-height:44px;padding:0 18px!important;border-radius:22px!important;font-size:var(--size-text)!important}
 .folds{margin-top:16px;border:1px solid var(--line);border-radius:18px;background:var(--white);overflow:hidden}.folds:empty{display:none}.folds>details{margin:0;padding:0 14px}.folds>details:first-child{border-top:0}.folds>details>summary{display:flex;align-items:center;gap:11px;min-height:58px;padding:0}.folds>details>summary:after{content:'';width:8px;height:8px;margin:-4px 4px 0 auto;border:solid var(--main);border-width:0 2px 2px 0;transform:rotate(45deg)}.folds>details[open]>summary:after{transform:rotate(-135deg);margin-top:5px}.folds summary svg{width:40px;flex:none}.folds summary path{fill:none;stroke:var(--main);stroke-width:2.600;stroke-linecap:round;stroke-linejoin:round}.y rect{fill:var(--peach)}.g rect{fill:var(--mint)}.b rect{fill:var(--sky)}
 .doing1{margin-top:12px}.undo{display:flex;align-items:center;justify-content:center;gap:8px;box-sizing:border-box;width:100%;min-height:48px;border:1px solid var(--outline)!important;border-radius:24px!important;background:var(--white)!important;font-size:var(--size-body)!important;font-weight:700!important;color:var(--main)!important}.undo svg{width:20px;flex:none}.lack+.undo{margin:10px 0 14px}.latest h2{font-size:var(--size-title)}.latest .reached{margin-bottom:0}.foot{padding:0 10px 12px;background:var(--white)}.reached>:global(.goal+.foot){padding-top:12px}header{border-radius:18px;overflow:hidden;background:var(--cream);margin-top:12px}
 h2{font-size:var(--size-head);color:var(--main);margin:22px 0 8px}p{margin:0}
 .list{border:1px solid var(--line);border-radius:18px;overflow:hidden;background:var(--white)}.list button{display:flex;align-items:center;gap:11px;width:100%;box-sizing:border-box;text-align:left;border:0!important;border-radius:0!important;background:none;padding:10px 13px!important;min-height:64px;line-height:1.45}.list>*+*{border-top:1px solid var(--line)!important}
 .list button :global(>svg){width:44px;height:44px;flex:none}.list span{flex:1;min-width:0}.list b{display:block;font-size:var(--size-body);color:var(--ink)}.list small{display:block;font-size:var(--size-small);font-weight:400;color:var(--sub)}
 .wide{width:100%;margin-top:16px;min-height:48px;font-size:var(--size-body)!important}
 .draft{display:grid;grid-template-columns:repeat(4,1fr);gap:12px 10px;align-items:end;margin-top:12px;border:2px solid var(--main);border-radius:20px;background:var(--cream);padding:14px;--dino:76px}.draft>:global(.dino){margin-left:-4px}.says{grid-column:2/5;align-self:center;position:relative;min-width:0;padding:11px 14px 12px;border-radius:16px;background:var(--white);line-height:1.55}.says:before{content:'';position:absolute;right:100%;bottom:26px;border:7px solid transparent;border-right:11px solid var(--white);border-left:0}.says b{display:block;color:var(--main);font-size:var(--size-head);text-wrap:balance}.says p{font-size:var(--size-text);text-wrap:pretty}.says p+p{margin-top:3px}blockquote{margin:7px 0 0;padding:8px 12px;border-radius:12px;background:var(--paper);font-size:var(--size-text);line-height:1.55;white-space:pre-wrap;overflow-wrap:anywhere;color:var(--ink)}blockquote small{display:block;font-size:var(--size-small);color:var(--sub);margin-top:2px}.says i{font-style:normal;font-weight:700;color:var(--main);margin-right:8px}
 .next{border:2px solid var(--main);border-radius:20px;overflow:hidden;background:var(--cream);margin-top:12px}.pair{display:grid;grid-template-columns:1fr 1fr;gap:10px;background:var(--white);padding:12px 14px}.next+details{margin-top:12px;border-top:0}details>blockquote:last-child{margin-bottom:12px}
 .why{list-style:none;margin:0 0 12px;padding:0}.why li{display:grid;grid-template-columns:32px 1fr;gap:4px 9px;align-items:center;padding:9px 0}.why b{grid-column:1/3;font-size:var(--size-body);color:var(--ink)}.why svg{width:32px}.why q{quotes:none;background:var(--cream);border-radius:4px 16px 16px 16px;padding:8px 13px;font-size:var(--size-text);line-height:1.55}.reached{border:1px solid var(--line);scroll-margin-top:66px;border-radius:18px;overflow:hidden;background:var(--cream);margin-bottom:14px}
 .said{border:0;margin:4px 0 0}.said summary{padding:9px 0;font-size:var(--size-text)}
 .draft button,.pair button{min-height:48px;font-size:var(--size-body)!important;padding:6px!important;border-radius:24px!important}.draft .go,.pair .go{background:var(--main)!important;color:var(--white)!important;border-color:var(--main)!important}.draft .keep{grid-column:1/3}.draft .go{grid-column:3/5}
 details{border-top:1px solid var(--line);margin-top:16px}details+details{margin-top:0}summary{padding:13px 2px;font-weight:700;color:var(--main);cursor:pointer}details p{line-height:1.7;margin:0 2px}details small{display:block;font-size:var(--size-small);color:var(--sub);margin:2px 2px 12px}
</style>
