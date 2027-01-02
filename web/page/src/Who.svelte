<script lang="ts">
 // Who stands for one line of a list: the one of the six who takes it, and a tick once it is finished. Whatever else nobody takes (merged, withdrawn, void) has the sign of its status, never the tick: `over`, or the status of the item itself.
 // `id` finds who takes an item at work by itself; a whole backlog has the one who speaks for it.
 import {fig} from './band'
 import StatusIcon from './StatusIcon.svelte'
 import {app} from './state.svelte'
 import {stageOf} from './query'
 import type {Member} from './session'
 let {id='',who,you=false,over=''}:{id?:string;who?:Member;you?:boolean;over?:string}=$props()
 const work=$derived(app.works.find(w=>w.id===id)), m=$derived<Member|undefined>(who??(id==='product'?'jam':id==='harness'?'tune':work?.who))
 const item=$derived(app.v.list.find(i=>i.id===id)), sign=$derived(over||(item&&item.stage!=='done'?stageOf(item):''))
</script>
{#if m}{@html fig(m,you||work&&(work.act==='play'||work.act==='hold'&&!work.begin||work.act==='you')?'hold':'watch')}{:else if sign}<StatusIcon name={sign}/>{:else}<svg class="ok" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="11" fill="var(--main)"/><path d="M7 12.500l3.500 3.500 6.500-7" fill="none" stroke="var(--white)" stroke-width="2.600" stroke-linecap="round" stroke-linejoin="round"/></svg>{/if}
