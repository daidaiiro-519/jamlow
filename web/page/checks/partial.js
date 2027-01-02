// The database may answer first with a part of a collection, or with what the device kept, and with the whole later. The page waits for the whole, and never ends as an empty screen.
// node partial.js [BUILD]; pictures in /tmp/pa-*.png
const{chromium}=require('playwright'),http=require('http'),fs=require('fs');
const{OUT,DATA:K}=require('./at'),R=process.argv[2]||OUT,D={};
for(const c of fs.readdirSync(K)){D[c]={};for(const f of fs.readdirSync(K+c))D[c][f.slice(0,-5)]=JSON.parse(fs.readFileSync(K+c+'/'+f))}
const src=fs.readFileSync(__dirname+'/zero.js','utf8'),was='onSnapshot:f=>{cbs.push([c,f]);emit()}';
let stub=src.slice(src.indexOf('const stub=')+11,src.indexOf('await Promise.all')).trim().replace(/;$/,'').replace('window.D=D;',()=>`Object.assign(D,${JSON.stringify(D)});window.D=D;`);
if(!stub.includes(was))throw Error('stub');
// PART: {c: collection or *, n: how many documents come first, ms: when the whole follows (0 = never, held = once window.WHOLE is set, so that a slow machine can't miss what shows before), told: whether the database says that it is a part}
stub=stub.replace(was,`onSnapshot:f=>{const m=window.PART,s=(n,part)=>f({docs:Object.entries(D[c]??{}).slice(0,n).map(([id,d])=>({id,data:()=>d})),metadata:{fromCache:part}}),all=()=>{cbs.push([c,f]);s(1e9,false)};if(m.c!==c&&m.c!=='*')return all();s(m.n,m.told);if(m.ms==='held'){const t=setInterval(()=>{if(window.WHOLE){clearInterval(t);all()}},20)}else if(m.ms)setTimeout(all,m.ms)}`);
let bad=0;const ok=(n,v,x='')=>{if(!v)bad++;console.log(v?'ok  ':'FAIL',n,v?'':x)};
http.createServer((q,s)=>{const u=q.url=='/'?'/index.html':q.url;s.setHeader('content-type',u.endsWith('html')?'text/html':'application/octet-stream');try{s.end(fs.readFileSync(R+u))}catch{s.statusCode=404;s.end()}}).listen(0,async function(){
 const at=`http://localhost:${this.address().port}/`,b=await chromium.launch();
 // Every page sees the same moment: how long nothing was stored is told in hours, and one that passes between two pages would look like a difference.
 const now=Date.now(),open=async(part,before)=>{const p=await b.newPage({viewport:{width:390,height:760}}),errs=[];await p.clock.setFixedTime(now);p.on('pageerror',e=>errs.push(e.message));p.on('console',m=>m.type()==='error'&&!m.text().includes('404')&&errs.push(m.text()));await p.addInitScript('('+stub+')(false)');await p.addInitScript(`window.PART=${JSON.stringify(part)}`);if(before)await p.addInitScript(before);await p.goto(at);return[p,errs]};
 const shown=(p,ms=9000)=>p.waitForFunction(()=>!document.getElementById('start'),null,{timeout:ms}).then(()=>true,()=>false),text=async p=>(await p.locator('#app').innerText()).replace(/^更新 \d+件\n/m,''); // what came late is also announced as 更新
 const [ref]=await open({c:'none'});await shown(ref);const right=await text(ref);await ref.close();ok('the home has its content',right.length>200);
 const told=async(c,n)=>{const[p,errs]=await open({c,n,ms:'held',told:true}),name=`${c} ${n?'a part':'nothing'} first`;await p.waitForTimeout(900);ok(name+': still loading',await p.locator('#start').count()===1);await p.evaluate(()=>{window.WHOLE=true});ok(name+': then the whole home',await shown(p)&&await text(p)===right,(await text(p)).slice(0,80));ok(name+': no error',!errs.length,errs[0]);await p.close()};
 // Where the database does not say so, the page shows what it has and puts the rest in when it comes.
 const untold=async(c,n)=>{const[p,errs]=await open({c,n,ms:2500,told:false}),name=`${c} ${n?'a part':'nothing'}, not told`;await shown(p);ok(name+': something is there',(await text(p)).length>60,await text(p));await p.waitForTimeout(3000);ok(name+': then the whole home',await text(p)===right,(await text(p)).slice(0,80));ok(name+': no error',!errs.length,errs[0]);await p.close()};
 const jobs=['plans','items','answers','runs','*'].flatMap(c=>[()=>told(c,0),()=>told(c,2)]);
 jobs.push(()=>untold('plans',0),()=>untold('plans',2),
  async()=>{const[p]=await open({c:'plans',n:9,ms:0,told:true});ok('the whole never comes: shown with what there is',await shown(p,14000));ok('the whole never comes: something is there',(await text(p)).length>60);await p.close()},
  async()=>{const[p]=await open({c:'none'},()=>{localStorage.setItem('jamlow.spot',JSON.stringify({open:'P-46',kind:'product',y:0,at:Date.now()}))});await shown(p);await p.evaluate(()=>{Date.prototype.toLocaleString=Array.prototype.findLast=Array.prototype.flatMap=()=>{throw Error('made up')};claudeWrites('P-46',{log:[{at:1,said:'受け入れ',reason:'x'}]})});await p.waitForTimeout(700);
   ok('showing fails: the reason and the button',(await p.locator('#start').innerText().catch(()=>'')).includes('表示できませんでした')&&await p.locator('#start button').isVisible());await p.screenshot({path:'/tmp/pa-fail.png'});await p.evaluate(()=>{});ok('showing fails: the place is forgotten',await p.evaluate(()=>!localStorage.getItem('jamlow.spot')));await p.locator('#start button').click();ok('showing fails: the button opens the home again',await shown(p));await p.close()});
 await Promise.all(Array.from({length:4},async()=>{for(let j;j=jobs.shift();)await j().catch(e=>ok(e.message,false))}));
 await b.close();console.log(bad?bad+' FAILED':'all ok');process.exit(bad?1:0)})
