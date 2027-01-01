// A link opens one screen (JP-96): #P-45 an item, #goal-harness a goal, both when the page opens and while it is open. link.js
const{chromium}=require('playwright'),fs=require('fs'),{OUT:R,DATA:K}=require('./at'),src=fs.readFileSync(__dirname+'/zero.js','utf8'),D={};
for(const c of fs.readdirSync(K)){D[c]={};for(const f of fs.readdirSync(K+c))D[c][f.slice(0,-5)]=JSON.parse(fs.readFileSync(K+c+'/'+f))}
const stub=src.slice(src.indexOf('const stub=')+11,src.indexOf('await Promise.all')).trim().replace(/;$/,'').replace("localStorage.setItem('jamlow.spot'","localStorage.getItem('jamlow.spot')||localStorage.setItem('jamlow.spot'").replace('window.D=D;',()=>`Object.assign(D,${JSON.stringify(D)});window.D=D;`);
let bad=0;
require('http').createServer((q,s)=>{s.setHeader('content-type',q.url=='/'?'text/html':'application/octet-stream');try{s.end(fs.readFileSync(R+(q.url=='/'?'/index.html':q.url)))}catch{s.statusCode=404;s.end()}}).listen(8437,async()=>{const b=await chromium.launch(),at='http://localhost:8437/';
await Promise.all([320,390,1180].map(async W=>{const x=await b.newContext({viewport:{width:W,height:820}});
const ok=(t,v)=>{if(!v){bad++;console.log('FAIL link',W,t)}};
const open=async hash=>{const p=await x.newPage();p.setDefaultTimeout(9000);p.on('pageerror',e=>{bad++;console.log('ERR link',W,e.message)});await p.addInitScript('('+stub+')(false)');await p.goto(at+hash);await p.waitForFunction(()=>!document.getElementById('start'));return p};
const h1=p=>p.locator('h1').first().innerText().catch(()=>''),home=p=>p.locator('.brand').count().then(n=>n===1),title=(p,id)=>p.evaluate(id=>D.plans[id]?.ask??D.items[id].title,id),to=async(p,hash)=>{await p.evaluate(h=>{location.hash=h},hash);await p.waitForTimeout(400)};
try{
// 1. The page opens at the item itself, whatever was open before, and the home is one step back.
let p=await open('#P-45');ok('opens the item: '+await h1(p),(await h1(p)).includes(await title(p,'P-45'))&&!await home(p));ok('the name is taken away',await p.evaluate(()=>location.hash==='')); await p.screenshot({path:`/tmp/li${W}-item.png`});
// 2. The next link while it is open, also to the same item after another screen.
await to(p,'#P-46');ok('opens the next: '+await h1(p),(await h1(p)).includes(await title(p,'P-46')));
await p.locator('.back').first().click();await p.waitForTimeout(300);ok('back leads home',await home(p));await to(p,'#P-46');ok('the same link works again',(await h1(p)).includes(await title(p,'P-46')));
await p.locator('.book:has-text("原則")').first().click();await p.waitForTimeout(300);const book=await p.locator('#app').innerText();await to(p,'#P-46');ok('leaves the principles',(await p.locator('#app').innerText())!==book&&(await h1(p)).includes(await title(p,'P-46')));
// 3. A link comes before the place where the person was.
await p.waitForTimeout(500);await p.goto('about:blank');await p.goto(at+'#P-45');await p.waitForFunction(()=>!document.getElementById('start'));ok('before the last place: '+await h1(p),(await h1(p)).includes(await title(p,'P-45')));
// 4. The goals and the session.
await to(p,'#goal-harness');ok('the goal: '+await h1(p),!await home(p)&&/作り方|ハーネス/.test(await p.locator('#app').innerText()));await to(p,'#goal-product');const g=await p.locator('#app').innerText();ok('the other goal',!await home(p)&&g.includes(await p.evaluate(()=>D.goals.product.text.slice(0,12))));await to(p,'#session');ok('the session',await p.locator('.hall .six button').count()>0);
// 5. What is no item leads home; anything else in the address is left alone.
await to(p,'#P-999');ok('an unknown item leads home',await home(p));await to(p,'#P-45');await to(p,'#%E0%A4%A');ok('another name does nothing',(await h1(p)).includes(await title(p,'P-45')));await p.close();
// 6. The link to an item that was accepted meanwhile shows it as completed, without the press.
p=await open('');await p.evaluate(()=>{D.answers['P-45']={...D.answers['P-45'],state:'done',doneAt:Date.now()};claudeWrites('P-46',{})});await p.waitForTimeout(300);await to(p,'#P-45');const t=await p.locator('#app').innerText();
ok('completed',t.includes('完了')&&await p.locator('button:visible').filter({hasText:/確認を始める|^受け入れる$|この案を採用/}).count()===0);await p.screenshot({path:`/tmp/li${W}-done.png`});
// 7. The link while the conditions are being checked leaves the check; the same item stays as it is.
await p.evaluate(()=>claudeWrites('P-45',{state:'check',step:2,doneAt:null}));await p.waitForTimeout(300);await p.locator('button:has-text("確認を始める")').click();await p.waitForTimeout(300);await to(p,'#P-46');ok('leaves the check',await p.locator('.walk').count()===0&&(await h1(p)).includes(await title(p,'P-46')));
}catch(e){bad++;console.log('ERR link',W,e.message.split('\n').slice(0,4).join(' '))}await x.close()}));
console.log(bad?bad+' FAILED':'link ok');await b.close();process.exit(bad?1:0)})
