// One item in every status, and the check of its conditions: not met, sent back, a failed send and the acceptance. states.js [item id]
const {chromium}=require('playwright'),fs=require('fs'),http=require('http'),at=require('./at')
const ID=process.argv[2]??'P-45',src=fs.readFileSync(__dirname+'/zero.js','utf8'),D={}
for(const c of fs.readdirSync(at.DATA)){D[c]={};for(const f of fs.readdirSync(at.DATA+c))D[c][f.slice(0,-5)]=JSON.parse(fs.readFileSync(at.DATA+c+'/'+f))}
D.mixes={};D.doing={};for(const w of Object.values(D.wishes))if(w.of===ID)w.done=true
const stub=src.slice(src.indexOf('const stub=')+11,src.indexOf('await Promise.all')).trim().replace(/;$/,'').replace('window.D=D;',()=>`Object.assign(D,${JSON.stringify(D)});window.D=D;`)
const STATES=[['採用・操作待ち',{state:'open'}],['実装・待機中',{state:'working',step:0,note:'',at:Date.now()}],['実装・作業中',{state:'working',step:1,note:''},'実装'],['受け入れ・操作待ち',{state:'check',step:2,note:'',doneAt:9}],['案の作成・待機中',{state:'redo',at:Date.now(),miss:'返信が遅い'}],['完了',{state:'done',step:2,note:'',doneAt:9}]]
let bad=0
const serve=(q,s)=>{const u=q.url==='/'?'/index.html':q.url;s.setHeader('content-type',u.endsWith('html')?'text/html':'application/octet-stream');try{s.end(fs.readFileSync(at.OUT+u))}catch{s.statusCode=404;s.end()}}
async function width(b,W){
 const p=await b.newPage({viewport:{width:W,height:760}});p.setDefaultTimeout(9000)
 const ok=(t,v)=>{if(!v){bad++;console.log('FAIL states',W,t)}}
 p.on('pageerror',e=>ok('error '+e.message,false));await p.addInitScript('('+stub+')(false)')
 const shot=async n=>{await p.waitForTimeout(300);ok('width '+n,await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));await p.screenshot({path:`/tmp/ss${W}-${n}.png`,fullPage:true})}
 const open=async()=>{await p.goto('http://localhost:8195/');await p.waitForSelector('.ask,.nextbar')}
 const row=async()=>{const own=`.body button[data-id="${ID}"]`;await at.show(p,own);await p.locator(own).first().click();await p.waitForSelector('.fixed')}
 const state=()=>p.evaluate(id=>D.answers[id].state,ID)
 for(const[name,d,doing]of STATES)try{
  await open();await p.evaluate(([i,d,s])=>{const t=Date.now();if(s)D.doing[i]={steps:['設計',s,'検証'],step:1,at:t,beat:t};else delete D.doing[i];claudeWrites(i,d)},[ID,d,doing]);await p.waitForTimeout(200);await row()
  const said=(await p.locator('.fixed h2 i').innerText()).trim();ok(name+' stands on its screen: '+said,said===name);await shot(name)
  ok(name+' has at most one main button',await p.locator('.body .go:visible').count()<=1)
 }catch(e){ok(name+' '+e.message.split('\n')[0],false)}
 try{
  await open();await p.evaluate(([i,d])=>claudeWrites(i,d),[ID,STATES[3][1]]);await p.waitForTimeout(200);await row();await p.click('text=確認を始める')
  const n=+(await p.textContent('.walk .top small')).split(' / ')[1],met='text="満たしている"'
  for(let i=1;i<=n;i++){await p.waitForTimeout(250);if(i===n){await p.click('text="満たしていない"');await shot('not-met');await p.click('.walk .main')}else await p.click(met)}
  ok('names what is not met',(await p.innerText('.walk .finish')).includes('1件の条件を満たしていません'));await shot('result')
  await p.click('.walk .again');for(let i=1;i<=n;i++){await p.waitForTimeout(150);await p.click(met)}
  await p.evaluate(()=>window.REFUSE='answers/');await p.click('.walk .main');await p.locator('.unkept').waitFor();ok('a failure accepts nothing',await state()==='check');await shot('failed')
  await p.evaluate(()=>window.REFUSE='');await p.click('.unkept .go');await p.waitForTimeout(400);ok('accepted',await state()==='done');await shot('accepted')
 }catch(e){ok('the check '+e.message.split('\n')[0],false)}
}
http.createServer(serve).listen(8195,async()=>{const b=await chromium.launch();await Promise.all([390,360].map(W=>width(b,W)));console.log(bad?'states failed':'states ok');await b.close();process.exit(bad?1:0)})
