<script lang="ts">
 // What one item changed inside the product, shown before it is accepted, so that acceptance rests on more than how it behaves.
 import Diff from './Diff.svelte'
 import Map from './Map.svelte'
 import Way from './Way.svelte'
 import Yard from './Yard.svelte'
 import View from './View.svelte'
 import {checked,screened,type Structure,type Inside} from './structure'
 import type {Principle} from './format'
 let {s,inside,shots,principles=[]}:{s?:Structure;principles?:Principle[];inside:Inside;shots?:{[name:string]:string}}=$props()
</script>
<section class="inside"><h2>変更の中身</h2>{#if inside.diff}<Diff diff={inside.diff} {shots}/>{:else if s}<Map {s} hot={inside.parts}/>{/if}<Way title="仕組み" list={inside.how}/><Way title="原則の確認" list={checked(inside,principles)} done/><Way title="変更しない範囲の確認の結果" list={inside.keeps??[]} done/>{#if inside.screens}<Way title="画面の確認の結果" list={screened(inside)} done/>{#if inside.devices}<div class="beside"><h4>4つの端末での表示</h4><View v={inside.devices} {shots}/></div>{/if}{#if inside.beside}<div class="beside"><h4>ほかの画面との比較</h4><View v={inside.beside} {shots}/></div>{/if}{/if}<Yard made={inside.made} tech={inside.tech}/>{#if inside.diff&&s}<details><summary>全体の構成での位置</summary><Map {s} hot={inside.parts}/></details>{/if}</section>
<style>.beside{margin:12px -9px 0;padding:14px 12px;border-radius:16px;background:var(--tint)}h4{margin:0 2px 10px;font-size:var(--size-body);line-height:1.5;color:var(--mascot-ink)}details{margin-top:12px}summary{display:flex;align-items:center;min-height:48px;padding:0 15px;border:1px solid var(--outline);border-radius:24px;font-size:var(--size-text);font-weight:700;color:var(--main)}details[open] summary{margin-bottom:10px}summary::after{content:'';width:7px;height:7px;margin:-3px 4px 0 auto!important;border:solid currentColor;border-width:0 2px 2px 0;transform:rotate(45deg)}details[open] summary::after{margin-top:5px!important;transform:rotate(225deg)}.inside :global(.map){margin:0 -9px}.inside{margin:14px 0;scroll-margin-top:66px;border:1px solid var(--line);border-radius:20px;background:var(--white);padding:12px 14px 14px}h2{margin:0 0 11px;font-size:var(--size-head);color:var(--ink)}</style>
