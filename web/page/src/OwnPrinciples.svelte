<script lang="ts">
 // The principles of this product. One is proposed from what the person said several times; only their press adds it.
 import Dino from './Dino.svelte'
 import NoPrinciples from './NoPrinciples.svelte'
 import OwnPicture from './OwnPicture.svelte'
 import Principle from './Principle.svelte'
 import {phrases} from './phrases'
 import Points from './Points.svelte'
 import {saysOf as says} from './principles'
 import Again from './Again.svelte'
 import {sameOf} from './measure'
 import {principle} from './act.svelte'
 import {app} from './state.svelte'
 const LIMIT=10
 let {active,proposed:next,set}=$derived(app.v.own)
 // In their groups, like the common ones. A set of proposals waits for the person in the place each will have.
 // The one a proposal takes the place of is named on that proposal instead.
 let kept=$derived(active.filter(p=>!set.some(s=>s.with===p.id)))
 let groups=$derived((app.principles?.groups??[]).filter(g=>[...kept,...set].some(p=>p.group===g.name)))
 let bands=$derived([...groups.map(g=>({...g,list:[...kept,...set].filter(p=>p.group===g.name).sort((a,b)=>a.id<b.id?-1:1)})),{name:groups.length?'そのほか':'追加済みの原則',means:groups.length?'':`${active.length}件（${LIMIT}件まで）`,list:[...kept,...set].filter(p=>!groups.some(g=>g.name===p.group))}].filter(g=>g.list.length))
 let order=$derived(bands.flatMap(g=>g.list))
 let old=$derived(next?.with?active.find(p=>p.id===next.with):undefined)
 let change=$derived(app.v.change)
 let said=$derived(next?.from?sameOf(app.remarks,app.wishes).filter(r=>r.id===next.from||next.also?.includes(r.id)).flatMap(r=>r.steps).sort((a,b)=>a.at-b.at).filter(s=>!change||s.at>(old?.added??0)).flatMap(s=>s.said??[]):[])
 let lead=$derived(set.length?`原則の案を${set.length}件作成しました。追加しますか？`:change?`原則の追加後に、同じ指摘が${said.length}回ありました。原則を変更しますか？`:old?`${active.length>=LIMIT?`原則は${LIMIT}件までです。`:''}今ある原則と統合しますか？`:next?`${said.length?`同じ指摘が${said.length}回ありました。`:''}原則に追加しますか？`:'すべての作業で、守る原則です')
 // A number stays with what it counts.
 let words=$derived(phrases(lead).reduce((a:string[],w)=>/[0-9]$/.test(a.at(-1)??'')?[...a.slice(0,-1),a.at(-1)+w]:[...a,w],[]))
</script>
{#if !order.length&&!next}<NoPrinciples/>{:else}<div class="own"><div class="top"><div class="lead"><p>{#each words as t}<span>{t}</span>{/each}</p><Dino s={next||set.length?3:0}/></div>
 {#if set.length}{#if app.ready}<button class="all" data-hold={!!app.sending||undefined} onclick={e=>principle('','all',e)}>{set.length}件を原則に追加</button>{:else}<p class="tell">Claudeとの会話で「原則の追加案を採用します」と送信してください。</p>{/if}{#if app.problem}<p class="tell" role="alert">{app.problem}</p>{/if}{/if}
 {#if next}<section class="add" aria-label={change?'原則の変更案':'原則の追加案'}><em>{change?'変更案':old?'統合案':'追加案'}</em><div class="im" aria-hidden="true"><OwnPicture svg={next.pic}/></div><h4>{next.name}</h4>{#if next.text&&!next.aim}<p>{next.text}</p>{/if}<Points points={says(next).points}/>
  {#if old}<div class="said"><small>{change?'今の原則':'統合する原則'}</small><b>{old.name}</b></div>{/if}
  {#if said.length}<div class="said"><small>{change?'追加後の指摘':'元になった指摘'}　{said.length}件</small>{#each said.slice(-3) as t}<q>{t}</q>{/each}</div>{/if}
  {#if app.ready}<div class="two"><button class="main" data-hold={!!app.sending||undefined} onclick={e=>principle(next.id,'add',e)}>{change?'原則を変更':old?'原則を統合':'原則に追加'}</button><button data-hold={!!app.sending||undefined} onclick={e=>principle(next.id,'decline',e)}>{change?'変更しない':old?'統合しない':'追加しない'}</button></div>{:else}<p>Claudeとの会話で「{change?'原則の変更案':old?'原則の統合案':'原則の追加案'}を採用します」と送信してください。</p>{/if}
  {#if app.problem}<p class="problem" role="alert">{app.problem}</p>{/if}</section>{/if}
 <svg class="land" viewBox="0 0 360 44" preserveAspectRatio="none" aria-hidden="true"><path d="M0 20Q80-2 180 14T360 6V44H0Z" fill="var(--sand)"/><path d="M0 34Q90 18 190 28T360 20V44H0Z" fill="var(--hill)"/></svg>
</div>
{#each bands as g,i (g.name)}<section class="band b{i%4}"><h3>{g.name}{#if g.means}<small>{g.means}</small>{/if}</h3>
 <ol>{#each g.list as p (p.id)}<Principle no={order.indexOf(p)+1} title={p.name} {...says(p)}>{#snippet picture()}<OwnPicture svg={p.pic}/>{/snippet}{#snippet after()}{#if !p.added}{#if p.with}<p class="was">今の原則：{active.find(a=>a.id===p.with)?.name}</p>{/if}<div class="new"><em>{p.with?'変更案':'案'}</em>{#if app.ready}<button data-hold={!!app.sending||undefined} onclick={e=>principle(p.id,'decline',e)}>{p.with?'変更しない':'追加しない'}</button>{/if}</div>{:else}<Again e={app.v.effects[p.id]} asked={!!next}/>{/if}{/snippet}</Principle>{/each}</ol></section>{/each}</div>{/if}
<style>
 .own{display:flex;flex-direction:column;min-height:100%}
 .top{background:var(--cream);padding:14px 14px 0}.top span{display:inline-block}
 .lead{display:flex;align-items:center;gap:16px;--dino:72px}.lead p{position:relative;flex:1;margin:0;padding:11px 14px;border-radius:16px;background:var(--white);box-shadow:0 0 0 2px var(--line);font-size:var(--size-text);line-height:1.55;font-weight:700}.lead p:after{content:'';position:absolute;left:100%;top:50%;margin-top:-7px;border:7px solid transparent;border-left:11px solid var(--white);border-right:0}
 .add{margin:12px 0 0;padding:14px 16px 16px;border:2px solid var(--notice);border-radius:16px;background:var(--white)}
 em{display:inline-block;padding:1px 9px;border-radius:9px;background:var(--notice);color:var(--white);font:700 var(--size-note)/1.7 sans-serif}
 .im{height:100px;display:grid;place-items:center;margin-bottom:8px}.im :global(img),.im :global(svg){display:block;height:100px;width:auto;max-width:100%}
 h4{margin:0;font-size:var(--size-title);line-height:1.45;font-weight:800;color:var(--main);word-break:auto-phrase}.add p{margin:8px 0 0;font-size:var(--size-body);line-height:1.7;word-break:auto-phrase}.add .problem{color:var(--cloth)}
 .said{display:grid;gap:6px;margin-top:12px}.said small{color:var(--sub);font-size:var(--size-small);font-weight:700}.said b{font-size:var(--size-body)}q{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:3;line-clamp:3;overflow:hidden;padding:0 12px;border:solid var(--active);border-width:7px 0;border-radius:12px;background:var(--active);font-size:var(--size-text);line-height:1.5;quotes:"「" "」";word-break:auto-phrase}
 .two{display:grid;grid-template-columns:1fr 1fr;gap:8px;margin-top:14px}.two button{font:inherit;font-size:var(--size-body);font-weight:700;min-height:48px;padding:4px;border:1px solid var(--outline);border-radius:14px;background:var(--white);color:var(--main);cursor:pointer}.two .main{border-color:var(--main);background:var(--main);color:var(--white)}button:focus-visible{outline:2px solid var(--focus);outline-offset:2px}
 .land{display:block;width:calc(100% + 28px);height:44px;margin:0 -14px -1px}
 .all{display:block;width:100%;min-height:50px;margin-top:14px;border:0;border-radius:14px;background:var(--main);color:var(--white);font:inherit;font-size:var(--size-body);font-weight:700;cursor:pointer}.tell{margin:12px 0 0;font-size:var(--size-text);line-height:1.6}.new{display:flex;align-items:center;justify-content:space-between;margin-top:10px}.new button{min-height:44px;padding:4px 14px;border:1px solid var(--outline);border-radius:12px;background:var(--white);color:var(--main);font:inherit;font-size:var(--size-text);font-weight:700;cursor:pointer}
 .band:last-child{flex:1}.b1{background:var(--cream)!important}.b2{background:var(--mint-deep)!important}.b3{background:var(--rose)!important}
 .band{padding:24px 14px calc(28px + env(safe-area-inset-bottom));background:var(--hill)}h3{margin:0;font-size:var(--size-top);line-height:1.35;font-weight:800;color:var(--mascot-ink)}h3 small{display:block;font-size:var(--size-text);font-weight:500}
 ol{list-style:none;margin:12px 0 0;padding:0;display:grid;gap:12px}
 .was{margin:12px 0 0;font-size:var(--size-text);line-height:1.55;color:var(--sub);word-break:auto-phrase}
</style>
