<script lang="ts">
 // The person's own reason. Ready-made lines and words from the chat only fill the box; nothing is kept until the person confirms.
 let {text=$bindable(''),starts=[],label='採用理由',hint='後から追加や編集もできます',place='採用理由を入力',bare=false}:{text?:string;starts?:string[];label?:string;hint?:string;place?:string;bare?:boolean}=$props()
</script>
<div class="why">{#if !bare}<b>{label}{#if hint}<small>{hint}</small>{/if}</b>{/if}
 {#each starts as x}<button aria-pressed={text===x} onclick={()=>text=text===x?'':x}>{x}</button>{/each}
 <textarea bind:value={text} rows="2" maxlength="300" placeholder={place} aria-label={label}></textarea></div>
<style>
 .why{display:grid;gap:7px}b{color:var(--ink)!important;font-size:var(--size-body)}small{display:block;font-weight:400;font-size:var(--size-small);color:var(--sub)}
 button{text-align:left;font-size:var(--size-text);min-height:44px;border-radius:14px;padding:8px 14px}
 textarea{font:inherit;font-size:var(--size-head);width:100%;box-sizing:border-box;border:1px solid var(--line);border-radius:14px;padding:10px 13px;resize:vertical}
</style>
