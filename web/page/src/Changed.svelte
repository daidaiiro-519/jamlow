<script lang="ts">
 // What the item changed, before and after: the first thing under its name once it is built. Without the two sides, the parts of the product it changed. `.inside` is the name a condition uses for its place.
 import Diff from './Diff.svelte'
 import Map from './Map.svelte'
 import type {Structure,Inside} from './structure'
 let {s,inside,shots}:{s?:Structure;inside:Inside;shots?:{[name:string]:string}}=$props()
</script>
{#if inside.diff||s}<section class="inside changed"><h2>変わる点</h2>{#if inside.diff}<Diff diff={inside.diff} {shots}/>{:else if s}<Map {s} hot={inside.parts}/>{/if}</section>{/if}
<style>
 .changed{margin:0 0 12px;scroll-margin-top:66px;border:1px solid var(--line);border-radius:20px;background:var(--white);padding:12px 14px 14px}h2{margin:0 0 11px;font-size:var(--size-head);color:var(--ink)}.changed :global(.map){margin:0 -9px}
</style>
