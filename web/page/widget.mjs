// ウィジェットの絵（plugins/jamlow/skills/jamlow/assets/widget のPNG）を、セッションの画面のマスコットと看板と同じ図形と色から作成する。ウィジェットはSVGを表示できないため。
// 1体の様子ごとに1枚。ファイルの名前は「名前-様子」で、左を向く絵には「-l」が付く。看板のない「名前」だけの絵は、チケットに載せる。図形か色を変えたときに、web/page で実行する：node widget.mjs
import {createServer} from 'vite'
import {chromium} from 'playwright'
import {readFileSync,readdirSync,rmSync,writeFileSync} from 'node:fs'
import {join} from 'node:path'
const here=import.meta.dirname,out=join(here,'../../plugins/jamlow/skills/jamlow/assets/widget')
const vite=await createServer({root:here,configFile:false,logLevel:'error',server:{middlewareMode:true}}),{fig}=await vite.ssrLoadModule('/src/band.ts'),{names}=await vite.ssrLoadModule('/src/signs.ts')
const tokens=JSON.parse(readFileSync(join(here,'../../internal/format/tokens.json'),'utf8')),colours=tokens.colors.map(c=>`--${c.key}:${c.value}`).join(';')
const browser=await chromium.launch(),page=await browser.newPage({viewport:{width:312,height:380}})
for(const f of readdirSync(out))if(f.endsWith('.png'))rmSync(join(out,f))
// チケットに載せる顔。
for(const who of ['dig','jam','mix','flow','live','tune']){
 await page.setContent(`<style>:root{${colours}}body{margin:0}svg{display:block;width:312px;height:297px}</style>${fig(who,'hold')}`)
 writeFileSync(join(out,who+'.png'),await page.screenshot({omitBackground:true,clip:{x:0,y:0,width:312,height:297}}))
}
const plate=who=>{const [n]=names[who];return `<div class="plate"><svg viewBox="0 0 ${n.w} 100"><path d="${n.d}"/></svg></div>`}
for(const who of ['dig','jam','mix','flow','live','tune'])for(const look of ['rest','watch','hold','play','sad'])for(const left of [false,true]){
 // 左の列の2体の相手は、いつも右にいる。
 if(left&&(look==='rest'||look==='watch'||who==='dig'||who==='flow'))continue
 await page.setContent(`<style>:root{${colours}}body{margin:0;width:312px;height:380px;position:relative}i{position:absolute;left:0;top:0;width:312px;${left?'transform:scaleX(-1)':''}}i svg{display:block;width:312px;overflow:hidden}
.plate{position:absolute;left:46px;right:46px;bottom:2px;height:64px;box-sizing:border-box;border:5px solid var(--wood);border-radius:12px 16px 10px 18px;background:var(--hair);display:flex;align-items:center;justify-content:center}.plate:before,.plate:after{content:'';position:absolute;top:-22px;left:14%;width:7px;height:20px;background:var(--wood)}.plate:after{left:auto;right:14%}.plate svg{height:44px;fill:var(--cream)}</style><i>${fig(who,look)}</i>${plate(who)}`)
 writeFileSync(join(out,`${who}-${look}${left?'-l':''}.png`),await page.screenshot({omitBackground:true}))
}
await browser.close();await vite.close()
