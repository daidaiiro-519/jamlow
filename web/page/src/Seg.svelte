<script lang="ts">
 // Switches what the picture shows. The switch between plans looks different on purpose (Frame.svelte).
 let {items,at,turn,label,pin,name=''}:{items:string[];at:number;turn:(i:number)=>void;label:string;pin?:number;name?:string}=$props()
</script>
<div class={'seg '+name} role="group" aria-label={label}>{#if pin}<u data-pin={pin}>{pin}</u>{/if}{#each items as t,i}<button aria-pressed={at===i} onclick={()=>turn(i)}>{t}</button>{/each}</div>
<style>
 .seg{position:relative;display:grid;grid-auto-flow:column;grid-auto-columns:1fr;gap:4px;background:var(--canvas);border-radius:14px;padding:4px}
 .seg button{min-height:44px;line-height:1.35;border:0;background:none;border-radius:11px;font-size:var(--size-text);padding:4px}.seg button[aria-pressed=true]{background:var(--main);color:var(--white)}
 u{position:absolute;right:-6px;top:-9px;margin:0;z-index:1}
</style>
