<script module lang="ts">
 // Small pictures in the colours of the Jamlow banner. Each stands for one real thing and nothing else.
 import {faces,people} from './people'
 export {icon,thing,hill,face,who}
</script>
{#snippet hill(w:number,h:number,base=true)}
 {#if base}<rect width={w} height={h} fill="var(--cream)"/>{/if}<path d={`M0 ${h-46}Q60 ${h-70} 130 ${h-44}T260 ${h-40}T${w} ${h-58}V${h}H0Z`} fill="var(--peach)"/><path d={`M0 ${h-22}Q90 ${h-46} 180 ${h-24}T${w} ${h-30}V${h}H0Z`} fill="var(--mint-deep)"/>
{/snippet}
<!-- 24px badge, centred on 0,0 -->
{#snippet icon(k:string)}
 <circle r="13" fill={({you:'var(--cloth)',ai:'var(--main)',tool:'var(--sky-ink)',new:'var(--sky-ink)'} as any)[k.split(':')[0]]} stroke="var(--white)" stroke-width="2.5"/>
 {@const s=k.split(':')[1]}
 <g fill="none" stroke="var(--white)" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
 {#if s==='talk'}<path d="M-6-5H6V3H0L-4 6V3H-6Z"/>
 {:else if s==='range'}<path d="M-6-6H-2M2-6H6V-2M6 2V6H2M-2 6H-6V2M-6-2V-6"/>
 {:else if s==='pen'}<path d="M-6 6L-5 2L3-6L6-3L-2 5Z"/>
 {:else if s==='book'}<path d="M-5-6H5V6H-5ZM-2-3H2M-2 0H2"/>
 {:else if s==='pic'}<rect x="-6" y="-5" width="12" height="10" rx="1.500"/><path d="M-3 2L0-1L4 3"/>
 {:else if s==='eye'}<circle cx="-1" cy="-1" r="4.500"/><path d="M3 3L6 6"/>
 {:else if s==='sort'}<path d="M0 6V1L-5-4M0 1L5-4"/>
 {:else if s==='ask'}<path d="M-3-3Q-3-6 0-6T3-3Q3-1 0 0V2M0 5.500V5.600"/>
 {:else if s==='run'}<path d="M-3-5L5 0L-3 5Z"/>
 {:else if s==='get'}<path d="M-5 0L-1 4L6-4"/>{/if}</g>
{/snippet}
{#snippet row(x:number,y:number,on:boolean,color:string,w:number)}
 {#if on}<rect {x} {y} width="11" height="11" rx="3" fill={color}/>{:else}<rect x={x+.75} y={y+.75} width="9.500" height="9.500" rx="3" fill="none" stroke="var(--notice)" stroke-width="1.500" stroke-dasharray="2.500 2"/>{/if}<path d={`M${x+17} ${y+5.5}h${w}`} stroke="var(--gray)" stroke-width="4.500" stroke-linecap="round"/>
{/snippet}
{#snippet shot(x:number,whole:boolean,w=58)}
 <rect {x} y="8" width={w} height="50" rx="6" fill="var(--area)"/><rect x={x+4} y="12" width={w-8} height="42" rx="3" fill="var(--blank)"/>{@render row(x+9,18,whole,'var(--gold)',w-38)}{@render row(x+9,36,whole,'var(--cloth)',w-44)}
{/snippet}
<!-- 140 x 66 picture of what is handed on -->
{#snippet thing(k:string)}
 <svg viewBox="0 0 140 66" width="140" height="66" aria-hidden="true">
 {#if k==='broken'||k==='whole'}{@render shot(41,k==='whole')}
 {:else if k==='diff'||k==='same'}{@render shot(4,true)}{@render shot(78,k==='same')}{#if k==='diff'}<rect x="82" y="13" width="24" height="40" rx="9" fill="none" stroke="var(--notice)" stroke-width="3"/><text x="70" y="38" text-anchor="middle" font-size="17" font-weight="700" fill="var(--notice)">≠</text>{:else}<text x="70" y="38" text-anchor="middle" font-size="17" font-weight="700" fill="var(--main)">＝</text>{/if}
 {:else if k==='wide'}<rect x="48" y="4" width="44" height="58" rx="8" fill="var(--area)"/><rect x="52" y="9" width="36" height="48" rx="3" fill="var(--blank)"/>{@render row(57,16,true,'var(--gold)',40)}{@render row(57,35,true,'var(--cloth)',36)}<path d="M92 12V54" stroke="var(--notice)" stroke-width="3" stroke-dasharray="4 3"/>
 {:else if k==='fold'}<rect x="48" y="4" width="44" height="58" rx="8" fill="var(--area)"/><rect x="52" y="9" width="36" height="48" rx="3" fill="var(--blank)"/><rect x="56" y="14" width="28" height="12" rx="3" fill="var(--mint)"/><path d="M61 18.500h9M61 21.500h9M76 18.500l2.500 3 2.500-3" stroke="var(--main)" stroke-width="1.700" fill="none"/><path d="M58 34h24M58 42h24M58 50h14" stroke="var(--line)" stroke-width="3.500" stroke-linecap="round"/>
 {:else if k==='plan'}<rect x="22" y="6" width="96" height="54" rx="7" fill="var(--blank)" stroke="var(--desk)" stroke-width="2"/><rect x="31" y="14" width="34" height="16" rx="8" fill="var(--cloth)"/><rect x="31" y="36" width="34" height="16" rx="8" fill="var(--main)"/><g font-size="11.500" font-weight="700" text-anchor="middle"><text x="48" y="26" fill="var(--white)">変更</text><text x="48" y="48" fill="var(--white)">維持</text></g><path d="M74 22h34M74 44h34" stroke="var(--outline)" stroke-width="4.500" stroke-linecap="round"/>
 {:else if k==='loose'}<rect x="22" y="6" width="96" height="54" rx="7" fill="var(--blank)" stroke="var(--desk)" stroke-width="2"/><rect x="31" y="14" width="34" height="16" rx="8" fill="var(--cloth)"/><text x="48" y="26" fill="var(--white)" font-size="11.500" font-weight="700" text-anchor="middle">変更</text><path d="M74 22h34" stroke="var(--outline)" stroke-width="4.500" stroke-linecap="round"/><rect x="31" y="36" width="77" height="16" rx="5" fill="none" stroke="var(--desk)" stroke-dasharray="3 3"/>
 {:else}{@const c=k==='you'?'var(--cloth)':'var(--main)'}<path d={k==='you'?'M26 6H114a11 11 0 0 1 11 11V39a11 11 0 0 1-11 11H46L32 62V50H26A11 11 0 0 1 15 39V17A11 11 0 0 1 26 6Z':'M26 6H114a11 11 0 0 1 11 11V39a11 11 0 0 1-11 11H108V62L94 50H26A11 11 0 0 1 15 39V17A11 11 0 0 1 26 6Z'} fill={c}/><path d="M34 21h72M34 35h46" stroke="var(--cream)" stroke-width="5" stroke-linecap="round"/>{/if}
 </svg>
{/snippet}
<!-- 20px face for a lane header -->
{#snippet face(k:number)}<g>{@html faces[k]??faces[1]}</g>{/snippet}
<!-- who acts, about 50 x 46, feet on 0,0 -->
{#snippet who(k:number)}
 {#if k<2}<g>{@html people[k]}</g>
 {:else}<rect x="-15" y="-41" width="13" height="26" rx="2" fill="var(--gold)"/><path d="M-12-35h7M-12-30h7" stroke="var(--cream)" stroke-width="2" stroke-linecap="round"/><path d="M8-22L10-30" stroke="var(--ink)" stroke-width="3.500"/><circle cx="12" cy="-36" r="7" fill="var(--sky)" stroke="var(--ink)" stroke-width="3"/><rect x="-24" y="-23" width="48" height="23" rx="5" fill="var(--sky-ink)"/><path d="M-24-13H24" stroke="var(--sky-ink)" stroke-width="2.500"/><rect x="-5" y="-17" width="10" height="8" rx="2" fill="var(--sun)"/>{/if}
{/snippet}
