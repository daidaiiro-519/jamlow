<script lang="ts">
 // The character of Jamlow. What it holds and how it moves says which work is going on: 0 talking over plans, 1 building, 2 checking, 3 waiting for the person, 4 done.
 // It stands still where the device asks for less motion, and where it is one of many (`still`).
 import {fig} from './dino'
 import {moving} from './moves'
 // `head` shows the head alone, for a button too small for the whole figure.
 let {s,still=false,head=false}:{s:number;still?:boolean;head?:boolean}=$props()
 moving()
</script>
<span class="dino" class:still={still||head} class:head data-work={s} aria-hidden="true">{@html head?fig(3,0).replace(/viewBox="[^"]*"/,'viewBox="17 -2 98 82"'):fig(s)}</span>
<style>.dino{display:block;flex:none;width:var(--dino,72px)}.head{width:var(--head,36px);border-radius:10px;overflow:hidden}.head :global(.dn){overflow:hidden}</style>
