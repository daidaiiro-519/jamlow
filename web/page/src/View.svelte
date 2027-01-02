<script module lang="ts">
 /** The name of a mark, the same in the picture and beside its explanation. */
 export const pin=(i:number)=>'ABCD'[i]
</script>
<script lang="ts">
 // What was really seen: a cut of the real screen, or what the app, the conversation or the files really said. Never a drawing that only changes its words,
 // since pictures of the same shape make different items look alike.
 import type {View} from './structure'
 import Dino from './Dino.svelte'
 import Draw from './Draw.svelte'
 let {v,shots,pins=[]}:{pins?:{at?:number[];line?:number;pane?:number}[];v:View;shots?:{[name:string]:string}}=$props()
 const src=$derived(v.shot&&/^data:image\//.test(shots?.[v.shot]??'')?shots![v.shot]:'')
</script>
{#if v.shot}<div class="shot" style:aspect-ratio={v.size?.join('/')} data-shot={v.shot}>{#if src}<img {src} alt={v.alt}/>{:else}{#if shots}<span>{v.alt}</span>{:else}<span class="load" role="status"><Dino s={0}/>絵を読み込み中</span>{/if}{/if}{#if v.mark&&src}<i style:left="{v.mark[0]}%" style:top="{v.mark[1]}%" style:width="{v.mark[2]}%" style:height="{v.mark[3]}%"></i>{/if}{#if src}{#each pins as q,i}{#if q.at}<u style:left="{q.at[0]}%" style:top="{q.at[1]}%" aria-hidden="true">{pin(i)}</u>{/if}{/each}{/if}</div>{/if}
{#if v.panes}<div class="panes" role="group" aria-label={v.alt}>{#each v.panes as p,n}<div class="pane {p.look}"><b>{p.title}</b><ul>{#each p.lines as l,m}{@const q=pins.findIndex(q=>q.line===m&&(q.pane??0)===n)}<li class={pins.length&&l.k==='good'&&p.look==='talk'?'':l.k} class:pinned={q>=0}>{l.t}{#if q>=0}<u aria-hidden="true">{pin(q)}</u>{/if}</li>{/each}</ul></div>{/each}</div>{/if}
{#if v.draw}<Draw d={v.draw} alt={v.alt} {pins}/>{/if}
<style>
 u{position:absolute;translate:-50% -50%;margin:0!important;width:26px;height:26px;border-radius:50%;display:grid;place-items:center;background:var(--main);color:var(--white);box-shadow:0 0 0 2px var(--white),0 2px 6px var(--shade);font:700 var(--size-text)/1 sans-serif;text-decoration:none}.pinned{position:relative;padding-right:30px}li u{left:calc(100% - 13px);top:50%}.talk .pinned{margin-right:14px;padding-right:22px!important}:is(.term,.files,.plain) .pinned{padding-top:2px;padding-bottom:3px}:is(.term,.files,.plain) li u{width:19px;height:19px;font-size:var(--size-note);left:calc(100% - 11px)}.talk li u{left:100%}
 .shot{position:relative;border:3px solid var(--area);border-radius:16px;background:var(--white);overflow:hidden}img{display:block;width:100%;height:100%}span{display:block;padding:12px;font-size:var(--size-small);color:var(--sub)}
 .load{height:100%;box-sizing:border-box;display:grid;place-content:center;justify-items:center;gap:6px;background:var(--active);color:var(--main);font-weight:700;--dino:62px}
 i{position:absolute;box-sizing:border-box;border:3px solid var(--notice);border-radius:12px}
 .panes{display:grid;gap:8px}.pane{border-radius:14px;overflow:hidden;background:var(--white);border:2.5px solid var(--mascot)}
 b{display:block;padding:4px 12px;font-size:var(--size-small);color:var(--ink)!important;background:var(--mint)}ul{list-style:none;margin:0;padding:7px 12px 9px;font-size:var(--size-small);line-height:1.6}li{overflow-wrap:anywhere}
 .term{border-color:var(--area);background:var(--ink)}.term b{background:var(--area);color:var(--white)!important}.term ul{color:var(--canvas);font-family:ui-monospace,Menlo,Consolas,"Hiragino Kaku Gothic ProN",monospace;font-size:var(--size-small)}.term .in{color:var(--mint-deep)}.term .in::before{content:'> '}.term .bad{color:var(--cheek);font-weight:700}.term .good{color:var(--sand);font-weight:700}
 .talk ul{display:grid;gap:7px;padding:9px 10px 11px}.talk li{width:fit-content;max-width:88%;box-sizing:border-box;padding:6px 12px;border-radius:4px 14px 14px;background:var(--active)}.talk .you{justify-self:end;border-radius:14px 4px 14px 14px;background:var(--peach)}.talk .bad{background:var(--rose)}.talk .good{box-shadow:inset 0 0 0 2px var(--notice)}
 .files li{padding:2px 0 2px 25px;background:no-repeat 0 5px/17px url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 20 18'%3E%3Cpath d='M1 3h7l2 2h9v12H1Z' fill='%23fbd896' stroke='%23a1762c' stroke-width='1.500'/%3E%3C/svg%3E")}.files .new{font-weight:700;color:var(--notice-ink)}
 @media(min-width:600px){.shot{box-sizing:border-box;width:100%;max-width:560px;margin:0 auto}}
</style>
