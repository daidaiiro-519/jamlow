// ウィジェットの絵（plugins/jamlow/skills/jamlow/assets/widget のPNG）を、画面のマスコットと同じ図形と色から作成する。ウィジェットはSVGを表示できないため。
// マスコットの図形か色を変えたときに、web/page で実行する：node widget.mjs
import {createServer} from 'vite'
import {chromium} from 'playwright'
import {readFileSync} from 'node:fs'
import {join} from 'node:path'
const here=import.meta.dirname,out=join(here,'../../plugins/jamlow/skills/jamlow/assets/widget')
const vite=await createServer({root:here,configFile:false,logLevel:'error',server:{middlewareMode:true}}),{fig}=await vite.ssrLoadModule('/src/band.ts')
const tokens=JSON.parse(readFileSync(join(here,'../../internal/format/tokens.json'),'utf8')),colours=(tokens.colors??tokens.colours).map(c=>`--${c.key}:${c.value}`).join(';')
const browser=await chromium.launch(),page=await browser.newPage({viewport:{width:328,height:312}})
for(const [name,who,look] of [...['dig','jam','mix','flow','live','tune'].map(m=>[m,m,'hold']),['rest','live','rest']]){
 await page.setContent(`<style>:root{${colours}}body{margin:0}svg{display:block;width:328px}</style>${fig(who,look)}`)
 await page.screenshot({path:join(out,name+'.png'),omitBackground:true})
}
await browser.close();await vite.close()
