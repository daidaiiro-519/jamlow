<script module lang="ts">
 // The person, Claude, or a screen of the product. Feet on 0,0, about 50 wide and 50 high.
 import {who,face} from './Parts.svelte'
 export {figure}
</script>
{#snippet land()}<path d="M-13-17Q-6-24 2-18T13-20V-3H-13Z" fill="var(--sand)"/><path d="M-13-11Q-3-17 5-11T13-12V-3H-13Z" fill="var(--hill)"/>{/snippet}
<!-- a phone and what the screen shows -->
{#snippet phone(k:string)}<rect x="-17" y="-50" width="34" height="50" rx="7" fill="var(--area)"/><rect x="-13" y="-46" width="26" height="42" rx="4" fill="var(--blank)"/>
 {#if k==='home'}{@render land()}<rect x="-9" y="-42" width="18" height="4" rx="2" fill="var(--main)"/><g transform="translate(-3 -20) scale(.55)">{@render face(0)}</g><g transform="translate(6 -20) scale(.55)">{@render face(1)}</g><path d="M-9-33H9" stroke="var(--gold)" stroke-width="3" stroke-linecap="round"/>
 {:else if k==='compare'}<rect x="-11" y="-42" width="10" height="26" rx="3" fill="var(--mint)" stroke="var(--main)" stroke-width="2"/><rect x="2" y="-42" width="10" height="26" rx="3" fill="var(--peach)"/><rect x="-9" y="-12" width="18" height="5" rx="2.500" fill="var(--main)"/>
 {:else if k==='adopt'}<rect x="-10" y="-42" width="20" height="20" rx="4" fill="var(--peach)"/><path d="M-5-32l4 4 7-8" fill="none" stroke="var(--notice)" stroke-width="3.500" stroke-linecap="round" stroke-linejoin="round"/><rect x="-10" y="-15" width="20" height="7" rx="3.500" fill="var(--main)"/>
 {:else if k==='build'}<path d="M-5-38l-5 6 5 6M5-38l5 6-5 6" fill="none" stroke="var(--main)" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/><path d="M-9-14H9" stroke="var(--line)" stroke-width="5" stroke-linecap="round"/><path d="M-9-14H2" stroke="var(--notice)" stroke-width="5" stroke-linecap="round"/>
 {:else if k==='accept'}{#each [-38,-27,-16] as y}<circle cx="-7" cy={y} r="4" fill="var(--main)"/><path d={`M-9 ${y}l1.500 1.500 2.500-3`} fill="none" stroke="var(--white)" stroke-width="1.500"/><path d={`M1 ${y}H9`} stroke="var(--outline)" stroke-width="3" stroke-linecap="round"/>{/each}
 {:else if k==='wishes'}{#each [-38,-28,-18] as y,i}<rect x="-11" y={y-4} width="9" height="8" rx="2" fill={['var(--rose)','var(--mint)','var(--peach)'][i]}/><path d={`M2 ${y}H9`} stroke="var(--outline)" stroke-width="3" stroke-linecap="round"/>{/each}<path d="M-9-9H4" stroke="var(--main)" stroke-width="3.500" stroke-linecap="round"/>
 {:else if k==='item'}<path d="M-9-38H9" stroke="var(--main)" stroke-width="2.500"/>{#each [-9,0,9] as x}<circle cx={x} cy="-38" r="3.200" fill={x===9?'var(--white)':'var(--main)'} stroke={x===9?'var(--notice)':'var(--main)'} stroke-width="2"/>{/each}<rect x="-10" y="-30" width="20" height="13" rx="3" fill="var(--sky)"/><rect x="-10" y="-13" width="20" height="6" rx="3" fill="var(--main)"/>
 {:else if k==='goal'}{@render land()}<path d="M5-16V-38" stroke="var(--hair)" stroke-width="2.500" stroke-linecap="round"/><path d="M5-39l-13 5 13 5z" fill="var(--notice)"/>
 {:else if k==='news'}<path d="M-8-20q3-3 3-10a5 6 0 0 1 10 0q0 7 3 10zM-2-15h4" fill="var(--sun)" stroke="var(--hair)" stroke-width="2.200" stroke-linejoin="round" stroke-linecap="round"/><circle cx="7" cy="-37" r="5" fill="var(--notice)"/>
 {:else if k==='talk'}<rect x="-3" y="-42" width="14" height="10" rx="4" fill="var(--cloth)"/><rect x="-11" y="-28" width="15" height="10" rx="4" fill="var(--main)"/><rect x="-10" y="-13" width="20" height="6" rx="3" fill="var(--white)" stroke="var(--outline)" stroke-width="1.500"/>
 {:else if k==='past'}<path d="M-7-41V-10" stroke="var(--main)" stroke-width="2.500"/>{#each [-39,-26,-13] as y}<circle cx="-7" cy={y} r="3.500" fill="var(--gold)"/><path d={`M1 ${y}H9`} stroke="var(--outline)" stroke-width="3" stroke-linecap="round"/>{/each}
 {:else}<path d="M7-31A8 8 0 1 0 8-22M8-36v6h-6" fill="none" stroke="var(--main)" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/><path d="M-3-26l3 3 4-5" fill="none" stroke="var(--notice)" stroke-width="2.500" stroke-linecap="round" stroke-linejoin="round"/>{/if}{/snippet}
{#snippet figure(k:string)}
 {#if k==='person'}{@render who(0)}
 {:else if k==='claude'}{@render who(1)}
 {:else if k.startsWith('phone:')}{@render phone(k.slice(6))}{/if}
{/snippet}
