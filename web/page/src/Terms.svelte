<script lang="ts">
 import {terms} from './terms'
 import {statuses} from './statuses'
 import Top from './Top.svelte'
 import StatusIcon from './StatusIcon.svelte'
 import {commit,used,versioned} from './commit'
 import {openChanges} from './go.svelte'
</script>
<Top title="用語集" sub="画面と会話で使う用語" s={0} long/>
{#each terms as g}<section><h2>{g.title}</h2>{#if g.title==='アイテムのステータス'}<ol class="flow">{#each statuses as s}<li class:you={s.who==='あなた'} data-term={s.name}><i><StatusIcon name={s.name}/></i><div class="st"><b>{s.name}</b><p>{s.means}</p></div>{#if s.who}<span>{s.who}<small>{s.next}</small></span>{/if}</li>{/each}</ol>{:else}<dl>{#each g.list as t}<div data-term={t.word}><dt>{t.word}</dt><dd>{t.means}{#if t.not}<small>使わない用語：{t.not}</small>{/if}</dd></div>{/each}</dl>{/if}</section>{/each}
<section class="made"><h2>画面のバージョン</h2><button onclick={openChanges}><b>{used}</b><span>変更履歴を表示{#if !versioned}<small>コミットの番号：{commit}</small>{/if}</span><i aria-hidden="true">›</i></button></section>
<style>
 h2{font-size:var(--size-body);color:var(--sub);margin:26px 0 4px}dl{margin:0}div{display:grid;grid-template-columns:7.2em 1fr;gap:10px;padding:11px 0;border-top:1px solid var(--line);line-height:1.6}dt{font-weight:700;color:var(--main)}dd{margin:0;font-size:var(--size-body)}
 .flow{list-style:none;margin:8px 0 0;padding:0}.flow li{display:flex;align-items:flex-start;gap:11px;position:relative;padding-bottom:14px}.flow li+li:before{content:'';position:absolute;left:17px;top:-14px;height:14px;width:3px;background:var(--outline)}.flow i{flex:none;width:36px;height:36px;border-radius:50%;display:grid;place-items:center;font-size:var(--size-head);color:var(--main);background:var(--active)}.you i{background:var(--notice);color:var(--white)}.st{display:block;flex:1;padding:0;border:0;min-width:0}.st p{margin:0;font-size:var(--size-text)}.flow span{flex:none;width:7.6em;font-size:var(--size-small);font-weight:700;color:var(--main)}.you span{color:var(--notice-ink)}.flow small{font-weight:400;font-size:var(--size-small);line-height:1.45}
 .made button{display:flex;align-items:center;gap:14px;width:100%;min-height:52px;padding:8px 0;border:0;border-top:1px solid var(--line);background:none;font:inherit;text-align:left;color:inherit;cursor:pointer}.made b{color:var(--main)}.made span{flex:1;font-size:var(--size-body)}.made i{font:700 var(--size-head)/1 sans-serif;color:var(--main)}
 small{display:block;color:var(--sub);font-size:var(--size-small);margin-top:2px}
</style>
