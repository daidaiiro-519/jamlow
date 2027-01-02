<script lang="ts">
 // What the item changes: the first thing under its name, before the adoption and after the work, under one title.
 // Where the two pictures don't fit beside each other, both sentences stand above them, so that what was and what is are in the first view.
 // The result itself says it best (`view`, or the scenes with what was measured), then the pictures the person adopted. Without either, only the two sentences: a drawing that says nothing about the change is not shown.
 import Contrast from './Contrast.svelte'
 import Diff from './Diff.svelte'
 import Sides from './Sides.svelte'
 import Untold from './Untold.svelte'
 import {app} from './state.svelte'
 import type {Inside} from './structure'
 import type {Scope} from './format'
 import type {Blind,Change} from './format-change'
 let {diff,c,s,shots,blind=[]}:{blind?:Blind[];diff?:Inside['diff'];c?:Change;s?:Scope;shots?:{[name:string]:string}}=$props()
 let seen=$derived(!!(diff?.was.view||diff?.now.view)), sides=$derived(c?.was&&c.now&&s?{was:c.was,now:c.now}:undefined)
 let scenes=$derived(seen?undefined:diff?.scenes??c?.scenes), build=$derived(diff?.build??c?.build)
 let first=$derived(!!diff&&(!!scenes||!app.wide&&(seen||!!sides)))
</script>
{#if diff||sides||scenes||build}<section class="inside changed"><h2>変更点</h2>{#if first}<div class="told"><p><b>変更前</b><span>{diff!.was.says}</span></p><p class="now"><b>変更後</b><span>{diff!.now.says}</span></p></div>{/if}{#if scenes}<Contrast {scenes} {build} real={!!diff?.scenes}/>{:else}{#if sides&&!seen}{#key sides.now+first}<Sides c={sides} names={s!.change} says={first||!diff?undefined:[diff.was.says,diff.now.says]}/>{/key}{:else if diff}<Diff {diff} {shots} told={!first}/>{/if}{#if build}<div class="build"><Contrast {build}/></div>{/if}{/if}<Untold list={diff?[]:blind}/></section>{:else}<Untold list={blind}/>{/if}
<style>
 .changed{margin:0 0 12px;scroll-margin-top:66px;border:1px solid var(--line);border-radius:20px;background:var(--white);padding:12px}h2{margin:0 2px 9px;font-size:var(--size-head);color:var(--ink)}.changed :global(.diff){margin:0}.told{display:grid;gap:8px;margin:0 2px 12px}p{display:flex;gap:9px;margin:0;font-size:var(--size-text);line-height:1.5;color:var(--ink)}b{flex:none;align-self:flex-start;padding:2px 10px;border-radius:12px;background:var(--gray);color:var(--white)!important;font-size:var(--size-note)}.now b{background:var(--notice)}.now span{font-weight:700}
 .build{margin-top:12px}
</style>
