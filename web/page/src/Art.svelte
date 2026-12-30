<script lang="ts">let {kind}:{kind:number}=$props()</script>
{#if kind===1}
<svg viewBox="0 0 54 46" aria-hidden="true"><rect width="54" height="46" fill="var(--peach)"></rect><g transform="translate(8 4)scale(.9)" fill="none" stroke="var(--main)" stroke-width="3.4" stroke-linejoin="round" stroke-linecap="round"><rect x="8" y="6" width="26" height="31" rx="3"></rect><path d="M15 15h13M15 22h13M15 29h7"></path></g></svg>
{:else if kind===2}
<svg viewBox="0 0 54 46" aria-hidden="true"><rect width="54" height="46" fill="var(--mint)"></rect><g transform="translate(8 4)scale(.9)" fill="none" stroke="var(--main)" stroke-width="3.4" stroke-linejoin="round" stroke-linecap="round"><rect x="4" y="9" width="14" height="24" rx="3"></rect><rect x="24" y="9" width="14" height="24" rx="3"></rect><path d="M9 16h4M29 16h4"></path></g></svg>
{:else if kind===3}
<svg viewBox="0 0 54 46" aria-hidden="true"><rect width="54" height="46" fill="var(--rose)"></rect><g transform="translate(8 4)scale(.9)" fill="none" stroke="var(--main)" stroke-width="3.4" stroke-linejoin="round" stroke-linecap="round"><path d="M6 35l3-10L30 4l8 8L17 33zM25 10l7 7"></path></g></svg>
{:else if kind===4}
<svg viewBox="0 0 54 46" aria-hidden="true"><rect width="54" height="46" fill="var(--sky)"></rect><g transform="translate(8 4)scale(.9)" fill="none" stroke="var(--main)" stroke-width="3.4" stroke-linejoin="round" stroke-linecap="round"><rect x="5" y="6" width="32" height="30" rx="5"></rect><path d="M12 21l6 6 12-13"></path></g></svg>
{:else if kind===5}
<svg viewBox="0 0 54 46" aria-hidden="true"><rect width="54" height="46" fill="var(--peach)"></rect><g transform="translate(8 4)scale(.9)" fill="none" stroke="var(--main)" stroke-width="3.4" stroke-linejoin="round" stroke-linecap="round"><path d="M6 17a16 16 0 1 1 2 14M5 7v11h10M21 12v10l7 4"></path></g></svg>
{:else if kind===6}
<svg viewBox="0 0 54 46" aria-hidden="true"><rect width="54" height="46" fill="var(--mint)"></rect><g fill="none" stroke="var(--main)" stroke-width="3"><circle cx="19" cy="17" r="5"/><circle cx="36" cy="17" r="5"/><path d="M9 35Q9 24 19 24T29 35M28 28Q44 18 46 35"/></g></svg>
{:else if kind===7}
<svg viewBox="0 0 54 46" aria-hidden="true"><rect width="54" height="46" fill="var(--sky)"></rect><g transform="translate(8 4)scale(.9)" fill="none" stroke="var(--main)" stroke-width="3.4" stroke-linejoin="round" stroke-linecap="round"><path d="M4 5h24v16H15l-6 6v-6H4zM33 14h5v15h-4v6l-6-6H18"></path></g></svg>
{:else if kind===8}
<svg viewBox="0 0 54 46" aria-hidden="true"><rect width="54" height="46" fill="var(--mint)"></rect><g transform="translate(8 4)scale(.9)" fill="none" stroke="var(--main)" stroke-width="3.4" stroke-linejoin="round" stroke-linecap="round"><rect x="3" y="5" width="36" height="24" rx="3"></rect><path d="M15 37h12M21 30v6M14 17l5 5 9-10"></path></g></svg>
{:else if kind===9}
<svg viewBox="0 0 54 46" aria-hidden="true"><rect width="54" height="46" fill="var(--peach)"></rect><g transform="translate(8 4)scale(.9)" fill="none" stroke="var(--main)" stroke-width="3.4" stroke-linejoin="round" stroke-linecap="round"><ellipse cx="21" cy="9" rx="14" ry="5"></ellipse><path d="M7 9v23q0 5 14 5t14-5V9M7 20.500q0 5 14 5t14-5"></path></g></svg>
{:else if kind===10}
<svg viewBox="0 0 54 46" aria-hidden="true"><rect width="54" height="46" fill="var(--peach)"></rect><g transform="translate(8 4)scale(.9)" fill="none" stroke="var(--main)" stroke-width="3.4" stroke-linejoin="round" stroke-linecap="round"><rect x="3" y="5" width="36" height="31" rx="3"></rect><path d="M5 32l10-11 8 8 5-5 9 9M29 13h.01"></path></g></svg>
{:else if kind===11}
<svg viewBox="0 0 54 46" aria-hidden="true"><rect width="54" height="46" fill="var(--sand)"></rect><path d="M16 35V25M27 35V12M38 35V19" fill="none" stroke="var(--main)" stroke-width="5" stroke-linecap="round"></path></svg>
{/if}
<style>svg{display:block;width:100%;min-width:0;border-radius:16%}</style>
