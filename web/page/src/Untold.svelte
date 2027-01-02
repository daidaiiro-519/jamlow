<script lang="ts">
 // That nobody has confirmed what a picture says: the person then looks at it with more care.
 import type {Blind} from './format-change'
 let {list}:{list:(Blind|undefined)[]}=$props()
 const undone=$derived(list.find(b=>b?.undone)), other=$derived(list.filter(b=>b?.bad&&b.again))
</script>
{#if undone}<p class="untold"><b>絵の照合は未実施</b>{undone.undone}</p>{/if}
{#each other as b}<p class="untold"><b>絵は未確認</b>{b!.of?`「${b!.of}」：`:''}{b!.bad}</p>{/each}
<style>p{margin:8px 0 0;border-radius:14px;padding:8px 13px;background:var(--rose);font-size:var(--size-text);line-height:1.55;color:var(--ink)}b{color:var(--notice-ink);margin-right:10px}</style>
