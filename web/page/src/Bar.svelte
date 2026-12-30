<script lang="ts">
 import Book from './Book.svelte'
 // The bar at the top of every screen but home: the way back, and what opens from everywhere.
 let {to,back}:{to:string;back:()=>void}=$props()
</script>
<div class="bar"><button class="back" onclick={back}>← {to}に戻る</button><span class="right"><Book/></span></div>

<style common>
 .right{display:flex;align-items:center;gap:12px}
 .bar{margin:0 calc(-1*var(--side));padding:0 var(--side);display:flex;flex-wrap:wrap;justify-content:space-between;align-items:center;position:sticky;top:0;z-index:5;background:var(--white);border-bottom:1px solid var(--line)}
 .back{border:0!important;background:none;color:var(--main);padding:6px 0!important;min-height:44px}
</style>
