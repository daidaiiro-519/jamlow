<script lang="ts">
 // What the person only looks up: one row with how much there is, opened by a press. What was not checked, or failed, is never folded.
 import type {Snippet} from 'svelte'
 import Art from './Art.svelte'
 import {counted,unchecked,type Inside} from './structure'
 import type {Principle} from './format'
 let {inside,principles=[],keep=[],children}:{inside:Inside;principles?:Principle[];keep?:string[];children:Snippet}=$props()
 let left=$derived(unchecked(inside,principles,keep))
</script>
{#if left.length}<section class="left" aria-label="未検証か失敗の確認"><h2>未検証か失敗<small>{left.length}件</small></h2><ul>{#each left as r}<li><b>{r.name}</b><span>{r.note}</span></li>{/each}</ul></section>{/if}
<details class="more"><summary><Art kind={9}/><span>変更の中身<small>{counted(inside,principles)}</small></span></summary>{@render children()}</details>
<style>
 .more{margin:14px 0;padding:0 14px;border:1px solid var(--line);border-radius:18px;background:var(--white)}.more[open]{padding-bottom:14px}.more>summary{display:flex;align-items:center;gap:11px;min-height:64px}.more>summary>:global(svg){width:44px;height:auto;flex:none}.more>summary span{flex:1;font-size:var(--size-body);font-weight:700;line-height:1.45;color:var(--ink)}.left{margin:14px 0 0;padding:11px 14px;border:2px solid var(--notice);border-radius:18px;background:var(--cream)}h2{margin:0 0 6px;font-size:var(--size-body);color:var(--notice-ink)}small{margin-left:8px;font-size:var(--size-small);font-weight:400}.more small{display:block;margin:0;color:var(--sub);word-break:auto-phrase}
 ul{list-style:none;margin:0;padding:0;display:grid;gap:8px}b{display:block;font-size:var(--size-text);line-height:1.5;color:var(--ink)!important}li span{display:block;font-size:var(--size-text);line-height:1.5;color:var(--sub)}
</style>
