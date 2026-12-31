<script lang="ts">
 // An amount as a bar with a mark at the usual one. Without an amount it says what the mark means.
 let {n,usual,most=1,over=false}:{n?:number;usual?:number;most?:number;over?:boolean}=$props()
</script>
{#if n===undefined}<p><u></u>いつもの量</p>{:else}<span class="level"><i class:over style:width={`${Math.min(100,n/most*100)}%`}></i>{#if usual}<u style:left={`${Math.min(99,usual/most*100)}%`}></u>{/if}</span>{/if}
<style>
 .level{position:relative;display:block;height:14px;margin:6px 0;border-radius:7px;background:var(--canvas)}i{display:block;height:100%;border-radius:7px;background:var(--mascot)}.over{background:var(--notice)}
 u{position:absolute;top:-4px;bottom:-4px;width:3px;margin-left:-1px;border-radius:2px;background:var(--ink)}
 p{display:flex;align-items:center;gap:8px;margin:10px 0 0;font-size:var(--size-small);line-height:1.6;color:var(--sub)}p u{position:static;height:16px;margin:0}
</style>
