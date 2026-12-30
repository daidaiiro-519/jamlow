<script lang="ts">
 // A product without principles: the empty frame says that none is there yet, and the road below how the first one comes.
 import Dino from './Dino.svelte'
 const steps=[['同じ指摘が3件になる','会話と要望から、Claudeが集計'],['通知に追加案を表示','Claudeが1つの原則にまとめる'],['「原則に追加」を押す','次の作業から、Claudeが確認']]
</script>
<div class="none">
 <div class="sky"><h3>原則はまだありません</h3>
  <svg class="land" viewBox="0 0 360 190" preserveAspectRatio="none" aria-hidden="true"><path d="M0 100Q90 62 180 96T360 88V190H0Z" fill="var(--sand)"/><path d="M0 138Q90 112 200 134T360 130V190H0Z" fill="var(--hill)"/></svg>
  <svg class="board" viewBox="0 0 320 190" aria-hidden="true"><circle cx="286" cy="34" r="17" fill="var(--sun)"/><path d="M84 100V152M176 100V152" stroke="var(--mascot-ink)" stroke-width="6" stroke-linecap="round"/><rect x="64" y="22" width="132" height="88" rx="12" fill="var(--white)" stroke="var(--mascot-ink)" stroke-width="4"/><rect x="75" y="33" width="110" height="66" rx="7" fill="none" stroke="var(--outline)" stroke-width="3" stroke-dasharray="1 8" stroke-linecap="round"/><path d="M90 84q18-18 36-7t44-9" fill="none" stroke="var(--line)" stroke-width="5" stroke-linecap="round"/><circle cx="106" cy="54" r="7" fill="var(--line)"/></svg>
  <div class="who"><Dino s={0}/></div></div>
 <div class="hill"><h4>最初の原則ができるまで</h4><ol>{#each steps as [name,how],i}<li><i aria-hidden="true"><svg viewBox="0 0 48 48">
  {#if i===0}<path d="M6 8h22a4 4 0 0 1 4 4v7a4 4 0 0 1-4 4H15l-6 5v-5H6a4 4 0 0 1-4-4v-7a4 4 0 0 1 4-4Z" fill="var(--mascot-yellow)"/><path d="M20 19h22a4 4 0 0 1 4 4v9a4 4 0 0 1-4 4h-3v6l-7-6H20a4 4 0 0 1-4-4v-9a4 4 0 0 1 4-4Z" fill="var(--main)"/><circle cx="24" cy="27.500" r="2.500" fill="var(--white)"/><circle cx="31" cy="27.500" r="2.500" fill="var(--white)"/><circle cx="38" cy="27.500" r="2.500" fill="var(--white)"/>
  {:else if i===1}<path d="M24 6a12 12 0 0 1 12 12v9l4 7H8l4-7v-9A12 12 0 0 1 24 6Z" fill="var(--main)"/><path d="M19 38a5 5 0 0 0 10 0Z" fill="var(--main)"/><circle cx="36" cy="12" r="7" fill="var(--notice)"/>
  {:else}<rect x="5" y="9" width="38" height="30" rx="5" fill="var(--cream)" stroke="var(--main)" stroke-width="3.500"/><path d="M7 32q10-8 18-3t16-3v9a2 2 0 0 1-2 2H9a2 2 0 0 1-2-2Z" fill="var(--hill)"/><path d="M16 20l6 6 11-12" fill="none" stroke="var(--notice)" stroke-width="4.500" stroke-linecap="round" stroke-linejoin="round"/>{/if}
 </svg></i><span><b>{name}</b><small>{how}</small></span></li>{/each}</ol></div>
</div>
<style>
 .none{display:flex;flex-direction:column;min-height:100%}
 .sky{position:relative;box-sizing:border-box;height:252px;padding-top:20px;background:var(--cream)}h3{margin:0;text-align:center;font-size:var(--size-top);line-height:1.35;font-weight:800;color:var(--mascot-ink)}
 .sky svg{position:absolute;bottom:0;height:190px}.land{left:0;width:100%}.board{left:50%;width:320px;margin-left:-160px}.who{position:absolute;left:calc(50% + 34px);bottom:18px;--dino:104px}
 .hill{flex:1;margin-top:-1px;padding:14px 14px calc(28px + env(safe-area-inset-bottom));background:var(--hill)}h4{margin:0 0 8px;font-size:var(--size-body);line-height:1.5;font-weight:800;color:var(--mascot-ink)}
 ol{list-style:none;margin:0;padding:8px 16px;border-radius:18px;background:var(--white)}li{position:relative;display:flex;align-items:center;gap:14px;min-height:76px}
 li:not(:last-child):before{content:'';position:absolute;left:24px;top:64px;height:24px;border-left:3px dotted var(--outline)}
 i{flex:none;display:grid;place-items:center;width:52px;height:52px;border-radius:16px;background:var(--mint)}i svg{width:34px}
 span{flex:1;min-width:0}b{display:block;font-size:var(--size-body);line-height:1.5}small{display:block;font-size:var(--size-small);line-height:1.5;color:var(--sub)}
</style>
