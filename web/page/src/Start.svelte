<script lang="ts">
 // The way from an empty page to the first item: what the person does, where, and how far it has got. It is gone with the first item.
 import Dino from './Dino.svelte'
 let {draft,adopted,told,open}:{draft:boolean;adopted:boolean;told:boolean;open:()=>void}=$props()
 let at=$derived(adopted?2:draft||told?1:0)
 let steps=$derived([['作りたいものを伝える','会話か、下の入力欄から'],['ゴールを採用',draft||adopted?'Claudeの案を確認':'Claudeが案を作成'],['案を比較','Claudeが完成イメージを作成']])
</script>
<ol class="start">{#each steps as [name,how],i}<li class:past={i<at} class:long={i===1&&at===1&&draft} aria-current={i===at?'step':undefined}><i>{#if i<at}<svg viewBox="0 0 24 24" aria-label="完了"><path d="M6 12.500l4 4 8-9" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/></svg>{:else}{i+1}{/if}</i><span><b>{name}</b><small>{how}</small></span>{#if i===at}<Dino s={i===2||i===1&&!draft?1:0}/>{/if}{#if i===1&&at===1&&draft}<button class="go" onclick={open}>ゴール案を確認する</button>{/if}</li>{/each}</ol>
<style>
 .start{list-style:none;margin:0;padding:6px 14px;border:1px solid var(--line);border-radius:18px;background:var(--white)}
 li{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:0 12px;min-height:64px;padding:10px 0;--dino:50px}
 li:not(:last-child):not(.long):before{content:'';position:absolute;left:15px;top:44px;height:calc(100% - 38px);border-left:3px dotted var(--outline)}
 i{position:relative;display:grid;place-items:center;width:32px;height:32px;box-sizing:border-box;border:3px solid var(--outline);border-radius:50%;background:var(--white);color:var(--main);font:700 var(--size-text)/1 sans-serif}
 i svg{width:20px}.past i{background:var(--main);border-color:var(--main);color:var(--white)}[aria-current] i{border-color:var(--notice);color:var(--notice-ink)}
 span{flex:1;min-width:0}b{display:block;font-size:var(--size-body);line-height:1.5}small{display:block;font-size:var(--size-small);line-height:1.5;color:var(--sub)}
 .go{position:relative;flex:1 0 100%;margin:10px 0 2px;min-height:48px;background:var(--main);color:var(--white);font-weight:700;font-size:var(--size-body);border-radius:26px;border:0}
</style>
