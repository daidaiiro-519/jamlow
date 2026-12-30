// One document with a wrong value never keeps the page from being shown, and the page says nothing about it: Claude is told when it reads the data.
// Every value of one document of each collection, down to the first entry of its lists, is once of another kind and once missing, while the home, an item, the goal, the structure and the history are open.
// node malformed.js [BUILD]
const{chromium}=require('playwright'),http=require('http'),fs=require('fs');
const{OUT,DATA:K}=require('./at'),R=process.argv[2]||OUT,D={};
for(const c of fs.readdirSync(K)){D[c]={};for(const f of fs.readdirSync(K+c))D[c][f.slice(0,-5)]=JSON.parse(fs.readFileSync(K+c+'/'+f))}
const ITEM=['P-46','P-45'].find(i=>D.plans[i]),PLACES={home:'',item:ITEM,goal:'goal',structure:'structure',history:'history'},CASES=[];
const walk=(c,id,v,at)=>{if(at.length>7||!v||typeof v!=='object')return;for(const k of Array.isArray(v)?(v.length?[0]:[]):Object.keys(v)){const to=[...at,k];CASES.push([c,id,to,typeof v[k]==='string'?7:'x']);if(!Array.isArray(v))CASES.push([c,id,to]);walk(c,id,v[k],to)}};
for(const c of Object.keys(D)){const id=[ITEM,'product','structure','now'].find(i=>D[c][i])??Object.keys(D[c])[0];if(id&&c!=='shots'){walk(c,id,D[c][id],[]);CASES.push([c,id,[],'x'],[c,id,[],[]])}}
// The page is drawn again for each wrong value, so the rest of the data is kept small: a few items, and everything they name.
const KEEP=new Set([ITEM,...Object.keys(D.items).slice(-4),...CASES.map(c=>c[1])]),PART=['items','plans','answers','runs','shots','talk','wishes'];
for(const id of KEEP)for(const c of PART)for(const m of JSON.stringify(D[c][id]??'').matchAll(/"([A-Z]+-\d+|m\d+)"/g))KEEP.add(m[1]);
for(const c of PART)for(const id of Object.keys(D[c]))if(!KEEP.has(id))delete D[c][id];
const src=fs.readFileSync(__dirname+'/zero.js','utf8'),stub=src.slice(src.indexOf('const stub=')+11,src.indexOf('await Promise.all')).trim().replace(/;$/,'').replace('window.D=D;',()=>`Object.assign(D,${JSON.stringify(D)});window.D=D;`);
let bad=0;const ok=(n,v,x='')=>{if(!v)bad++;console.log(v?'ok  ':'FAIL',n,v?'':x)};
http.createServer((q,s)=>{const u=q.url=='/'?'/index.html':q.url;s.setHeader('content-type',u.endsWith('html')?'text/html':'application/octet-stream');try{s.end(fs.readFileSync(R+u))}catch{s.statusCode=404;s.end()}}).listen(0,async function(){
 const b=await chromium.launch(),jobs=Object.entries(PLACES).flatMap(([name,open])=>[0,1].map(half=>({name,open,cases:CASES.filter((_,i)=>i%2===half)}))),found={};
 await Promise.all(Array.from({length:3},async()=>{for(let j;j=jobs.shift();){
  const start=async()=>{const p=await b.newPage({viewport:{width:390,height:900}});await p.addInitScript('('+stub+')(false)');await p.addInitScript(open=>{const w=setTimeout;window.setTimeout=(f,ms,...a)=>w(f,ms===50?0:ms,...a);localStorage.setItem('jamlow.spot',JSON.stringify({open,kind:'product',y:0,at:Date.now()}));window.ERR=[];addEventListener('error',e=>ERR.push(e.message));addEventListener('unhandledrejection',e=>ERR.push(String(e.reason)))},j.open);await p.goto(`http://localhost:${this.address().port}/`);await p.waitForFunction(()=>!document.getElementById('start'),null,{timeout:15000});return p};
  let p=await start(),from=0;
  while(from<j.cases.length){const r=await p.evaluate(async cases=>{const frame=()=>new Promise(r=>{const c=new MessageChannel();setTimeout(()=>{c.port1.onmessage=r;c.port2.postMessage(0)},4)}),emit=()=>claudeWrites('none',{});
    for(let i=0;i<cases.length;i++){const[c,id,at,to]=cases[i],was=D[c][id];if(at.length){const d=structuredClone(was);let o=d;for(const k of at.slice(0,-1))o=o[k];if(to===undefined)delete o[at.at(-1)];else o[at.at(-1)]=to;D[c][id]=d}else D[c][id]=to
     emit();await frame();await frame();const text=document.getElementById('app').innerText,why=ERR[0]??(document.getElementById('start')?'the page is not shown':text.length<60?'the page is empty':/形式の(誤り|確認)/.test(text)?'the page tells about it':'');D[c][id]=was;if(why)return{i,why}}return null},j.cases.slice(from));
   if(!r)break;const[c,id,at,to]=j.cases[from+r.i];(found[j.name]??=[]).push(`${[c,id,...at].join('/')} ${to===undefined?'missing':JSON.stringify(to)}: ${r.why}`);from+=r.i+1;await p.close();p=await start()}
  await p.close()}}));
 for(const n of Object.keys(PLACES))ok(`${n}: ${CASES.length} wrong values`,!found[n],`${found[n]?.length} not shown\n     ${found[n]?.slice(0,40).join('\n     ')}`);
 await b.close();console.log(bad?bad+' FAILED':'all ok');process.exit(bad?1:0)})
