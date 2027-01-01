// The three tabs (JP-101): opened, the page begins with the session; the tabs stay in the same place; the backlog is as before, with the one who takes each status at work in its picture; its cloud leads to the session; whoever opens an item comes back to the tab it was opened from; and nothing is cut off on any device. tabs.js
const{chromium}=require('playwright'),fs=require('fs'),R=require('./at').OUT,src=fs.readFileSync(__dirname+'/zero.js','utf8');
const T=1800000000000,M=60000,LONG='図書館の利用者に知らせる返却の日',names={'P-91':'本の検索','P-92':'予約の順番','P-93':LONG,'P-94':'棚の地図','P-95':'おすすめの本','P-96':'貸出の延長','H-91':'検査の見直し'};
const plan=ask=>({ask,trouble:'x',art:9,pick:{name:'案A',why:'w'},accept:[{name:'表示する',given:'a',do:'b',see:'c'}],answers:[{name:'案A',out:'o',said:'案Aにする',picture:'<p>A</p>'},{name:'案B',out:'o',said:'案Bにする',picture:'<p>B</p>'}]});
const item=(id,more)=>({title:names[id],kind:id[0]==='H'?'harness':'product',trouble:'x',rank:'r',art:9,at:1,madeAt:1,seen:T*2,from:[],...more}),sent=(state,step=1)=>({answer:'案A',at:T-60*M,state,step,seen:T*2,log:[]}),doing=step=>({steps:['設計','実装','検証'],step,at:T-50*M,beat:T-M});
const E=busy=>({goals:{},wishes:{'W-901':{said:'返却日を通知してほしい',at:T-55*M,name:'返却日の通知'}},
 plans:Object.fromEntries(Object.keys(names).filter(k=>k!=='P-95').map(k=>[k,plan(names[k])])),items:Object.fromEntries(Object.keys(names).map(k=>[k,item(k)])),
 answers:busy?{'P-91':sent('working'),'P-92':sent('working'),'P-93':sent('working'),'P-94':sent('check',2)}:{'P-91':sent('done',2)},
 runs:{'P-94':{list:[{accept:0,label:'操作',act:'開く',want:'c',got:'c',at:1,by:'確認'}]}},doing:busy?{'P-91':doing(1),'P-92':doing(2),'P-93':doing(1)}:{}});
// No place is kept here: this is the page as it is opened anew.
const stub=E=>src.slice(src.indexOf('const stub=')+11,src.indexOf('await Promise.all')).trim().replace(/;$/,'').replace(/sessionStorage\.setItem\('jamlow\.here'.*?\}\)\)/,()=>'0').replace('window.D=D;',()=>`const E=${JSON.stringify(E)};for(const c in D)if(!['goals','product'].includes(c))D[c]={};for(const c in E)D[c]=E[c];D.talk={};D.mixes={};D.order={now:{ids:[]}};window.D=D;`);
let bad=0;
require('http').createServer((q,s)=>{s.setHeader('content-type',q.url=='/'?'text/html':'application/octet-stream');try{s.end(fs.readFileSync(R+(q.url=='/'?'/index.html':q.url)))}catch{s.statusCode=404;s.end()}}).listen(8452,async()=>{const b=await chromium.launch(),at='http://localhost:8452/';
await Promise.all([[320,700],[390,844],[820,1180],[1180,820],[1440,900]].map(async([W,H])=>{for(const busy of[true,false]){const x=await b.newContext({viewport:{width:W,height:H}}),ready=async()=>{const p=await x.newPage();p.setDefaultTimeout(9000);p.on('pageerror',e=>{bad++;console.log('ERR tabs',W,e.message)});await p.clock.install({time:T});await p.addInitScript('('+stub(E(busy))+')(false)');await p.goto(at);return p};
const ok=(t,v)=>{if(!v){bad++;console.log('FAIL tabs',W,busy?'busy':'idle',t)}};let p=await ready();const w=async t=>{await p.clock.runFor(t??500);await p.waitForTimeout(80)};
const now=()=>p.locator('.kinds button[aria-pressed=true]').innerText().then(t=>t.replace(/\d+/g,'').trim()),tab=async n=>{await p.click(`.kinds button:nth-child(${n})`);await w()},place=()=>p.locator('.kinds').boundingBox();
const fits=async n=>{const l=await p.evaluate(()=>[...document.querySelectorAll('.kinds button,.strip span,.tickets b,.board1 b,.waits,.session')].filter(e=>e.clientWidth&&e.scrollWidth>e.clientWidth+1).map(e=>e.textContent));ok(n+' cut off: '+l,!l.length);ok(n+' wider than the screen',await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));await p.screenshot({path:`/tmp/tb${W}-${busy?'busy':'idle'}-${n}.png`})};
try{await w(3000);await p.waitForSelector('.ask,.nextbar');
ok('begins with '+await now(),await now()==='セッション'&&await p.locator('.six button').count()===6);const at0=await place();
ok('no way back on a tab',await p.locator('.back').count()===0);await fits('session');
if(busy){const seen=new Set();for(let i=0;i<90&&seen.size<3;i++){seen.add((await p.locator(".board1:not(.off) b").first().innerText()).replace(/\s/g,""));await w(2000)}ok('takes turns: '+[...seen],['本の検索','予約の順番',LONG].every(n=>seen.has(n)))}
else ok('nobody works',await p.evaluate(()=>[...document.querySelectorAll('.six button')].every(e=>e.dataset.look!=='play')));
for(const[n,t]of[[2,'プロダクト'],[3,'作り方'],[1,'セッション'],[2,'プロダクト']]){await tab(n);const r=await place();ok(t+' is shown',await now()===t);ok(t+' moved the tabs',Math.abs(r.y-at0.y)<1&&Math.abs(r.x-at0.x)<1&&Math.abs(r.width-at0.width)<1);await fits(t)}
// The backlog: the one who takes the status is the one at work.
const s=p.locator('.strip>button');for(const[i,who]of[[0,'jam'],[1,'mix'],[2,'flow'],[3,'live']]){await s.nth(i).click();await w(200);const c=await p.evaluate(()=>[...document.querySelectorAll('.strip .stage1 .bd')].map(e=>e.getAttribute('class').match(/m-(\w+)/)[1]).join());ok(`${who} at ${i}: ${c}`,c===who)}
await p.click('.voice button');await w(200);ok('dig at the wishes',await p.locator('.rider .m-dig').count()===1);await s.nth(1).click();await w(200);
// Back to the tab an item was opened from.
const id=busy?'P-96':'P-92';await p.click(`.tickets [data-id="${id}"]`);await w();ok('named: '+await p.innerText('.back'),(await p.innerText('.back')).includes('プロダクトに戻る'));await p.click('.back');await w();ok('back on the backlog',await now()==='プロダクト');
await p.click('.door button');await w();ok('the cloud leads to the session',await now()==='セッション'&&await p.locator('.back').count()===0);
if(busy){await p.click('[data-work="P-94"] .act');await w();ok('named: '+await p.innerText('.back'),(await p.innerText('.back')).includes('セッションに戻る'));await p.click('.back');await w();ok('back on the session',await now()==='セッション')}
await p.click('.hist1');await w();ok('history: '+await p.innerText('.back'),(await p.innerText('.back')).includes('セッションに戻る'));await p.click('.back');await w();ok('back from the history',await now()==='セッション');
// Loaded again, the tab stays; opened anew, the session comes first.
await tab(2);await p.reload();await w(3000);await p.waitForSelector('.ask,.nextbar');ok('loaded again: '+await now(),await now()==='プロダクト');await w(200);await p.close();p=await ready();await w(3000);await p.waitForSelector('.ask,.nextbar');ok('opened anew: '+await now(),await now()==='セッション');
}catch(e){bad++;console.log('ERR tabs',W,busy,e.message.split('\n').slice(0,4).join(' '))}await x.close()}}));
console.log(bad?bad+' bad':'ok');await b.close();process.exit(bad?1:0)});
