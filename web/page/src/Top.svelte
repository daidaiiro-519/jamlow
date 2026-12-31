<script lang="ts">
 // The head of a screen of tables or lists, on the hills like every other screen. `s` is what the character does there (Dino.svelte), `long` a text that needs its room on a narrow screen, `wrap` one that may need two lines.
 import Dino from './Dino.svelte'
 let {title='',sub,s=4,long=false,wrap=false}:{title?:string;sub:string;s?:number;long?:boolean;wrap?:boolean}=$props()
</script>
<header class="pasts" class:long class:wrap class:holds={s!==4}>{#if title}<h1>{title}</h1>{/if}<p>{sub}</p><svg viewBox="0 0 360 74" preserveAspectRatio="none" aria-hidden="true"><path d="M0 40Q80 18 180 34T360 24V74H0Z" fill="var(--sand)"/><path d="M0 56Q90 40 190 52T360 46V74H0Z" fill="var(--hill)"/></svg><Dino {s}/></header>
<style common>
 /* What the character holds stands out to its right. */
 .pasts.holds :global(.dino){right:calc(18px + var(--dino)*.2)}
 .wrap p{max-width:calc(100% - var(--dino)*1.3);word-break:auto-phrase}
 @media(max-width:359px){.long{--dino:58px}}
</style>
