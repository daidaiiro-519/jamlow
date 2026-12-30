<script lang="ts">
 // What the work changes, in one picture before and one after. There is nothing to press here: a wish about it is told in the conversation.
 import Sides from './Sides.svelte'
 import type {Scope,Change} from './format'
 let {s,c}:{s:Scope;c:Change}=$props()
</script>
<section class="scope"><h2>変更する範囲</h2><Sides {c} names={s.change}/></section>
<style>
 .scope{margin:0 0 12px;padding:12px;border:1px solid var(--line);border-radius:20px;background:var(--white)}h2{margin:0 2px 9px;font-size:var(--size-head);color:var(--ink)}
</style>
