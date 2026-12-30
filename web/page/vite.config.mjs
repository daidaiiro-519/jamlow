import {defineConfig} from 'vite'
import {svelte} from '@sveltejs/vite-plugin-svelte'
import {viteSingleFile} from 'vite-plugin-singlefile'
import {readFileSync} from 'node:fs'
import {resolve} from 'node:path'
import {fig,css} from './src/dino.ts'
import {css as tokens} from './src/tokens.ts'
import {changes} from './changes.mjs'
// The loading screen, written into index.html. It needs no script, so it is there as soon as the first lines of the page have arrived.
const logo=/<svg[\s\S]*<\/svg>/.exec(readFileSync('src/Logo.svelte','utf8'))[0]
const start=`<style id="dino-css">${css}</style><style>#start{position:fixed;inset:0;z-index:90;background:var(--white);color:var(--main);display:grid;place-content:center;justify-items:center;gap:16px;transition:opacity .22s}#start.gone{opacity:0;pointer-events:none}#start .lg svg{display:block;height:44px;width:auto}#start .dino{display:block;width:104px}#start p{margin:0;font-weight:700;font-size:var(--size-body)}#start button{font:inherit;font-weight:700;font-size:var(--size-body);min-height:44px;padding:8px 20px;border-radius:22px;border:1px solid var(--outline);background:var(--white);color:var(--main)}#start button[hidden]{display:block;visibility:hidden}@media(prefers-reduced-motion:reduce){#start{transition:none}}</style><div id="start" role="status"><span class="lg">${logo}</span><span class="dino">${fig(0)}</span><p>読み込み中</p><button type="button" hidden>もう一度読み込む</button></div>`
// It comes first in the body and everything heavy after it, so that it shows while the rest is still arriving.
const first=()=>({name:'start-first',enforce:'post',generateBundle(_,b){
 const f=b['index.html'],h=String(f.source),at=h.indexOf('</head>'),s=h.indexOf('<script type="module"');if(s<0||s>at)throw Error('no script in the head')
 const late=h.slice(s,at),e=late.lastIndexOf('</script>')+9,body=h.slice(at);if(!body.includes('<!--start-->'))throw Error('no place for the loading screen')
 f.source=h.slice(0,s)+body.replace('<!--start-->',()=>start).replace('</body>',()=>late.slice(e)+late.slice(0,e)+'</body>')}})
// <style common>: the shared styles come first, then the component's own. Svelte keeps the ones the component uses, and only for it.
const COMMON=resolve(import.meta.dirname,'src/common.css')
const common=({content,attributes})=>attributes.common?{code:readFileSync(COMMON,'utf8')+content,dependencies:[COMMON]}:undefined
export default defineConfig({root:'src',logLevel:'warn',define:{__COMMIT__:JSON.stringify(process.env.PAGE_COMMIT??'開発中'),__CHANGES__:JSON.stringify(changes().list)},build:{outDir:'../out',emptyOutDir:false},plugins:[svelte({onwarn(){},preprocess:{style:common}}),{name:'tokens',transformIndexHtml:h=>h.replace('<style>',()=>`<style>${tokens}`)},viteSingleFile(),first()]})
