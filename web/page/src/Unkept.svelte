<script lang="ts">
 // What a press could not keep, and the way on: once more, the rest, or back to where it was. A dialog shows it in the place of its own buttons (`inside`, with how it is closed); elsewhere the page shows it at its lower edge, together with what Claude has not been told yet.
 import {onMount} from 'svelte'
 import Dino from './Dino.svelte'
 import {again,giveUp,partsOf,sendAgain,takeBack} from './act.svelte'
 import {app} from './state.svelte'
 let {inside}:{inside?:()=>void}=$props()
 const s=$derived(app.stuck),parts=$derived(s?.stage==='part'?partsOf(s.o):[]),lost=$derived(parts.filter(p=>!p.kept).length)
 const hold=$derived(!!app.sending||undefined),drop=()=>{app.stuck=undefined}
 onMount(()=>{if(!inside)return;app.shows++;return()=>{app.shows--}})
</script>
{#snippet way(kept:boolean)}<ol class="wayf" aria-label="保存と送信の状況"><li class:ok={kept} class:ng={!kept}>{kept?'保存済み':'未保存'}</li><li aria-hidden="true">→</li><li class:ng={kept}>Claudeに未送信</li></ol>{/snippet}
{#if s&&(inside||!app.shows)}<div class="unkept" class:edge={!inside}>
 <div class="card" class:ok={s.stage==='back'} role="alert"><Dino s={s.stage==='back'?4:2} still/><div><b>{s.stage==='back'?'元に戻しました':s.stage==='part'?`${lost}件を保存できませんでした`:'保存できませんでした'}</b>{s.why??(s.stage==='back'?'Claudeには送信していません。':s.stage==='part'?'残りを保存するまで、Claudeは作業を始めません。':'変更した内容はありません。通信を確認してください。')}</div></div>
 {#if s.stage==='part'}<ul>{#each parts as p (p.name)}<li>{p.name}<i class:done={p.kept}>{p.kept?'保存済み':'未保存'}</i></li>{/each}</ul>{:else if s.stage==='unsaved'}{@render way(false)}{/if}
 {#if s.stage==='part'}<div class="two"><button class="re" data-hold={hold} onclick={takeBack}>元に戻す</button><button class="go" data-hold={hold} onclick={again}>残りを保存</button></div>
 {:else if s.stage==='unsaved'}<div class="two"><button class="re" data-hold={hold} onclick={async ev=>{if(await giveUp(ev))inside?.()}}>キャンセル</button><button class="go" data-hold={hold} onclick={again}>もう一度保存</button></div>
 {:else if !inside}<div class="two"><button class="re" onclick={drop}>閉じる</button></div>{/if}</div>
{:else if !inside&&app.unsent&&!app.shows}<div class="unkept edge">
 <div class="card" role="alert"><Dino s={2} still/><div><b>Claudeに未送信</b>{app.unsent.why}</div></div>{@render way(true)}
 <div class="two"><button class="re" data-hold={hold} onclick={()=>app.unsent=undefined}>閉じる</button><button class="go" data-hold={hold} onclick={sendAgain}>もう一度送信</button></div></div>{/if}
<style common>
 .unkept{--dino:60px}.edge{position:fixed;z-index:32;left:0;right:0;bottom:0;max-width:592px;max-height:calc(100dvh - 40px);overflow:auto;margin:auto;box-sizing:border-box;padding:4px 16px calc(14px + env(safe-area-inset-bottom));border-radius:22px 22px 0 0;background:var(--white);box-shadow:0 -10px 34px var(--shade)}
 .card{display:flex;align-items:center;gap:10px;margin:12px 0;padding:10px 12px;border:2px solid var(--notice);border-radius:16px;background:var(--cream)}.card.ok{border-color:var(--main);background:var(--mint)}.card>div{flex:1;min-width:0;font-size:var(--size-text);line-height:1.55;color:var(--ink)}.card b{display:block;font-size:var(--size-body);color:var(--notice-ink)}.card.ok b{color:var(--main)}
 ul{margin:10px 0 0;padding:0;list-style:none;border:1px solid var(--line);border-radius:16px;overflow:hidden;background:var(--white)}ul li{display:flex;align-items:center;justify-content:space-between;gap:10px;min-height:48px;padding:6px 14px;font-size:var(--size-body);line-height:1.45}ul li+li{border-top:1px solid var(--line)}
 i{flex:none;font:700 var(--size-note)/1.6 sans-serif;padding:2px 9px;border-radius:10px;background:var(--notice-ink);color:var(--white)}i.done{background:var(--main)}
 .wayf{display:flex;align-items:center;gap:6px;margin:12px 0 0;padding:0;list-style:none;font-size:var(--size-small)}.wayf li{flex:1;text-align:center;padding:5px 2px;border:1.5px solid var(--outline);border-radius:10px;background:var(--white);color:var(--ink);white-space:nowrap}.wayf li[aria-hidden]{flex:none;border:0;padding:0;background:none;color:var(--sub)}.wayf .ok{background:var(--main);border-color:var(--main);color:var(--white)}.wayf .ng{border-color:var(--notice);color:var(--notice-ink);font-weight:700}
 .two{margin-top:12px}.two button{font:inherit;font-weight:700;min-height:48px;margin:0}.two .re{padding:0 14px;border:1px solid var(--outline);border-radius:26px;background:var(--white);color:var(--main);font-size:var(--size-body)}
</style>
