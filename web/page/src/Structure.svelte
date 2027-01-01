<script lang="ts">
 // The product from the inside. One way of seeing it: press a part, and its arrows light up while everything about it stands right below.
 import Map from './Map.svelte'
 import Things from './Things.svelte'
 import With from './With.svelte'
 import Seg from './Seg.svelte'
 import Stack,{type Guard} from './Stack.svelte'
 import Roles from './Roles.svelte'
 import {flat,differs,type Made,type Structure} from './structure'
 // `guard` is the daily check for vulnerabilities, shown with the technologies.
 // `go` opens a part that is itself a screen.
 // `hot` are the parts that a condition is about, with `made`, everything of that kind (`title`), shown until a part is pressed.
 let {s,go,hot,made,title='',guard}:{guard?:Guard;s:Structure;go?:(id:string)=>void;hot?:string[];made?:Made[];title?:string}=$props()
 let view=$state(0), part=$state(''), gaps=$derived(differs(s)), p=$derived(s.parts.find(p=>p.id===part)??(hot?undefined:s.parts.find(p=>!p.person)))
</script>
<section class="struct">{#if s.roles?.length}<Seg name="views" label="構成の表示の切り替え" items={['構成図','役割']} at={view} turn={i=>view=i}/>{:else if s.stack?.length&&s.patterns?.length}<Seg name="views" label="構成の表示の切り替え" items={['アーキテクチャ','技術スタック','デザインパターン']} at={view} turn={i=>view=i}/>{/if}
 {#if s.roles&&view===1}<Roles list={s.roles}/>{:else if view===1}<Stack label="技術スタック" groups={s.stack!} {guard}/>{:else if view===2}<Stack label="デザインパターン" groups={[{list:s.patterns!}]}/>{:else}{#if s.style}<p class="style">{s.style}</p>{/if}<Map {s} hot={p?undefined:hot} press={id=>part=hot&&part===id?'':id} now={p?.id??''}/>
 {#if gaps.length}<div class="gaps"><b>使用中のプラグインと{gaps.length}件の不一致</b><ul>{#each gaps as g}<li>{g}</li>{/each}</ul></div>{/if}
 {#if !p}<div class="about"><Things {title} list={made??[]}/></div>{:else}{#key p.id}<div class="about"><h3>{flat(p.name)}</h3>{#if p.role}<p>{p.role}</p>{/if}{#if go&&p.open==='harness'}<button class="see" onclick={()=>go!('harness')}>ハーネスの構成を開く</button>{:else}<With title="連携" list={p.how??[]}/><Things title="成果物" list={p.made??[]} boards/><Things title="技術" list={p.tech??[]}/>{#if go&&p.open!==undefined}<button class="see" onclick={()=>go!(p.open!)}>この画面を開く</button>{/if}{/if}</div>{/key}{/if}{/if}</section>
<style>
 .gaps{margin-top:10px;padding:10px 14px;border-radius:14px;background:var(--cream);font-size:var(--size-text);line-height:1.55;color:var(--ink)}.gaps b{color:var(--notice-ink)}.gaps ul{margin:3px 0 0;padding-left:18px}.gaps li{overflow-wrap:anywhere}
 .struct :global(.views){margin:2px -4px 10px;grid-auto-columns:auto}.struct :global(.views button){font-size:var(--size-small);white-space:nowrap;padding:4px 0}@media(max-width:350px){.struct :global(.views button){font-size:var(--size-note);letter-spacing:-.05em;line-height:1.2;white-space:normal;word-break:auto-phrase;overflow-wrap:anywhere}}p.style{margin:0 0 8px;font-weight:700;color:var(--ink)}
 .struct{margin:4px 0 10px;scroll-margin-top:72px}.struct :global(.map){margin:0 -9px}.about{margin-top:12px;scroll-margin-top:66px}h3{margin:0;font-size:var(--size-title);color:var(--ink)}p{margin:2px 0 0;font-size:var(--size-text);line-height:1.55;color:var(--sub)}
 .see{width:100%;min-height:46px;margin:12px 0 6px;border-radius:14px!important;font-size:var(--size-text)!important}
</style>
