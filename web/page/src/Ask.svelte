<script lang="ts">
 import Dino from './Dino.svelte'
 import {talkTo} from './go.svelte'
 import {app} from './state.svelte'
</script>
<button class="dinob" aria-label={`要望を追加${app.heard?'（新しい返信あり）':''}`} onclick={()=>talkTo(app.place)}><Dino s={0} head/>{#if app.heard}<i></i>{/if}</button>

<style common>
 .dinob{position:relative;background:var(--white)!important;border:1px solid var(--outline)!important;width:52px;height:52px;padding:0!important;border-radius:50%!important;display:grid;place-content:center;flex:none;box-sizing:border-box;margin:0}
 .dinob i{position:absolute;right:1px;top:1px;width:11px;height:11px;border-radius:50%;background:var(--cloth);box-shadow:0 0 0 2px var(--white)}
</style>
