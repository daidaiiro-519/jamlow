<script lang="ts">
 // One principle: its picture, its place in the list, what it says. Those of Jamlow and those of the product look the same.
 import type {Snippet} from 'svelte'
 import Points from './Points.svelte'
 import type {Says} from './principles'
 let {no,title,text,points,picture,after}:{no:number;title:string;text:string[];points?:Says;picture:Snippet;after?:Snippet}=$props()
</script>
<li><div class="im" aria-hidden="true">{@render picture()}</div><h4><i>{no}</i><span>{title}</span></h4>{#each text as t}<p>{t}</p>{/each}{#if points}<Points {points}/>{/if}{@render after?.()}</li>
<style>
 li{background:var(--white);border-radius:16px;padding:14px 16px 16px}
 .im{height:100px;display:grid;place-items:center;margin-bottom:8px}.im :global(svg),.im :global(img){display:block;height:100px;width:auto;max-width:100%}
 h4{margin:0;display:flex;gap:10px;font-size:var(--size-title);line-height:1.45;font-weight:800;color:var(--main)}h4 i{flex:none;width:28px;height:28px;border-radius:50%;background:var(--cream);text-align:center;font:700 var(--size-text)/28px sans-serif}h4 span{padding-top:1px;word-break:auto-phrase}
 p{margin:8px 0 0;font-size:var(--size-body);line-height:1.7;word-break:auto-phrase}
</style>
