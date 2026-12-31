<script lang="ts">
 // The wish Claude is working on, in the words of the person, inside the one card that says how far the work is.
 let {said,more=0}:{said:string;more?:number}=$props()
</script>
<div class="wished"><small>要望</small><span>{said}</span>{#if more}<small class="more">ほか{more}件</small>{/if}</div>
<style>
 .wished{padding:9px 13px;border-radius:13px;background:var(--white);color:var(--ink);line-height:1.55}small{display:block;font-size:var(--size-small);font-weight:700;color:var(--sub)}.more{font-weight:400}
 span{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2;line-clamp:2;overflow:hidden;font-size:var(--size-text)}
</style>
