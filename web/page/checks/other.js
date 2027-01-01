// A press on something that another screen, a thread or the app on a PC has changed meanwhile: nothing is overwritten, the newest content is shown, and the next press counts (P-40).
const{chromium}=require('playwright');const fs=require('fs');const R=require('./at').OUT,src=fs.readFileSync(__dirname+'/zero.js','utf8');
require('http').createServer((q,s)=>{s.setHeader('content-type',q.url=='/'?'text/html':'application/octet-stream');try{s.end(fs.readFileSync(R+(q.url=='/'?'/index.html':q.url)))}catch{s.statusCode=404;s.end()}}).listen(8327,async()=>{const b=await chromium.launch();
const plan={ask:'同じアイテム',trouble:'x',art:9,accept:[{name:'表示する',given:'a',do:'b',see:'c'}],answers:[{name:'案A',out:'o',said:'案Aにする',picture:'<p>A</p>'}]};
await Promise.all([390,360].map(async W=>{const base=src.slice(src.indexOf('const stub=')+11,src.indexOf('await Promise.all')).trim().replace(/;$/,'').replace('window.D=D;',()=>`D.talk={};D.plans={...D.plans,'P-91':${JSON.stringify(plan)}};D.items['P-91']={title:'同じアイテム',kind:'product',trouble:'x',rank:'r',art:9,at:9,madeAt:9,seen:10,from:[]};window.D=D;`);
const p=await b.newPage({viewport:{width:W,height:760}});p.setDefaultTimeout(15000);p.on('pageerror',e=>console.log('ERR other',W,e.message));await p.addInitScript('('+base+')(false)');
const ok=(t,v)=>{if(!v)console.log('FAIL other',W,t)},w=t=>p.waitForTimeout(t??400),a=()=>p.evaluate(()=>D.answers['P-91']),said=()=>p.evaluate(()=>sentTexts.length),problem=async()=>(await p.locator('.problem').count())?p.locator('.problem').first().innerText():'';
// Written without telling the screen, as when its connection is behind.
const meanwhile=x=>p.evaluate(x=>{D.answers['P-91']={...D.answers['P-91'],...x}},x);
try{await p.goto('http://localhost:8327/');await p.waitForSelector('.ask,.nextbar');await p.click('button[data-id]:has-text("同じアイテム")');await w();
const go=()=>p.locator('.deck .go').last();
await go().click();await w(200);const adopt=p.locator('.sheet .go').last();
await meanwhile({answer:'案A',at:5,state:'working',step:1,note:'PCで採用',log:[{at:5,said:'案Aにする'}]});let n=await said();await adopt.click();await w();
ok('adopt: told',(await problem()).includes('更新されています'));ok('adopt: the first stays',(await a()).at===5&&(await a()).note==='PCで採用'&&await said()===n);
await p.evaluate(()=>claudeWrites('P-91',{state:'check',step:2,doneAt:6,note:''}));await w();
await p.keyboard.press('Escape');await w(200);
const accept=p.locator('.walk .acts .main').first();await require('./at').walk(p);
await meanwhile({state:'redo',miss:'PCで差し戻し',log:[{at:5,said:'案Aにする'},{at:7,said:'差し戻し'}]});n=await said();await accept.click();await w();
ok('accept: told '+await problem(),(await problem()).includes('更新されています'));ok('accept: the first stays',(await a()).state==='redo'&&(await a()).miss==='PCで差し戻し'&&await said()===n);
ok('the newest is shown',await accept.count()===0);await p.screenshot({path:`/tmp/other${W}.png`});
await p.evaluate(()=>claudeWrites('P-91',{state:'check',miss:''}));await w();await require('./at').walk(p);await accept.click();await w();ok('the next press counts '+await problem(),(await a()).state==='done'&&await said()===n+1);
}catch(e){console.log('FAIL other',W,e.message.split('\n').slice(0,3).join(' '),await problem().catch(()=>''));await p.screenshot({path:`/tmp/other${W}.png`})}}));console.log('other done');process.exit()})
