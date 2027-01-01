<script lang="ts">
 // Who stands for one line of a list: the one of the six who takes it, and a tick once it is finished. What was merged or withdrawn has the sign of its status (`over`).
 // `id` finds who takes an item at work by itself; a whole backlog has the one who speaks for it.
 import {fig} from './band'
 import StatusIcon from './StatusIcon.svelte'
 import {app} from './state.svelte'
 import type {Member} from './session'
 let {id='',who,you=false,over=''}:{id?:string;who?:Member;you?:boolean;over?:string}=$props()
 const work=$derived(app.works.find(w=>w.id===id)), m=$derived<Member|undefined>(who??(id==='product'?'jam':id==='harness'?'tune':work?.who))
</script>
{#if m}{@html fig(m,you||work&&(work.state==='play'||work.state==='you')?'hold':'watch')}{:else if over}<StatusIcon name={over}/>{:else}<svg class="ok" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="11" fill="var(--main)"/><path d="M7 12.500l3.500 3.500 6.500-7" fill="none" stroke="var(--white)" stroke-width="2.600" stroke-linecap="round" stroke-linejoin="round"/></svg>{/if}
