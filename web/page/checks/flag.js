console.log('FAIL 試行：わざと不合格にする');process.exit(1);
// An achieved goal: the way leads to the flag, the character stands right beside it, and the button below keeps its distance. flag.js [BUILD]
const{chromium}=require('playwright');const fs=require('fs');const R=process.argv[2]||require('./at').OUT,src=fs.readFileSync(__dirname+'/zero.js','utf8'),K=require('./at').DATA;
const D0={};for(const c of fs.readdirSync(K))D0[c]=Object.fromEntries(fs.readdirSync(K+c).map(f=>[f.slice(0,-5),JSON.parse(fs.readFileSync(K+c+'/'+f))]));
const cut=src.slice(src.indexOf('const stub=')+11,src.indexOf('await Promise.all')).trim().replace(/;$/,''),stub=D=>cut.replace('window.D=D;',()=>`Object.assign(D,${JSON.stringify(D)});window.D=D;`);
(async()=>{const s=require('http').createServer((q,s)=>{if(q.url!=='/'){s.statusCode=404;return s.end()}s.setHeader('content-type','text/html');s.end(fs.readFileSync(R+'/index.html'))}).listen(0);await new Promise(d=>s.on('listening',d));const b=await chromium.launch();
await Promise.all([320,390,820,1180].flatMap(W=>[1,2,3,4,5].map(async n=>{const ok=(t,v,x='')=>console.log(v?'ok':'NG',W,n,t,v?'':x),p=await b.newPage({viewport:{width:W,height:820}});p.setDefaultTimeout(15000);p.on('pageerror',e=>console.log('ERR',W,n,e.message));
const t=Date.now(),conds=Array.from({length:n},(_,i)=>({name:'条件'+(i+1),items:[]})),D={...D0,goals:{...D0.goals,product:{...D0.goals.product,next:null,lack:null,conds,done:t}},doing:{...D0.doing,product:{steps:['要望の確認','案の作成','画面に追加'],step:0,at:t,beat:t}}};
try{await p.addInitScript('('+stub(D)+')(false)');await p.goto(`http://localhost:${s.address().port}/`);await p.locator('button:has-text("次のゴール案")').first().click();await p.locator('.latest .flag').waitFor();await p.waitForTimeout(700);
const m=await p.evaluate(()=>{const q=s=>document.querySelector('.latest '+s).getBoundingClientRect(),d=q('.walker'),pole=q('.flag path'),card=q('.reached'),f=q('.flag'),g=q('.goal'),u=q('.undo');return{gap:pole.left-d.right,inside:f.right<=card.right,air:u.top-g.bottom}});
ok('the character stands beside the flag',m.gap>=-4&&m.gap<=8,JSON.stringify(m));ok('the flag is inside the card',m.inside);ok('the button keeps its distance',m.air>=12,JSON.stringify(m))}catch(e){console.log('NG',W,n,e.message.slice(0,300))}await p.close()})));
console.log('flag done');await b.close();s.close()})()
