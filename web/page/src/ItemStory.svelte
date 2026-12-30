<script lang="ts">
 import Story from './Story.svelte'
 import {go} from './go.svelte'
 import {fix} from './act.svelte'
 import {app} from './state.svelte'
</script>
<Story e={app.it!.e} id={app.open} wishes={app.wishes} sibs={app.beside} took={(app.it!.e?.took??[]).map(t=>({title:app.v.titleOf(t.id)??'',what:t.what}))} log={app.fixed?app.v.logOf(app.open):[]} built={app.it!.stage==='check'?app.it!.st?.doneAt??0:0} ready={app.ready} sending={app.sending==='fix'} ask={app.fixed||app.ended?undefined:fix} {go}/>

<style common>
</style>
