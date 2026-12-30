<script lang="ts">
 // What was made, as signboards on the hills. Pressing one shows what it is, what is inside it, and where it is kept; one is open at a time.
 import Art from './Art.svelte'
 import DataModel from './DataModel.svelte'
 import type {Made} from './structure'
 let {made,tech}:{made:Made[];tech:Made[]}=$props()
 let open=$state(''), r=$derived([...made,...tech].find(r=>r.name===open)), of=$derived(r&&tech.includes(r)?'tech':'made')
 const web=(u?:string)=>u&&/^https:\/\//.test(u)?u:undefined,more=(r:Made)=>!!(r.note||r.rows?.length||r.data?.kinds.length||web(r.url))
</script>
{#snippet held(r:Made)}{#if r.data?.kinds.length}<div class="held"><DataModel m={r.data}/></div>{:else}<div class="held">{#if r.note}<p>{r.note}</p>{/if}{#if r.rows?.length}<dl>{#each r.rows as i}<div><dt>{i.name}</dt>{#if i.note}<dd>{i.note}</dd>{/if}</div>{/each}</dl>{/if}{#if web(r.url)}<a href={r.url} target="_blank" rel="noopener">GitHubで開く</a>{/if}</div>{/if}{/snippet}
<section class="yard"><svg class="land" viewBox="0 0 360 60" preserveAspectRatio="none" aria-hidden="true"><path d="M0 24Q80 0 180 18T360 8V60H0Z" fill="var(--sand)"/><path d="M0 42Q90 24 190 36T360 28V60H0Z" fill="var(--hill)"/></svg>
 <h4>成果物</h4><div class="boards">{#each made as m (m.name)}{#if more(m)}<button aria-expanded={open===m.name} onclick={()=>open=open===m.name?'':m.name}>{#if m.art}<Art kind={m.art}/>{/if}<b>{m.name}</b></button>{:else}<span><b>{m.name}</b></span>{/if}{/each}</div>
 {#if r&&of==='made'}{@render held(r)}{/if}
 <h4>追加した技術</h4>{#if tech.length}<div class="pills">{#each tech as t (t.name)}{#if more(t)}<button aria-expanded={open===t.name} onclick={()=>open=open===t.name?'':t.name}><b>{t.name}</b></button>{:else}<span><b>{t.name}</b></span>{/if}{/each}</div>{:else}<p class="none">なし</p>{/if}
 {#if r&&of==='tech'}{@render held(r)}{/if}</section>
<style>
 .yard{position:relative;margin:12px -9px 0;padding:14px 10px 18px;border-radius:16px;background:linear-gradient(var(--sky) 101px,var(--hill) 101px);overflow:hidden}.land{position:absolute;left:0;top:44px;width:100%;height:60px}
 h4{position:relative;margin:0 4px 10px;font-size:var(--size-body);line-height:1.5;color:var(--mascot-ink)}h4:not(:first-of-type){margin-top:18px}
 .boards{position:relative;display:grid;grid-template-columns:repeat(3,1fr);gap:0 6px}.boards>*{position:relative;display:grid;align-content:start;justify-items:center;gap:6px;min-width:0;min-height:86px;margin-bottom:18px;padding:9px 2px 8px!important;border:3px solid var(--main)!important;border-radius:14px!important;background:var(--white);color:var(--ink)}
 .boards>*::after{content:'';position:absolute;left:50%;top:calc(100% + 3px);width:8px;height:16px;margin-left:-4px;border-radius:0 0 4px 4px;background:var(--wood)}.boards :global(svg){width:46px}b{font-size:var(--size-small);line-height:1.4;color:var(--ink)!important;word-break:auto-phrase;overflow-wrap:anywhere;max-width:100%;text-align:center}
 .boards [aria-expanded=true]{border-color:var(--notice)!important;background:var(--cream)}
 .pills{position:relative;display:flex;flex-wrap:wrap;gap:8px}.pills>*{display:flex;align-items:center;min-height:44px;padding:5px 15px!important;border:2px solid var(--main)!important;border-radius:22px!important;background:var(--white);box-sizing:border-box}.pills [aria-expanded=true]{border-color:var(--notice)!important;background:var(--cream)}
 .none{position:relative;margin:0 4px;font-size:var(--size-body);font-weight:700;color:var(--mascot-ink)}
 .held{position:relative;margin:2px 0 0;padding:12px 14px;border-radius:14px;background:var(--white)}.held p{margin:0;font-size:var(--size-text);font-weight:700;line-height:1.5;color:var(--ink)}dl{margin:4px 0 0}dl div{display:grid;grid-template-columns:minmax(0,9.5em) 1fr;gap:10px;padding:4px 0;font-size:var(--size-text);line-height:1.5}dt{font-weight:700;overflow-wrap:anywhere}dt:only-child{grid-column:1/3;font-weight:400}dd{margin:0;color:var(--sub)}
 a{display:flex;align-items:center;justify-content:center;min-height:44px;margin-top:9px;border:1px solid var(--outline);border-radius:14px;background:var(--white);color:var(--main);font-size:var(--size-text);font-weight:700;text-decoration:none}a:focus-visible,button:focus-visible{outline:2px solid var(--focus);outline-offset:1px}
</style>
