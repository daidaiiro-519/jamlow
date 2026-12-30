<script lang="ts">
 import {restore} from './act.svelte'
 import {app} from './state.svelte'
 let {id,title=''}:{id:string;title?:string}=$props()
</script>
{#if app.ready}<button class="quiet undo" data-hold={!!app.sending||undefined} aria-label={title?`「${title}」を元に戻す`:undefined} onclick={e=>restore(id,e)}>元に戻す</button>{/if}

<style common>
</style>
