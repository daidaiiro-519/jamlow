<script lang="ts">
 // The result of the check on a real phone, and the screen that is wrong on purpose (`probe`).
 import StatusIcon from './StatusIcon.svelte'
 import {phone as here,passes,real,PROBE,type Device,type Seen} from './device'
 let {d,probe=false,found,go}:{d?:Device;probe?:boolean;found?:Seen;go:(id:string)=>void}=$props()
 let all=$derived(d?real(d):[]), bad=$derived(all.flatMap(s=>s.bad.map(b=>({...b,at:s.name}))))
 let rows=$derived(d?[{name:'文字と画像のはみ出し',n:bad.filter(b=>b.kind==='out').length},{name:'ボタンの位置と大きさ',n:bad.filter(b=>b.kind==='button').length},{name:'エラー',n:d.errors.length}]:[])
 const when=(t:number)=>new Date(t).toLocaleString('ja-JP',{month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit'})
</script>
{#if probe}
 <h1>検査用の画面</h1><p class="sub">問題がある画面を、検査で検出できるかを確認</p>
 <div class="probe"><div class="stage"><button>はみ出したボタン</button></div>
  {#if found}<div class="res" class:no={found.bad.length}><b><StatusIcon name={found.bad.length?'無効':'完了'}/>{found.bad.length?'不合格':'合格'}</b>{#each found.bad as b}<p>「{b.name}」が{b.why}</p>{/each}</div>{:else}<p class="sub" role="status">検査中</p>{/if}</div>
 <button class="wide2" onclick={()=>go('device')}>検査の結果を表示</button>
{:else}
 <h1>{d?.name??'iPhone'}の検査</h1>
 {#if d}<p class="sub">画面 {d.size}、{when(d.at)}</p>
  <div class="res head" class:no={!passes(d)}><b><StatusIcon name={passes(d)?'完了':'無効'}/>{passes(d)?'合格':'不合格'}</b><p>{all.length}画面を検査</p></div>
  <ul>{#each rows as r}<li><span>{r.name}</span><em class:no={r.n}>{r.n?`${r.n}件`:'合格'}</em></li>{/each}<li><span>表示時間</span><b>{(d.load/1000).toFixed(1)}秒</b></li><li class="cost"><span>検査による待ち時間</span><b>{(d.cost/1000).toFixed(3)}秒</b></li></ul>
  {#each bad as b}<div class="res no"><p><b>{b.at}</b>「{b.name}」が{b.why}</p></div>{/each}{#each d.errors as e}<div class="res no"><p><b>エラー</b>{e}</p></div>{/each}
  <details><summary>検査した画面<small>{all.length}件</small></summary><p>{all.map(s=>s.name).join('、')}</p></details>
 {:else}<div class="res wait"><b>未検査</b><p>{here?'画面を開くと、自動で検査します':'iPhoneで検証環境を開くと、自動で検査します'}</p></div>{/if}
 <button class="wide2" onclick={()=>go(PROBE)}>検査用の画面を開く</button>
{/if}
<style>
 h1{font-size:var(--size-top);line-height:1.5;margin:14px 0 2px}.sub{margin:0;font-size:var(--size-text);color:var(--sub)}
 .res{margin-top:12px;border:2px solid var(--main);border-radius:16px;background:var(--active);padding:10px 14px}.res.no{border-color:var(--cloth);background:var(--blank)}.res.wait{border-color:var(--line);background:var(--white)}.res b{color:var(--main)!important;font-size:var(--size-body)}.res.no b{color:var(--notice-ink)!important}.res p{margin:2px 0 0;font-size:var(--size-text);line-height:1.55;overflow-wrap:anywhere}.res p b{display:block}.head b{font-size:var(--size-title)}
 ul{list-style:none;margin:14px 0 0;padding:0 14px;border:1px solid var(--line);border-radius:16px;background:var(--white)}li{display:flex;justify-content:space-between;align-items:center;min-height:50px;font-size:var(--size-body)}li+li{border-top:1px solid var(--line)}em{font:700 var(--size-small)/1.6 sans-serif;border-radius:10px;padding:2px 10px;background:var(--mint);color:var(--main)}em.no{background:var(--rose);color:var(--notice-ink)}
 details{margin-top:12px;border:1px solid var(--line);border-radius:16px;padding:0 14px}summary{min-height:50px;line-height:50px}summary small{margin-left:8px;font-size:var(--size-small);font-weight:400;color:var(--sub)}details p{margin:0 0 12px;font-size:var(--size-text);line-height:1.6}
 .probe{margin-top:16px}.stage{overflow:hidden;border-radius:18px;background:var(--cream);padding:26px 0;margin-right:-14px}.stage button{position:relative;left:calc(100% - 96px);width:150px;min-height:46px;white-space:nowrap}
 .wide2{width:100%;min-height:48px;margin-top:16px;border:2px solid var(--main)!important;border-radius:24px!important;font-size:var(--size-body)!important;color:var(--main)!important}
</style>
