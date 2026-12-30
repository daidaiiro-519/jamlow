<script lang="ts">
 // The principles in their four groups, each with its picture. Choosing a word leaves only those that belong to it.
  import {all,tagsOf,about} from './principles'
 import Dino from './Dino.svelte'
 import Principle from './Principle.svelte'
 import {thing} from './word-art'
 import {phrases} from './phrases'
 import {moving} from './moves'
 moving()
 let word=$state('')
 let groups=$derived(all.groups.map((g,i)=>({...g,i,list:g.list.filter(p=>about(p.words,word))})).filter(g=>g.list.length))
 let count=$derived(groups.reduce((n,g)=>n+g.list.length,0))
</script>
<div class="pick"><div class="lead"><p id="pick-word">{#each phrases('言葉を押すと、関係する原則だけを表示します') as t}<span>{t}</span>{/each}</p><Dino s={0}/></div>
 <div class="words" role="group" aria-labelledby="pick-word">{#each all.words as w}<button aria-pressed={word===w.id} onclick={()=>word=word===w.id?'':w.id}><i>{@html thing(w.id)}</i><b>{w.name}</b><small>{#each phrases(w.means) as t}<span>{t}</span>{/each}</small></button>{/each}</div>
 {#if word}<div class="chosen"><strong aria-live="polite">{all.words.find(w=>w.id===word)?.name}に関係する原則：{count}件</strong><button onclick={()=>word=''}>すべて表示</button></div>{/if}
 <svg class="land l{groups[0]?.i??0}" viewBox="0 0 360 44" preserveAspectRatio="none" aria-hidden="true"><path d="M0 20Q80-2 180 14T360 6V44H0Z" fill="var(--sand)"/><path class="near" d="M0 34Q90 18 190 28T360 20V44H0Z"/></svg>
</div>
{#each groups as g (g.name)}<section class="band b{g.i}"><h3>{g.name}<small>{g.means}</small></h3>
 <ol>{#each g.list as p (p.no)}<Principle no={p.no} title={p.title} text={p.text}>{#snippet picture()}{@html p.picture}{/snippet}{#snippet after()}<div class="tags">{#each tagsOf(p.words) as t}<em>{t}</em>{/each}</div>{/snippet}</Principle>{/each}</ol>
</section>{/each}
<style>
 button{font:inherit;color:inherit;cursor:pointer}button:focus-visible{outline:2px solid var(--focus);outline-offset:2px}
 .pick{background:var(--cream);padding:14px 14px 0}.pick span{display:inline-block}
 .lead{display:flex;align-items:center;gap:16px;margin-bottom:8px;--dino:72px}.lead p{position:relative;flex:1;margin:0;padding:11px 14px;border-radius:16px;background:var(--white);box-shadow:0 0 0 2px var(--line);font-size:var(--size-text);line-height:1.55;font-weight:700}.lead p:after{content:'';position:absolute;left:100%;top:50%;margin-top:-7px;border:7px solid transparent;border-left:11px solid var(--white);border-right:0}
 .words{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px}.words button{display:flex;flex-direction:column;border:2px solid var(--outline);border-radius:16px;background:var(--white);padding:0 0 8px;overflow:hidden;line-height:1.35}
 .words i{display:block;width:100%;background:linear-gradient(var(--active) 78%,var(--hill) 78%)}.words i :global(svg){display:block;width:100%;max-width:150px;margin:auto}.words b{margin-top:5px;font-size:var(--size-title);font-weight:800;color:var(--main)}.words small{padding:0 4px;font-size:var(--size-small);text-wrap:balance}.words b,.words small{align-self:center;text-align:center}
 .words [aria-pressed=true]{background:var(--main);border-color:var(--main);color:var(--white)}.words [aria-pressed=true] b{color:var(--white)}.words [aria-pressed=true] i{background:linear-gradient(var(--cream) 78%,var(--sand) 78%)}
 /* Only the chosen word moves. */
 @media(prefers-reduced-motion:no-preference){.words [aria-pressed=true]{& :global(.wa){animation:wa-up .6s ease-in-out infinite}& :global(.fade){animation-name:wa-fade;animation-duration:1.6s}& :global(.turn){animation:wa-turn 2.4s linear infinite}& :global(.beat){animation-name:wa-beat}& :global(.needle){transform-origin:60px 45px;animation-name:wa-needle;animation-duration:1.8s}}}
 @keyframes -global-wa-up{50%{transform:translateY(-4px)}}@keyframes -global-wa-fade{50%{transform:translateY(8px)}}@keyframes -global-wa-turn{to{transform:rotate(360deg)}}@keyframes -global-wa-beat{50%{opacity:.25}}@keyframes -global-wa-needle{0%,100%{transform:rotate(-32deg)}60%,80%{transform:none}}
 .land{display:block;width:calc(100% + 28px);height:44px;margin:0 -14px -1px}.near{fill:var(--hill)}.l1 .near{fill:var(--cream)}.l2 .near{fill:var(--mint-deep)}.l3 .near{fill:var(--rose)}
 .chosen{display:flex;align-items:center;justify-content:space-between;gap:12px;margin-top:12px;font-size:var(--size-body)}.chosen button{flex:none;border:1px solid var(--outline);border-radius:10px;background:var(--white);min-height:44px;padding:4px 14px;font-weight:700;font-size:var(--size-text)}
 .band{padding:24px 14px 28px}.b0{background:var(--hill)}.b1{background:var(--cream)}.b2{background:var(--mint-deep)}.b3{background:var(--rose)}
 h3{margin:0 0 12px;font-size:var(--size-top);line-height:1.35;font-weight:800;color:var(--mascot-ink)}h3 small{display:block;font-size:var(--size-text);font-weight:500}
 ol{list-style:none;margin:0;padding:0;display:grid;gap:12px}
 .tags{display:flex;flex-wrap:wrap;gap:6px;margin-top:10px}em{font-style:normal;font-weight:700;font-size:var(--size-small);border-radius:6px;padding:2px 9px;background:var(--sky);color:var(--sky-ink)}
</style>
