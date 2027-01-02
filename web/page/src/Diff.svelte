<script lang="ts">
 // What one item changed: how it was and how it is now, one under the other, each as a sentence and, where there is one, the real screen or result.
 import View from './View.svelte'
 import type {Diff} from './structure'
 let {diff,shots,told=true}:{told?:boolean;diff:Diff;shots?:{[name:string]:string}}=$props()
</script>
{#snippet way(title:string,w:Diff['was'],now:boolean)}<div class="way" class:now data-way={now?'now':'was'}><p><b>{title}</b>{#if told}<span>{w.says}</span>{/if}</p>{#if w.view}<View v={w.view} {shots}/>{/if}</div>{/snippet}
<div class="diff">{@render way('変更前',diff.was,false)}{@render way('変更後',diff.now,true)}</div>
<style>
 .diff{margin:0 -9px;border-radius:16px;overflow:hidden}
 .way{padding:10px 10px 14px;background:var(--tint)}.way.now{padding-bottom:26px;background:radial-gradient(120% 34px at 40% 100%,var(--hill) 98%,transparent) no-repeat,linear-gradient(var(--cream) 55%,var(--sand))}
 p{display:flex;align-items:center;gap:9px;margin:0 0 9px;font-size:var(--size-text);line-height:1.4;color:var(--ink)}p b{flex:none;padding:2px 10px;border-radius:12px;background:var(--gray);color:var(--white)!important;font-size:var(--size-note)}.now p b{background:var(--notice)}.now p span{font-weight:700}
</style>
