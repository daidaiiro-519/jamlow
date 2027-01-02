// The same presses on the page and in the app for the PC, on the same data: what is stored, the history and the status shown must be the same (P-40).
const{chromium}=require('playwright'),{execFileSync:run}=require('child_process'),fs=require('fs'),os=require('os'),path=require('path');const at=require('./at'),R=at.OUT,src=fs.readFileSync(__dirname+'/zero.js','utf8');
const T=fs.mkdtempSync(path.join(os.tmpdir(),'both-')),app=path.join(T,'jamlow'+(process.platform==='win32'?'.exe':'')),C=['items','plans','answers','runs','mixes','order','goals','wishes','events','doing'];
run('go',['build','-o',app,'./cmd/local'],{cwd:path.join(__dirname,'../../..')});
const env={...process.env,HOME:T,USERPROFILE:T,CLAUDE_PROJECT_DIR:path.join(T,'project'),CLAUDE_CODE_SESSION_ID:''};fs.mkdirSync(env.CLAUDE_PROJECT_DIR);run(app,['connect','--page','https://claude.ai/artifact/test'],{env});
const D={};for(const c of C){D[c]={};const d=path.join(at.DATA,c);if(fs.existsSync(d))for(const f of fs.readdirSync(d))if(f.endsWith('.json'))D[c][f.slice(0,-5)]=JSON.parse(fs.readFileSync(path.join(d,f),'utf8'))}
const plan={ask:'両方で操作するアイテム',trouble:'x',art:9,accept:[{name:'表示する',given:'a',do:'b',see:'c'}],answers:[{name:'案A',out:'o',said:'案Aにする',picture:'<p>A</p>'}]};
D.plans['P-91']=plan;D.items['P-91']={title:plan.ask,kind:'product',trouble:'x',rank:'r',art:9,at:9,madeAt:9,seen:10,from:[]};
const v={};for(const c of C)for(const id in D[c])v[c+'/'+id]=1;
const files=()=>C.map(c=>{const f=path.join(T,c);fs.writeFileSync(f,Object.entries(D[c]).map(([id,data])=>JSON.stringify({id,data,version:v[c+'/'+id]})).join('\n'));return c+'='+f});
const ask=(...a)=>require('./answer')(app,a,{env,maxBuffer:1e8});
// The database: a document that exists is only written on the version that was read, and an update is merged into the objects it holds.
const merge=(a,b)=>{const m={...a};for(const k in b)m[k]=[a?.[k],b[k]].every(x=>x&&typeof x==='object'&&!Array.isArray(x))?merge(a[k],b[k]):b[k];return m};
const store=ws=>{for(const w of ws)if((v[w.path]??0)!==(w.ifVersion??0))return false;for(const w of ws){const[c,id]=w.path.split('/');if(w.op==='delete'){delete D[c][id];delete v[w.path];continue}D[c][id]=w.op==='set'?w.data:merge(D[c][id],w.data);v[w.path]=(v[w.path]??0)+1}return true};
const file=(n,x)=>{const f=path.join(T,n+'.json');fs.writeFileSync(f,JSON.stringify(x));return f};
const press=p=>{const r=ask('press','--press',file('press',p),'--files',...files());if(r.refused)console.log('FAIL both refused',p.what??p.do,r.refused);return r.writes};
const claude=x=>store([{op:'update',path:'answers/P-91',ifVersion:v['answers/P-91'],data:x}]);
// What an event says happened: when and from where differ between the two.
const told=e=>Object.entries(e?.list??{}).sort(([a],[b])=>a<b?-1:1).map(([,x])=>`${x.kind} ${x.from??''}>${x.to??''}`).join('、');
// The zone is that of the person, which only the page knows.
const flat=(o,t)=>JSON.stringify(o,(k,v)=>['zone','at','since','t','seen','build','doneAt','madeAt'].includes(k)?undefined:v===null?undefined:v&&typeof v==='object'&&!Array.isArray(v)?Object.fromEntries(Object.entries(v).sort()):v);
require('http').createServer((q,s)=>{s.setHeader('content-type',q.url=='/'?'text/html':'application/octet-stream');try{s.end(fs.readFileSync(R+(q.url=='/'?'/index.html':q.url)))}catch{s.statusCode=404;s.end()}}).listen(8329,async()=>{const b=await chromium.launch(),given=JSON.stringify(D),done=[];
const base=src.slice(src.indexOf('const stub=')+11,src.indexOf('await Promise.all')).trim().replace(/;$/,'').replace('window.D=D;',()=>`Object.assign(D,${given});D.talk={};window.D=D;`);
const p=await b.newPage({viewport:{width:390,height:760}});p.setDefaultTimeout(15000);require('./at').tabs(p);p.on('pageerror',e=>console.log('ERR both',e.message));await p.addInitScript('('+base+')(false)');
const w=t=>p.waitForTimeout(t??400);
const same=async name=>{await w();const there=await p.evaluate(()=>({answers:D.answers,items:D.items,order:D.order,events:D.events,goals:D.goals,mixes:D.mixes})),status=(await p.locator('.fixed h2 i').first().innerText()).trim(),i=ask('list','--ids','P-91','--files',...files()).items[0];
 for(const c of Object.keys(there))if(c!=='events'&&flat(there[c]??{})!==flat(D[c]))console.log('FAIL both',name,c,flat(there[c]['P-91']??{}),flat(D[c]['P-91']??{}));
 if(status!==(i.state?`${i.status}・${i.state.split('：')[0]}`:i.status))console.log('FAIL both',name,'status',status,i.status,i.state);
 const[pe,ae]=[there.events?.['P-91'],D.events?.['P-91']];if(!ae||told(pe)!==told(ae)||pe.pending||ae.pending)console.log('FAIL both',name,'events',told(pe),'/',told(ae));
 if(Object.keys(ae?.list??{}).length!==i.log.length)console.log('FAIL both',name,'history',i.log.length);
 done.push(name+'：'+i.status)};
const claudeBoth=async x=>{claude(x);await p.evaluate(x=>claudeWrites('P-91',x),x);if(x.state==='check')D.runs['P-91']=await p.evaluate(()=>D.runs['P-91']);await w()};
// One operation of Claude for each step is all there is: what it wrote is shown to the page as it is.
const work=async(want,x,result)=>{const r=ask('work','--work',file('work',x),...(result?['--result',file('result',result)]:[]),'--files',...files(),'product=');if(r.refused||!store(r.writes))console.log('FAIL both work',x.do,r.refused);await p.evaluate(([d,a,r,i,e])=>{D.doing=d;D.runs=r;D.items=i;D.events=e;claudeWrites('P-91',a)},[D.doing,D.answers['P-91'],D.runs,D.items,D.events]);await same(want);
 const shown=(await p.locator('.doing li.cur').first().innerText().catch(()=>'')).trim();if(shown!==want)console.log('FAIL both work',want,shown)};
try{await p.goto('http://localhost:8329/');await p.waitForSelector('.ask,.nextbar');await p.click('button[data-id]:has-text("両方で操作するアイテム")');await w();
await p.locator('.deck .go').last().click();await w(200);await p.locator('.sheet .go').last().click();store(press({do:'adopt',id:'P-91',name:'案A'}));await same('採用');
await work('設計',{do:'begin',id:'P-91'});await work('実装',{do:'next',id:'P-91'});await work('検証',{do:'next',id:'P-91'});await work('',{do:'finish',id:'P-91'},{list:[{accept:0,label:'操作',act:'開く',want:'c',got:'c',at:1800000000000,by:'確認',view:{alt:'開いた結果',draw:{rows:[{name:'画面',mark:'ok',state:'c'}]}},points:[{text:'画面にcが表示される',line:0}],blind:{got:'画面にcが表示される',at:1800000000000,edge:1800000000000}}],inside:{parts:['page'],how:[{name:'画面',note:'cを表示する'}],tech:[],made:[{name:'画面',note:'cの表示'}],principles:[{name:'必要な分だけを、使える単位で作る',how:'1つの操作だけにした'}]}});
await claudeBoth({state:'check',step:2,doneAt:6,note:''});
await p.click('button:has-text("確認を始める")');await w(250);await p.click('.walk .acts .sub');await w(200);await p.fill('.walk textarea','文字が小さい');await p.click('.walk .acts .sub');store(press({do:'step',id:'P-91',what:'refuse',text:'条件1「表示する」を満たしていない。\n要望：文字が小さい'}));await same('差し戻し');
await claudeBoth({state:'check',step:2,doneAt:7,note:'',miss:''});
await at.walk(p);await p.click('.walk .acts .main');store(press({do:'step',id:'P-91',what:'accept'}));await same('受け入れ');
// The app decided on what it had read before; the page was faster.
await claudeBoth({state:'check'});const late=press({do:'step',id:'P-91',what:'accept'});claude({state:'redo',miss:'画面での変更'});if(store(late)||D.answers['P-91'].miss!=='画面での変更')console.log('FAIL both a late write replaced an earlier one');
// What counts as done with the product: with every item in one scene the page shows as many as the app misses with none of them in a scene.
const scene=items=>({scenes:{list:[{name:'すべて',art:1,items}]}}),f=path.join(T,'product');fs.writeFileSync(f,JSON.stringify({id:'scenes',version:1,data:scene(['P-9999']).scenes}));const missed=ask('list','--files',...files(),'product='+f).unplaced??[];
await p.evaluate(([d,s])=>{Object.assign(D,d);D.product=s;claudeWrites('P-91',{})},[D,scene(Object.keys(D.items))]);await w();if(await p.locator('.back').count())await p.locator('.back').first().click();await p.locator('.map1').click();await w();const shows=parseInt((await p.locator('.scenes h2 small').innerText()).replace(/\D+/,''));if(!missed.length||shows!==missed.length)console.log('FAIL both scenes',shows,missed.length);done.push('できること：'+shows);
}catch(e){console.log('FAIL both',e.message.split('\n').slice(0,3).join(' '))}
fs.rmSync(T,{recursive:true,force:true});console.log('both done',done.join('、'));process.exit()})
