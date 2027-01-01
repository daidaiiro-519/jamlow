// The status shown must follow only from what is stored: adopted = 実装待ち, started = 実装中, accepted = 完了. Reads nothing from the wording of a plan.
const{chromium}=require('playwright');const fs=require('fs');const R=require('./at').OUT,src=fs.readFileSync(__dirname+'/zero.js','utf8');
const DATA=require('./at').DATA,names=Object.fromEntries(['P-08','P-09','P-10','P-11','P-12','P-13','P-14','P-15','P-16'].map(id=>[id,JSON.parse(fs.readFileSync(DATA+'plans/'+id+'.json')).answers[0].name]));
const cases=[['実装待ち','working',0],['実装中','working',1],['受け入れ待ち','check',2],['完了','done',2]];
require('http').createServer((q,s)=>{s.setHeader('content-type',q.url=='/'?'text/html':'application/octet-stream');try{s.end(fs.readFileSync(R+(q.url=='/'?'/index.html':q.url)))}catch{s.statusCode=404;s.end()}}).listen(8299,async()=>{const b=await chromium.launch();
await Promise.all(cases.map(async([want,state,step],n)=>{const base=src.slice(src.indexOf('const stub=')+11,src.indexOf('await Promise.all')).trim().replace(/;$/,'').replace('window.D=D;',`D.talk={};D.answers={};D.items={};for(const[i,a]of Object.entries(${JSON.stringify(names)})){D.items[i]={title:i,kind:'product',trouble:'x',rank:'r',art:9,at:9,madeAt:9,seen:10,from:[]};D.answers[i]={answer:a,at:Date.now(),state:'${state}',step:${step},note:'',log:[]};D.runs={...D.runs,[i]:{list:D.plans[i].accept.map((c,n)=>({accept:n,label:'操作',act:'画面を開く',want:c.see,got:c.see,at:1,by:'確認'}))}}};window.D=D;`);
const p=await b.newPage({viewport:{width:390,height:760}});p.setDefaultTimeout(15000);p.on('pageerror',e=>console.log('ERR status',e.message));await p.addInitScript('('+base+')(false)');
try{for(const id of Object.keys(names)){await p.goto('http://localhost:8299/');await p.waitForSelector('.ask,.nextbar');await p.waitForTimeout(150);if(id==='P-08')await p.screenshot({path:`/tmp/status${n}.png`,fullPage:true});
 const more=p.locator('button',{hasText:'すべて表示'});if(await more.count())await more.click();
 const got=await p.evaluate(()=>[...document.querySelectorAll('h2.group')].map(h=>h.childNodes.length&&h.innerText.replace(/\d+件/,'').trim()));
 if(!got.includes(want)||got.some(g=>['実装待ち','実装中','受け入れ待ち'].includes(g)&&g!==want))console.log('FAIL status',want,got.join('|'));
 if(new Set(got).size!==got.length)console.log('FAIL status heading twice',got.join('|')); // the next item stands in the list of its status, not under a heading of its own
 break}
 if(n===0){const t=await p.locator('.tickets .ticket').count();if(t!==9)console.log('FAIL status count',t)}
}catch(e){console.log('FAIL status',want,e.message.slice(0,200))}}));console.log('status done');await b.close();process.exit()})
