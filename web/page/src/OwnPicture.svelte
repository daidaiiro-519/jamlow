<script lang="ts">
 // The picture of a product's own principle. It comes from the data, so it is shown as an image: nothing in it can run, and the colours of the page are given to it.
 import {css} from './tokens'
 import Art from './Art.svelte'
 let {svg}:{svg?:string}=$props()
 const src=$derived(svg&&'data:image/svg+xml,'+encodeURIComponent(svg.replace(/^<svg(?![^>]*xmlns=)/,'<svg xmlns="http://www.w3.org/2000/svg"').replace(/^<svg[^>]*>/,m=>`${m}<style>${css}</style>`)))
</script>
{#if src}<img {src} alt=""/>{:else}<Art kind={1}/>{/if}
