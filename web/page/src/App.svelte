<script lang="ts">
 // The whole page. Where showing it fails, the person gets the reason and a way on instead of what is left of the screen.
 import Page from './Page.svelte'
 import {stuck} from './start'
</script>
<svelte:boundary onerror={stuck}>
 <Page/>
 {#snippet failed()}{/snippet}
</svelte:boundary>
