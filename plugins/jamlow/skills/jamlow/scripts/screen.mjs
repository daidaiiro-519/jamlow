// プロダクトの画面を、3つの幅で実際に表示し、文字のはみ出し、ボタンの間隔、横スクロールを検査する。使い方は details/screen.md。
//   node screen.mjs '本の検索=http://localhost:3000/' '予約の完了=http://localhost:3000/book/1 >> button.reserve'
//   node screen.mjs --now 'search=http://localhost:3000/' --id P-12 --into 画像   今の画面を、モバイルとPCの大きさで撮り、画像/P-12-search.json を作る
// 終了コード：0 崩れなし、1 崩れあり、2 検査できない
import {execFileSync} from 'node:child_process'
import {existsSync,mkdirSync,writeFileSync} from 'node:fs'
import {createRequire} from 'node:module'
import {join,resolve} from 'node:path'
import {pathToFileURL} from 'node:url'
import {parseArgs} from 'node:util'

const stop=why=>{console.log(why);process.exit(2)}
const {values:o,positionals}=(()=>{try{return parseArgs({allowPositionals:true,options:{wide:{type:'string',default:'320,390,1180'},beside:{type:'string',multiple:true,default:[]},sheet:{type:'string'},start:{type:'string'},now:{type:'string',multiple:true,default:[]},id:{type:'string'},into:{type:'string'}}})}catch(e){stop(`指定の誤り：${e.message}`)}})()
/** 「名前=場所 >> 押す部品 >> 押す部品」 */
const target=(s,beside)=>{const at=s.indexOf('=');if(at<1)stop(`画面は「名前=場所」の形で指定する：${s}`);const[place,...press]=s.slice(at+1).split(' >> ').map(x=>x.trim());return{name:s.slice(0,at).trim(),url:/^[a-z]+:\/\//i.test(place)?place:existsSync(place)?pathToFileURL(resolve(place)).href:stop(`画面が見つからない：${place}`),press,beside}}
const screens=positionals.map(s=>target(s,false)),others=o.beside.map(s=>target(s,true)),now=o.now.map(s=>target(s,false)),wide=o.wide.split(',').map(Number)
if(!screens.length&&!now.length||wide.some(w=>!(w>=200)))stop('検査する画面を「名前=場所」で、幅を200以上の数で指定する')
if(o.sheet&&!screens.length)stop('並べた画像には、検査する画面を「名前=場所」で指定する')
if(now.length&&(!/^[A-Z]{1,4}-[0-9]{2,}$/.test(o.id??'')||!o.into))stop('今の画面を撮るときは、--id にアイテムのID、--into にフォルダを指定する')
for(const s of now)if(!/^[a-z][a-z0-9-]*$/.test(s.name)||now.filter(x=>x.name===s.name).length>1)stop(`今の画面の名前は、重複しない英小文字、数字、- にする：${s.name}`)
if(o.sheet&&!/\.webp$/.test(o.sheet))stop('並べた画像の名前は .webp にする')

/** Playwright of the project, or the one of this machine. */
function driver(){const from=[process.cwd(),...(process.env.NODE_PATH??'').split(process.platform==='win32'?';':':').filter(Boolean)]
 const get=at=>{for(const n of['playwright','playwright-core','@playwright/test'])try{return createRequire(join(at,'x.js'))(existsSync(join(at,n))?join(at,n):n).chromium}catch{}}
 for(const at of from){const c=get(at);if(c)return c}
 try{return get(execFileSync('npm',['root','-g'],{encoding:'utf8',shell:process.platform==='win32',stdio:['ignore','pipe','ignore']}).trim())}catch{}}
const chromium=driver();if(!chromium)stop('未検証：Playwrightがないため、画面を検査できない')
let browser;for(const channel of[undefined,'chrome','msedge'])try{browser=await chromium.launch({channel});break}catch{}
if(!browser)stop('未検証：使えるブラウザがないため、画面を検査できない')

/** Runs inside the page: what does not fit, as the person would see it. */
const inspect=()=>{const out=[],px=v=>Math.round(v*10)/10,seen=e=>e.checkVisibility({contentVisibilityAuto:true,opacityProperty:true,visibilityProperty:true}),short=s=>{s=s.replace(/\s+/g,' ').trim();return s.length>20?s.slice(0,20)+'…':s}
 const where=e=>e.id?'#'+e.id:e.tagName.toLowerCase()+[...e.classList].slice(0,2).map(c=>'.'+c).join(''),drawn=s=>parseFloat(s.borderLeftWidth)>0&&s.borderLeftStyle!=='none'&&parseFloat(s.borderRightWidth)>0||!/^(transparent|rgba\(.*, 0\))$/.test(s.backgroundColor)||s.backgroundImage!=='none'
 // 文字：枠か色の付いた場所から出ているか、途中で切れている
 const all=document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT);let n
 while(n=all.nextNode()){const e=n.parentElement;if(!n.data.trim()||!e||e.closest('script,style,noscript,svg,textarea,select')||!seen(e))continue;const r=document.createRange();r.selectNodeContents(n);const lines=[...r.getClientRects()].filter(b=>b.width>1&&b.height>1);if(!lines.length)continue
  for(let a=e;a&&a!==document.body;a=a.parentElement){const s=getComputedStyle(a);if(s.display==='inline'||s.display==='contents')continue;const k=a.getBoundingClientRect();if(k.width<=2||k.height<=2)break // 読み上げだけの文字
   const cut=/hidden|clip/.test(s.overflowX+s.overflowY),scroll=/auto|scroll/.test(s.overflowX+s.overflowY),box=drawn(s);if(scroll||cut&&(s.textOverflow==='ellipsis'||s.webkitLineClamp!=='none'))break;if(!box&&!cut){if(s.position==='fixed'||s.position==='absolute')break;continue}
   const l=parseFloat(s.borderLeftWidth)||0,w=parseFloat(s.borderRightWidth)||0,far=lines.map(x=>({右:px(x.right-k.right+w),左:px(k.left+l-x.left),下:px(x.bottom-k.bottom),上:px(k.top-x.top)})).map(f=>Object.entries(f).filter(([d,v])=>v>(d==='右'||d==='左'?.6:3)).sort((a,b)=>b[1]-a[1])[0]).find(Boolean)
   if(far){out.push({kind:'文字のはみ出し',text:short(n.data),at:where(a),by:`${far[0]}に${far[1]}px`});break}if(box)break}}
 // ボタン：上下の枠との間が8px未満。同じ並びのボタンどうしは、1つの部品として扱う
 const boxes=[...document.body.querySelectorAll('*')].filter(e=>!e.closest('svg')&&seen(e)&&getComputedStyle(e).display!=='inline'&&drawn(getComputedStyle(e))).map(e=>({e,r:e.getBoundingClientRect()})).filter(({r})=>r.width>20&&r.height>12),buttons=boxes.filter(({e})=>e.matches('button,[role=button],a,input[type=submit],input[type=button]')),fixed=e=>{for(;e;e=e.parentElement)if(/fixed|sticky/.test(getComputedStyle(e).position))return true;return false}
 for(const{e,r}of buttons){if(fixed(e))continue;let near=null;for(const{e:f,r:q}of boxes){if(f===e||f.contains(e)||e.contains(f)||f.parentElement===e.parentElement&&buttons.some(b=>b.e===f)||fixed(f)||Math.min(r.right,q.right)-Math.max(r.left,q.left)<4)continue
   const gap=q.top>=r.bottom-1?q.top-r.bottom:r.top>=q.bottom-1?r.top-q.bottom:null;if(gap===null||gap>=7.5)continue;if(!near||gap<near.gap)near={gap,f,below:q.top>=r.bottom-1}}
  if(near)out.push({kind:'ボタンの間隔',text:short(e.innerText||e.value||e.ariaLabel||''),at:where(e),by:`${near.below?'下':'上'}の枠（${where(near.f)}）との間が${px(Math.max(0,near.gap))}px`})}
 // ページ：横にスクロールする
 const d=document.documentElement,over=d.scrollWidth-d.clientWidth;if(over>1){const e=[...document.body.querySelectorAll('*')].filter(e=>seen(e)&&e.getBoundingClientRect().right>d.clientWidth+1).sort((a,b)=>b.getBoundingClientRect().right-a.getBoundingClientRect().right||(a.contains(b)?1:-1))[0];out.push({kind:'横スクロール',text:'',at:e?where(e):'html',by:`右に${over}px`})}
 return out.filter((x,i)=>out.findIndex(y=>JSON.stringify(y)===JSON.stringify(x))===i)}

const ready=o.start&&(await import(pathToFileURL(resolve(o.start)).href)).default
async function open(s,width,height=width<700?844:820){const p=await browser.newPage({viewport:{width,height},reducedMotion:'reduce'});p.setDefaultTimeout(15000);try{await ready?.(p);await p.goto(s.url,{waitUntil:'load'});await p.waitForLoadState('networkidle',{timeout:5000}).catch(()=>{});for(const q of s.press){await p.locator(q).first().click();await p.waitForTimeout(300)}await p.evaluate(()=>document.fonts.ready.then(()=>{}));return p}catch(e){await p.close();throw Error(`${s.name}（幅${width}）を表示できない：${e.message.split('\n')[0]}`)}}

const found=await Promise.all(screens.map(async s=>{const bad=[];for(const w of wide){const p=await open(s,w);for(const b of await p.evaluate(inspect)){const key=JSON.stringify([b.kind,b.text,b.at]),same=bad.find(x=>x.key===key);if(same)same.wide.push(w);else bad.push({...b,key,wide:[w]})}await p.close()}return{s,bad}})).catch(async e=>{await browser.close();stop(`未検証：${e.message}`)})
for(const{s,bad}of found){console.log(`${s.name}：幅${wide.join('、')}pxで、崩れ${bad.length}件`);for(const b of bad)console.log(`  ${b.kind}${b.text?`「${b.text}」`:''}（${b.at}、幅${b.wide.join('、')}px）${b.by}`)}

/** 画面のデータベースに保存できる大きさまで、画質を下げた webp */
const small=(p,src,w,h,most,from=.85)=>p.evaluate(async([src,w,h,most,from])=>{const i=new Image();i.src=src;await i.decode();const c=document.createElement('canvas');c.width=w;c.height=h;c.getContext('2d').drawImage(i,0,0,w,h);let d='';for(const q of[.85,.7,.55,.4,.25].filter(q=>q<=from)){d=c.toDataURL('image/webp',q);if(d.length<most)break}return d},[src,w,h,most,from])
if(now.length){// 今の画面。モバイルは390×844、PCは1280×800で、最初に見える範囲を写す
 try{mkdirSync(o.into,{recursive:true});for(const s of now){const shot=async(w,h,to,most)=>{const p=await open(s,w,h),b=await p.screenshot();await p.close();const q=await browser.newPage(),d=await small(q,'data:image/png;base64,'+b.toString('base64'),to,Math.round(h*to/w),most,.7);await q.close();return d}
   const[mobile,pc]=await Promise.all([shot(390,844,390,40000),shot(1280,800,960,60000)]),n=`${o.id}-${s.name}`,f=join(o.into,n+'.json');writeFileSync(f,JSON.stringify({screen:s.name,at:Date.now(),mobile,pc}));console.log(`今の画面：${f} を、内容を会話に書かずに screens/${n} へ set で保存する`)}}catch(e){await browser.close();stop(`未検証：${e.message}`)}}

if(o.sheet){// ほかの画面と1枚に並べた画像。検査した画面には、オレンジの枠を付ける
 try{const cuts=await Promise.all([...screens,...others].map(async s=>{const p=await open(s,390),h=Math.ceil(Math.max(560,Math.min(1100,await p.evaluate(()=>Math.max(...[...document.body.children].map(e=>e.getBoundingClientRect().bottom),0)+16))));await p.setViewportSize({width:390,height:h});/* 下に固定した部品を、画像の途中に写さない */await p.waitForTimeout(200);const b=await p.screenshot();await p.close();return{...s,src:'data:image/png;base64,'+b.toString('base64')}}))
  const p=await browser.newPage({viewport:{width:1000,height:800}}),clean=t=>t.replace(/[&<>"]/g,c=>`&#${c.charCodeAt(0)};`),cols=Math.min(2,cuts.length)
  await p.setContent(`<!doctype html><style>body{margin:0;padding:12px;display:grid;grid-template-columns:repeat(${cols},1fr);gap:12px;align-items:start;font:700 17px/1.4 sans-serif;box-sizing:border-box;width:${cols*342+12}px;height:max-content}figure{margin:0}img{display:block;width:100%;box-sizing:border-box;border:2px solid #cfd8d4;border-radius:12px;margin-top:6px}.new img{border:4px solid #c4511a}</style>${cuts.map(c=>`<figure class="${c.beside?'':'new'}">${clean(c.name)}<img src="${c.src}"></figure>`).join('')}`)
  await p.evaluate(()=>Promise.all([...document.images].map(i=>i.decode())));const size=await p.evaluate(()=>[document.body.offsetWidth,document.body.offsetHeight]),shot='data:image/png;base64,'+(await p.screenshot({clip:{x:0,y:0,width:size[0],height:size[1]},fullPage:true})).toString('base64')
  const data=await small(p,shot,...size,180000)
  writeFileSync(o.sheet,Buffer.from(data.split(',')[1],'base64'));writeFileSync(o.sheet.replace(/webp$/,'json'),JSON.stringify({beside:data}))
  console.log(`並べた画像：${o.sheet}（${size.join('×')}）\n次に行うこと：画像を開いて比べる。直した後に、${o.sheet.replace(/webp$/,'json')} を、内容を会話に書かずに shots/<ID> へ merge で保存し、runs/<ID> の inside.beside に {"alt":"並べた画像の説明","shot":"beside","size":[${size.join(',')}]} を書く`)}catch(e){await browser.close();stop(`未検証：${e.message}`)}}
await browser.close();process.exit(found.some(f=>f.bad.length)?1:0)
