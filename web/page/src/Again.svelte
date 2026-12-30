<script lang="ts">
 // The mark on a principle whose remark came back after it was added; pressed, it shows what was said. Nothing stands here while the principle holds.
 import type {Effect} from './measure'
 // `asked`: a proposal waits for the person already.
 let {e,asked}:{e:Effect;asked:boolean}=$props()
 let open=$state(false)
</script>
{#if e.after}<button aria-expanded={open} onclick={()=>open=!open}>再発{e.after}件<svg viewBox="0 0 24 24" aria-hidden="true"><path d={open?'M6 15l6-6 6 6':'M6 9l6 6 6-6'}/></svg></button>
{#if open}<div class="said"><small>追加後の指摘</small><q>{e.again}</q>{#if !asked&&e.due}<p>次の作業で、Claudeが原則の変更案を作成します</p>{/if}</div>{/if}{/if}
<style>
 button{display:inline-flex;align-items:center;gap:6px;min-height:44px;margin-top:10px;padding:4px 14px;border:1px solid var(--notice);border-radius:12px;background:var(--peach);color:var(--notice-ink);font:inherit;font-size:var(--size-text);font-weight:700;cursor:pointer}button:focus-visible{outline:2px solid var(--focus);outline-offset:2px}
 svg{width:18px;fill:none;stroke:currentColor;stroke-width:2.4;stroke-linecap:round;stroke-linejoin:round}
 .said{display:grid;gap:6px;margin-top:10px}small{color:var(--sub);font-size:var(--size-small);font-weight:700}q{padding:8px 12px;border-radius:12px;background:var(--rose);font-size:var(--size-text);line-height:1.5;quotes:"「" "」";word-break:auto-phrase}p{margin:0;font-size:var(--size-text);line-height:1.55;word-break:auto-phrase}
</style>
