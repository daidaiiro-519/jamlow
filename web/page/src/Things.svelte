<script lang="ts">
 // What exists, as pictures with their names. Pressing one shows what it is, what is inside it, and where it is kept; one is open at a time.
 import Art from './Art.svelte'
 import DataModel from './DataModel.svelte'
 import type {Made} from './structure'
 let {title,list,boards=false}:{title:string;list:Made[];boards?:boolean}=$props()
 let open=$state(''), r=$derived(list.find(r=>r.name===open))
 const web=(u?:string)=>u&&/^https:\/\//.test(u)?u:undefined
</script>
{#if list.length}<h4>{title}</h4><div class="things" class:boards={boards&&list.some(r=>r.art)} class:drawn={list.some(r=>r.art)}>{#each list as r (r.name)}{#if r.note||r.rows?.length||r.data?.kinds.length||web(r.url)}<button aria-expanded={open===r.name} onclick={()=>open=open===r.name?'':r.name}>{#if r.art}<Art kind={r.art}/>{/if}<b>{r.name}</b></button>{:else}<span>{r.name}</span>{/if}{/each}</div>
 {#if r?.data?.kinds.length}<DataModel m={r.data}/>{:else if r}<div class="held">{#if r.note}<p>{r.note}</p>{/if}{#if r.rows?.length}<dl>{#each r.rows as i}<div><dt>{i.name}</dt>{#if i.note}<dd>{i.note}</dd>{/if}</div>{/each}</dl>{/if}{#if web(r.url)}<a href={r.url} target="_blank" rel="noopener">GitHubで開く</a>{/if}</div>{/if}{/if}
<style>
 h4{margin:14px 0 6px;font-size:var(--size-small);color:var(--main)}.things{display:flex;flex-wrap:wrap;gap:8px}.drawn{display:grid;grid-template-columns:repeat(3,1fr)}
 button{min-height:44px;min-width:0;padding:6px 14px!important;border:1px solid var(--outline)!important;border-radius:22px!important;background:var(--white);color:var(--ink)}.drawn button{display:grid;align-content:start;justify-items:center;gap:6px;padding:9px 4px 8px!important;border-radius:16px!important}.drawn :global(svg){width:46px}
 b{font-size:var(--size-small);line-height:1.4;color:var(--ink)!important;overflow-wrap:anywhere;max-width:100%}button[aria-expanded=true]{border-color:var(--main)!important;background:var(--active);box-shadow:inset 0 0 0 1px var(--main)}span{font-size:var(--size-text);color:var(--sub)}
 .held{margin-top:8px;padding:10px 13px;border-radius:14px;background:var(--tint)}p{margin:0;font-size:var(--size-text);font-weight:700;line-height:1.5;color:var(--ink)}dl{margin:4px 0 0}dl div{display:grid;grid-template-columns:minmax(0,9.5em) 1fr;gap:10px;padding:4px 0;font-size:var(--size-text);line-height:1.5}dt{font-weight:700;overflow-wrap:anywhere}dt:only-child{grid-column:1/3;font-weight:400}dd{margin:0;color:var(--sub)}
 a{display:flex;align-items:center;justify-content:center;min-height:44px;margin-top:9px;border:1px solid var(--outline);border-radius:14px;background:var(--white);color:var(--main);font-size:var(--size-text);font-weight:700;text-decoration:none}a:focus-visible{outline:2px solid var(--focus);outline-offset:1px}
 .boards{position:relative;gap:0 6px;margin:0;padding:12px 10px 0;border-radius:16px;background:radial-gradient(120% 34px at 30% 100%,var(--hill) 98%,transparent),radial-gradient(130% 52px at 75% 100%,var(--sand) 98%,transparent),var(--cream)}.boards button{position:relative;min-height:86px;margin-bottom:20px;border:3px solid var(--main)!important;border-radius:14px!important}
 .boards button::after{content:'';position:absolute;left:50%;top:calc(100% + 3px);width:8px;height:18px;margin-left:-4px;background:var(--wood)}.boards button[aria-expanded=true]{border-color:var(--notice)!important;background:var(--cream);box-shadow:none}
</style>
