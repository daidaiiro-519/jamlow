// アイテムの絵だけを、人に見える形で画像にし、部品と背景の境界（コントラスト比3未満）と、二重の枠を検査する。画像は、内容を知らない別の会話に見せる。使い方は details/check.md の「絵だけを見て照合する」。
//   node pictures.mjs --id P-12 --into 画像 items=一覧 plans=一覧 runs=一覧 shots=一覧
//   --of plans（案の絵だけ）か --of runs（検証結果の絵だけ）を選べる。一覧は、道具に渡す files と同じファイル。保存の前のデータは、後ろに plans=案.json のように重ねる（1件だけのJSONでもよい）
// 終了コード：0 直す所なし、1 直す所あり、2 検査できない
import {execFileSync} from 'node:child_process'
import {existsSync,mkdirSync,readFileSync,writeFileSync} from 'node:fs'
import {createRequire} from 'node:module'
import {createServer} from 'node:http'
import {join} from 'node:path'
import {parseArgs} from 'node:util'

const stop=why=>{console.log(why);process.exit(2)}
const {values:o,positionals}=(()=>{try{return parseArgs({allowPositionals:true,options:{id:{type:'string'},into:{type:'string'},of:{type:'string',multiple:true,default:[]}}})}catch(e){stop(`指定の誤り：${e.message}`)}})()
if(!/^[A-Z]{1,4}-[0-9]{2,}$/.test(o.id??'')||!o.into)stop('--id にアイテムのID、--into にフォルダを指定する')
const ID=o.id,ASSETS=join(import.meta.dirname,'../assets'),D={}
for(const s of positionals){const at=s.indexOf('='),c=s.slice(0,at),f=s.slice(at+1);if(at<1||!existsSync(f))stop(`一覧は「種類=ファイル」で指定する：${s}`)
 const text=readFileSync(f,'utf8').trim(),take=d=>{if(d?.id&&d.data)(D[c]??={})[d.id]=d.data;else if(Array.isArray(d?.docs))d.docs.forEach(take)}
 try{const d=JSON.parse(text);if(Array.isArray(d))d.forEach(take);else if(d.id&&d.data||d.docs)take(d);else(D[c]??={})[ID]=c==='shots'?{...D[c]?.[ID],...d}:d}catch{for(const l of text.split('\n'))if(l.trim().startsWith('{'))try{take(JSON.parse(l))}catch{stop(`読めない行がある：${f}`)}}}
const plan=D.plans?.[ID],runs=D.runs?.[ID]?.list??[],want=k=>o.of.length?o.of.includes(k):k==='plans'?!runs.length:runs.length>0
if(!plan)stop(`plans に ${ID} がない`)

function driver(){const from=[process.cwd(),...(process.env.NODE_PATH??'').split(process.platform==='win32'?';':':').filter(Boolean)]
 const get=at=>{for(const n of['playwright','playwright-core','@playwright/test'])try{return createRequire(join(at,'x.js'))(existsSync(join(at,n))?join(at,n):n).chromium}catch{}}
 for(const at of from){const c=get(at);if(c)return c}
 try{return get(execFileSync('npm',['root','-g'],{encoding:'utf8',shell:process.platform==='win32',stdio:['ignore','pipe','ignore']}).trim())}catch{}}
const chromium=driver();if(!chromium)stop('未検証：Playwrightがないため、絵を画像にできない')
let browser;for(const channel of[undefined,'chrome','msedge'])try{browser=await chromium.launch({channel});break}catch{}
if(!browser)stop('未検証：使えるブラウザがないため、絵を画像にできない')

/** The data of the one item, in the place of the page's database. Nothing is stored. */
const database=D=>{window.claude={use:async n=>n!=='db'?null:{collection:c=>({where:()=>({get:async()=>({docs:[]})}),onSnapshot:f=>{f({docs:Object.entries(D[c]??{}).map(([id,d])=>({id,data:()=>d}))})}}),doc:p=>{const[c,k]=p.split('/');return{get:async()=>({exists:!!D[c]?.[k],data:()=>D[c]?.[k]}),set:async()=>{},update:async()=>{},delete:async()=>{}}}}}}
/** Runs inside a page or a frame: every part of a picture, its edge, and where to look for what is behind it. */
const parts=([root,scene])=>{const el=document.querySelector(root);if(!el)return[];const out=[],cv=document.createElement('canvas').getContext('2d',{willReadFrequently:true}),rgb=c=>{cv.clearRect(0,0,1,1);cv.fillStyle='#000';cv.fillStyle=c;cv.fillRect(0,0,1,1);const d=cv.getImageData(0,0,1,1).data;return d[3]<40?null:[d[0],d[1],d[2]]}
 const seen=e=>e.checkVisibility({opacityProperty:true,visibilityProperty:true}),box=e=>{const r=e.getBoundingClientRect();return[r.left,r.top,r.right,r.bottom]},short=s=>{s=(s??'').replace(/\s+/g,' ').trim();return s.length>16?s.slice(0,16)+'…':s},where=e=>(e.dataset?.ring??'')||short(e.textContent)||e.getAttribute('aria-label')||e.tagName.toLowerCase()+[...e.classList].filter(c=>!/^svelte-/.test(c)).slice(0,1).map(c=>'.'+c).join('')
 // 完成イメージの中のプロダクトの画面は、そのプロダクトの見た目なので、中の部品は検査しない
 const own=e=>scene&&e.closest('jam-phone,jam-window,jam-map,jam-flow'),line=s=>{const w=parseFloat(s.borderTopWidth)||0,all=['Top','Right','Bottom','Left'].every(k=>parseFloat(s[`border${k}Width`])>=1&&s[`border${k}Style`]!=='none'),ring=/(rgba?\([^)]*\)) 0px 0px 0px (\d+(?:\.\d+)?)px/.exec(s.boxShadow);return all?rgb(s.borderTopColor):w<1&&ring&&+ring[2]>=1?rgb(ring[1]):null}
 // 部品は、いちばん外側の面と枠、文字のない形（棒など）を見る。画面の中の小さな部品は、そのプロダクトの今の見た目なので、文字と絵だけを見る
 const frames=[],outer=[]
 for(const e of[el,...el.querySelectorAll('*')]){if(e.closest('svg,script,style')||!seen(e)||own(e))continue;const s=getComputedStyle(e),b=box(e);if(b[2]-b[0]<16||b[3]-b[1]<10||s.display==='inline')continue
  const edge=line(s),face=rgb(s.backgroundColor);if(edge)frames.push({e,b,edge,name:where(e)});if(e===el||!edge&&!face||s.backgroundImage!=='none'&&!edge)continue;if(s.position==='absolute'&&e.closest('.amount')||s.borderStyle.includes('dashed'))continue
  const words=!!e.textContent.trim();if(words&&(outer.some(x=>x.contains(e))||b[3]-b[1]<30))continue;if(e.matches('jam-scene'))continue;if(words&&!e.matches('.side'))outer.push(e);out.push({kind:'部品',name:where(e),b,edges:[edge,face].filter(Boolean)})}
 // 二重の枠：3辺以上で、外の枠との間が1〜6px
 const double=[];for(const x of frames)for(const y of frames)if(x!==y&&!double.some(d=>d.name===y.name)){const g=[y.b[0]-x.b[0],y.b[1]-x.b[1],x.b[2]-y.b[2],x.b[3]-y.b[3]];if(g.every(v=>v>=-1)&&g.filter(v=>v>=1&&v<=6).length>=3&&(x.e.contains(y.e)||x.e.parentElement.contains(y.e)))double.push({name:y.name})}
 for(const g of el.querySelectorAll('svg')){if(!seen(g)||own(g)||g.parentElement.closest('svg')||g.closest('button'))continue;const b=box(g),w=b[2]-b[0],all=box(el);if(w<14||w>(all[2]-all[0])*.6)continue
  // 小さい絵は全体で1つ、場面を描いた大きい絵は、離れた形ごとに見る
  const big=w>=80,good=[],name=g.getAttribute('aria-label')||short(g.parentElement.textContent)||'絵',all1=[];let i=0;for(const q of g.querySelectorAll('path,circle,rect,ellipse,polygon,line')){const c=box(q);if(Math.max(c[2]-c[0],c[3]-c[1])<w*(big?.15:.4)||big&&good.some(k=>c[0]<k[2]&&c[2]>k[0]&&c[1]<k[3]&&c[3]>k[1]))continue;const s=getComputedStyle(q),edges=[s.stroke!=='none'&&parseFloat(s.strokeWidth)?rgb(s.stroke):null,s.fill!=='none'?rgb(s.fill):null].filter(Boolean);if(!edges.length)continue;if(big){out.push({kind:'絵',name:name+(i++?`の${i}つ目の形`:''),b:c,edges});good.push(c)}else all1.push(...edges)}
  if(all1.length)out.push({kind:'絵',name,b,edges:all1})}
 const walk=document.createTreeWalker(el,NodeFilter.SHOW_TEXT);for(let n;n=walk.nextNode();){const e=n.parentElement;if(!n.data.trim()||e.closest('svg,script,style,title')||!seen(e)||own(e))continue;const r=document.createRange();r.selectNodeContents(n);const q=r.getClientRects()[0];if(!q||q.width<3)continue;out.push({kind:'文字',name:short(n.data),b:[q.left,q.top,q.right,q.bottom],near:true,edges:[rgb(getComputedStyle(e).color)].filter(Boolean)})}
 return{out,double}}
const lum=c=>c.map(x=>(x/=255)<=.03928?x/12.92:((x+.055)/1.055)**2.4).reduce((s,x,i)=>s+x*[.2126,.7152,.0722][i],0),ratio=(a,b)=>{const[x,y]=[lum(a),lum(b)].sort((a,b)=>b-a);return(x+.05)/(y+.05)}
/** What a picture lacks: parts that melt into what is behind them, and frames beside each other. */
async function judge(page,frame,root,scene){const tall=Math.min(8000,Math.max(844,await page.evaluate(()=>document.documentElement.scrollHeight)));if(page.viewportSize().height<tall){await page.setViewportSize({width:390,height:tall});await page.waitForTimeout(400)}await page.evaluate(()=>scrollTo(0,0));const at=frame===page.mainFrame()?{x:0,y:0}:await(await frame.frameElement()).boundingBox(),found=await frame.evaluate(parts,[root,scene]);if(!found.out)return[]
 const spots=found.out.map(({b,out:g=b,near})=>{const[l,t,r,d]=g,x=(l+r)/2,y=(t+d)/2,m=near?1:3;return(near?[[l-m,y],[l-m,t+2],[r+m,y]]:[[x,t-m],[x,d+m],[l-m,y],[r+m,y],[l+(r-l)/4,t-m],[l+(r-l)/4,d+m]]).map(p=>[p[0]+at.x,p[1]+at.y])})
 const shot=(await page.screenshot({scale:'css'})).toString('base64'),tool=await browser.newPage(),seen=await tool.evaluate(async([src,spots])=>{const i=new Image();i.src='data:image/png;base64,'+src;await i.decode();const c=document.createElement('canvas');c.width=i.width;c.height=i.height;const g=c.getContext('2d',{willReadFrequently:true});g.drawImage(i,0,0);return spots.map(l=>l.filter(([x,y])=>x>=0&&y>=0&&x<i.width&&y<i.height).map(([x,y])=>[...g.getImageData(Math.floor(x),Math.floor(y),1,1).data].slice(0,3)))},[shot,spots]);await tool.close()
 const bad=[];found.out.forEach((p,i)=>{const l=seen[i].map(s=>Math.max(...p.edges.map(e=>ratio(e,s)))).sort((a,b)=>a-b),v=l[l.length>>1];if(!l.length||v>=3)return;const say=`${p.kind}「${p.name}」が背景と区別できない（コントラスト比${v.toFixed(1)}。3以上にする）：${p.kind==='文字'?'文字を濃い色にする':'縁取り（--wire など）か濃い色にする'}`;if(!bad.includes(say))bad.push(say)})
 return[...bad,...found.double.map(d=>`「${d.name}」の枠が二重になっている：内側か外側の枠を1本にする`)]}

const server=createServer((q,r)=>{r.setHeader('content-type','text/html');r.end(readFileSync(join(ASSETS,'page/index.html')))}).listen(0,'127.0.0.1');await new Promise(r=>server.on('listening',r));mkdirSync(o.into,{recursive:true})
const done=[],add=async(file,name,el,bad)=>{const f=join(o.into,file+'.png');await el.screenshot({path:f});done.push({name,f,bad})}
/** The item as it stands before the person: with its plans, or with all its results. */
async function open(results){const now=Date.now(),item={title:ID,kind:'product',trouble:'',rank:'',at:1,...D.items?.[ID],seen:now,merged:undefined},answer=D.answers?.[ID]??{answer:plan.pick?.name??plan.answers[0].name,at:1,log:[]},data={items:{[ID]:item},plans:{[ID]:plan},answers:results?{[ID]:{...answer,state:'check',step:3,doneAt:now}}:{},runs:results?{[ID]:D.runs[ID]}:{},shots:D.shots?.[ID]?{[ID]:D.shots[ID]}:{}},p=await browser.newPage({viewport:{width:390,height:844},deviceScaleFactor:2,reducedMotion:'reduce'});p.setDefaultTimeout(20000)
 await p.addInitScript(database,data);await p.goto(`http://127.0.0.1:${server.address().port}/#${ID}`);await p.waitForSelector('#app article',{state:'attached'});await p.waitForTimeout(900);return p}
try{
 if(want('plans')){if(plan.change){const p=await open(false),s=p.locator('.changed').first();await s.waitFor();await p.waitForTimeout(600);const f=p.frames().find(f=>f.parentFrame()&&f.url()==='about:srcdoc'),inside=plan.change.was!==undefined&&await s.locator('iframe').count();
   // 絵の上の文は、照合する相手の文なので、画像に入れない
   await p.addStyleTag({content:'.changed>h2,.changed .told{display:none!important}.say,.nextbar,.deck{visibility:hidden!important}'});if(inside)await f?.addStyleTag({content:'.side>p>span{display:none!important}'});await p.waitForTimeout(300)
   await add('変更点','変更点',s,inside&&f?await judge(p,f,'.sides',false):await judge(p,p.mainFrame(),'.changed',false));await p.close()}
  for(const[i,a]of plan.answers.entries()){const p=await browser.newPage({viewport:{width:390,height:700},deviceScaleFactor:2,reducedMotion:'reduce'});await p.setContent(readFileSync(join(ASSETS,'parts.html'),'utf8')+a.picture);await p.waitForTimeout(700);await add(`案${i+1}`,a.name,p.locator('body'),await judge(p,p.mainFrame(),'body',true));await p.close()}}
 if(want('runs')){const p=await open(true);await p.addStyleTag({content:'.say,.nextbar,.deck{visibility:hidden!important}'});for(const[i]of plan.accept.entries()){const li=p.locator('.accept>li').nth(i);if(!await li.count())continue;await li.locator('summary').first().click();await p.waitForTimeout(250);const v=li.locator('.result>:is(.shot,.draw,.panes)').first(),name=`条件${i+1}`
   if(!await v.count()||await v.evaluate(e=>e.classList.contains('panes')))done.push({name,bad:['文字だけで、絵がない：実際の画面の画像（shot）か、値から描く絵（draw）にする']})
   else{await v.evaluate(e=>{document.querySelector('[data-now]')?.removeAttribute('data-now');e.dataset.now=''});await add(name,name,v,await v.evaluate(e=>e.classList.contains('shot'))?[]:await judge(p,p.mainFrame(),'[data-now]',false))}
   await li.locator('summary').first().click()}await p.close()}
}catch(e){await browser.close();stop(`未検証：絵を画像にできない：${e.message.split('\n')[0]}`)}
const at=Date.now();for(const d of done){console.log(`${d.name}：直す所${d.bad.length}件${d.f?`　${d.f}`:''}${d.bad.length?'':`　"edge":${at}`}`);for(const b of d.bad)console.log(`  ${b}`)}
console.log(done.some(d=>d.bad.length)?'次に行うこと：直して、もう一度実行する':'次に行うこと：画像だけを別の会話に見せ、details/check.md の「絵だけを見て照合する」に従って照合する')
await browser.close();server.close();process.exit(done.some(d=>d.bad.length)?1:0)
