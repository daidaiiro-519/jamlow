<script lang="ts">
 // What a change without a screen of its own means, before and after beside each other: what the person meets (体験), then the parts it is made of (構成).
 // Everything is drawn from the data, so that the same kind of change looks the same in every product. A part has the colour of a change only where the other side has no part like it.
 import type {Amount,Block,Build,Contrast,Member,Side} from './format-change'
 import OwnPicture from './OwnPicture.svelte'
 import {plainBlock} from './contrast'
 let {scenes=[],build,real=false}:{scenes?:Contrast[];build?:Build;real?:boolean}=$props()
 const wide=(a:Amount,c:Contrast)=>100*a.n/(Math.max(c.was.bar?.n??0,c.now.bar?.n??0)||1)
</script>
{#snippet head(kind:string,name:string)}<h3><i>{kind}</i>{name}</h3>{/snippet}
{#snippet tag(now:boolean)}<b class="tag">{now?'変更後':'変更前'}</b>{/snippet}
{#snippet who(m:Member)}<svg viewBox="-24 -24 56 50" aria-hidden="true">{#if m.art==='person'}<path d="M-19 22Q-19 5-6 4H6Q19 5 19 22Z" fill={m.off?'var(--off)':'var(--cloth)'}/><circle cy="-8" r="13" fill="var(--skin)"/><path d="M-13-8A13 13 0 0 1 13-8Q5-10 1-15Q-4-10-13-8Z" fill={m.off?'var(--sub)':'var(--hair)'}/><circle cx="-5" cy="-5" r="1.800" fill="var(--face)"/><circle cx="5" cy="-5" r="1.800" fill="var(--face)"/>
 {:else if m.art==='file'}<path d="M-16-21H6L17-10V22H-16Z" fill="var(--blank)" stroke={m.off?'var(--off)':'var(--main)'} stroke-width="3" stroke-linejoin="round"/><path d="M-8-4H9M-8 5H9M-8 14H2" stroke={m.off?'var(--off)':'var(--main)'} stroke-width="3" stroke-linecap="round"/>
 {:else}<path d="M-12-18H12a8 8 0 0 1 8 8V6a8 8 0 0 1-8 8H0L-10 22V14H-12a8 8 0 0 1-8-8V-10a8 8 0 0 1 8-8Z" fill={m.off?'var(--off)':'var(--main)'}/>{#if m.off}<path d="M-10-3Q-7 0-4-3M4-3Q7 0 10-3M-3 5H3" stroke="var(--white)" stroke-width="2.600" fill="none" stroke-linecap="round"/><path d="M22-4h7l-7 8h7M25-20h5l-5 6h5" stroke="var(--sub)" stroke-width="2.200" fill="none" stroke-linejoin="round" stroke-linecap="round"/>{:else}<circle cx="-7" cy="-4" r="3" fill="var(--cream)"/><circle cx="7" cy="-4" r="3" fill="var(--cream)"/><path d="M-5 4Q0 8 5 4" stroke="var(--cream)" stroke-width="2.800" fill="none" stroke-linecap="round"/><path d="M24-16l6-4M25-6h7M23 4l6 4" stroke="var(--notice)" stroke-width="3" stroke-linecap="round"/>{/if}{/if}</svg>{/snippet}
{#snippet waiting()}<svg class="fig" viewBox="-30 -48 92 50" aria-hidden="true"><g transform="translate(-4 0)"><path d="M-21 0Q-21-17-7-18H7Q21-17 21 0Z" fill="var(--cloth)"/><path d="M-6-18Q0-11 6-18" fill="var(--skin)"/><g transform="translate(0 -29) scale(1.45)"><circle r="10" fill="var(--skin)"/><path d="M-10 0A10 10 0 0 1 10 0Q4-1 1-5Q-3-1-10 0Z" fill="var(--hair)"/><circle cx="-3.500" cy="2.500" r="1.300" fill="var(--face)"/><circle cx="3.500" cy="2.500" r="1.300" fill="var(--face)"/></g></g><circle cx="42" cy="-24" r="15" fill="var(--white)" stroke="var(--area)" stroke-width="3"/><path d="M42-33V-24L48-20" stroke="var(--area)" stroke-width="3" fill="none" stroke-linecap="round"/></svg>{/snippet}
{#snippet mark(k:string)}<svg viewBox="-15 -15 30 30" role="img" aria-label={k==='ok'?'合格':k==='no'?'不合格':'未検証'}>{#if k==='ok'}<circle r="13" fill="var(--main)"/><path d="M-6 0l4 5 8-9" stroke="var(--white)" stroke-width="3.500" fill="none" stroke-linecap="round" stroke-linejoin="round"/>{:else if k==='no'}<circle r="13" fill="var(--cloth)"/><path d="M-5-5L5 5M5-5L-5 5" stroke="var(--white)" stroke-width="3.500" stroke-linecap="round"/>{:else}<circle r="12" fill="var(--white)" stroke="var(--notice)" stroke-width="2.500" stroke-dasharray="4 4"/>{/if}</svg>{/snippet}
{#snippet side(x:Side,c:Contrast,now:boolean)}<div class="side" class:now data-side={now?'now':'was'}>{@render tag(now)}<div class="in">
 {#if x.bar}{#if x.bar.time}{@render waiting()}{/if}<div class="amount" class:guess={x.bar.guess}><u style:width={wide(x.bar,c)+'%'}></u></div><div class="big">{x.bar.text}{#if x.bar.guess}<small>見込み</small>{:else if real&&now}<small>実際の結果</small>{/if}</div>
 {:else if x.rows}{#each x.rows as m,i (i)}<div class="who" class:off={m.off}>{@render who(m)}<span><b>{m.state}</b>{m.name}</span></div>{/each}
 {:else if x.marks}<div class="marks">{#each x.marks as k,i (i)}{@render mark(k)}{/each}</div>
 {:else if x.pic}<div class="pic"><OwnPicture svg={x.pic}/></div>{/if}</div>{#if x.say}<p>{x.say}</p>{/if}</div>{/snippet}
{#snippet made(rows:Block[][],other:Block[][],now:boolean)}<div class="side" class:now data-side={now?'now':'was'}>{@render tag(now)}<div class="in made">{#each rows as row,i (i)}{#if i}<div class="wires">{#each {length:Math.max(row.length,rows[i-1].length)} as _}<i></i>{/each}</div>{/if}<div class="row">{#each row as b,j (j)}<div class="block" class:new={now&&!plainBlock(b,other)}><b>{b.name}</b>{#if b.sub}<span>{b.sub}</span>{/if}</div>{/each}</div>{/each}</div></div>{/snippet}
<div class="contrasts">
 {#each scenes as c,i (i)}<section data-contrast="体験">{@render head('体験',c.name)}<div class="two">{@render side(c.was,c,false)}{@render side(c.now,c,true)}</div></section>{/each}
 {#if build}<section data-contrast="構成">{@render head('構成',build.name)}<div class="two">{@render made(build.was,build.now,false)}{@render made(build.now,build.was,true)}</div></section>{/if}
</div>
<style>
 .contrasts{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,440px),1fr));gap:14px 20px;align-items:start}section{min-width:0}
 h3{display:flex;align-items:flex-start;gap:7px;margin:0 2px 6px;font-size:var(--size-small);line-height:1.5;color:var(--ink)}h3 i{flex:none;padding:1px 9px;border-radius:8px;background:var(--mint);color:var(--main);font-size:var(--size-note);font-style:normal}
 .two{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px}
 .side{box-sizing:border-box;min-width:0;display:flex;flex-direction:column;padding:9px 7px 26px;border-radius:14px;background:var(--tint);color:var(--ink);text-align:center}.side.now{background:linear-gradient(var(--cream) calc(100% - 20px),var(--sand) calc(100% - 20px) calc(100% - 9px),var(--hill) calc(100% - 9px))}
 .tag{align-self:flex-start;margin:0 0 7px;padding:2px 10px;border-radius:12px;background:var(--gray);color:var(--white)!important;font-size:var(--size-note);line-height:1.5}.now .tag{background:var(--notice)}
 .in{display:grid;gap:6px}p{margin:7px 0 0;font-size:var(--size-text);font-weight:700;line-height:1.4;word-break:auto-phrase;overflow-wrap:anywhere;color:var(--ink)}.now p{color:var(--notice-ink)}
 .fig{display:block;height:44px;max-width:100%;margin:0 auto}.pic :global(img){display:block;height:58px;max-width:100%;margin:0 auto}
 .amount{position:relative;height:22px;border-radius:11px;background:var(--white);box-shadow:inset 0 0 0 1.5px var(--off);overflow:hidden}.amount u{position:absolute;inset:0 auto 0 0;margin:0!important;min-width:4px;border-radius:11px;background:var(--gray)}.now .amount u{background:var(--notice)}.now .amount.guess u{background:repeating-linear-gradient(115deg,var(--notice) 0 5px,var(--peach) 5px 10px)}
 .big{font-size:var(--size-title);font-weight:700;line-height:1.25;word-break:auto-phrase}.big small{display:block;font-size:var(--size-note);line-height:1.4;color:var(--sub)}
 @media(max-width:359px){.big{font-size:var(--size-text)}}
 .who{display:flex;align-items:center;gap:5px;text-align:left;font-size:var(--size-note);line-height:1.35}.who svg{flex:none;width:37px;height:34px}.who span{min-width:0;word-break:auto-phrase;overflow-wrap:anywhere}.who b{display:block;color:inherit}.who.off{color:var(--sub)}
 .marks{display:flex;flex-wrap:wrap;justify-content:center;gap:6px}.marks svg{width:30px;height:30px}
 .made{gap:0}.row,.wires{display:grid;grid-auto-flow:column;grid-auto-columns:minmax(0,1fr);gap:5px}.wires{height:12px}.wires i{justify-self:center;width:3px;background:var(--wire)}
 .block{box-sizing:border-box;min-width:0;padding:5px 2px;border:2px solid var(--mascot);border-radius:11px;background:var(--white);font-size:var(--size-note);line-height:1.35;word-break:auto-phrase;overflow-wrap:anywhere}.block b{display:block;color:var(--ink)}.block span{display:block;color:var(--sub)}.block.new{border-color:var(--notice);background:var(--peach)}
</style>
