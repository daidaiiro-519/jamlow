const{chromium}=require('playwright');const http=require('http'),fs=require('fs');const R=require('./at').OUT;
http.createServer((q,s)=>{const u=q.url=='/'?'/index.html':q.url;s.setHeader('content-type',u.endsWith('html')?'text/html':'application/octet-stream');try{s.end(fs.readFileSync(R+u))}catch{s.statusCode=404;s.end()}}).listen(8199,async()=>{const b=await chromium.launch();
const src=fs.readFileSync(__dirname+'/zero.js','utf8');let stub=src.slice(src.indexOf('const stub=')+11,src.indexOf('await Promise.all')).trim().replace(/;$/,'').replace('order:{}','talk:{},order:{}');
for(const w of [390,360]){const p=await b.newPage({viewport:{width:w,height:760}});p.setDefaultTimeout(15000);p.on('pageerror',e=>console.log('ERR',e.message));await p.addInitScript('('+stub+')(false)');let n=0;
const s=async()=>{await p.waitForTimeout(400);if(await p.evaluate(()=>document.documentElement.scrollWidth>innerWidth))console.log('WIDE',w,n);await p.screenshot({path:`/tmp/k${w}-${n++}.png`})};
const wr=(d)=>p.evaluate(d=>{const k=Object.keys(D.talk).at(-1);if(d.item){D.items['P-09']={title:'決定した日で探す方法',kind:'product',trouble:'確認用',rank:'確認用',at:1,art:5,from:[]}}delete d.item;D.talk[k]={...D.talk[k],...d};claudeWrites('P-02',{})},d);
await p.goto('http://localhost:8199/');await p.waitForSelector('[data-id]');await s();
await p.click('.ask,.nextbar .dinob');await s();await p.fill('.talk textarea','日付でも決定を探したい\n24日の分をまとめて見たい');await p.click('[aria-label=送信]');await s();
await p.click('.talk .head button');await s();await wr({got:1,reply:'要望に追加しました。\n順番は、一覧で変更できます。',items:['P-09'],item:1});await s();await p.click('.bell');await s();await p.click('.one.fresh button');await s();
await p.click('.talk .head button');await p.click('[data-id] >> nth=0');await s();await p.click('.ask,.dinob');await s();await p.fill('.talk textarea','これは無料？');await p.click('[aria-label=送信]');await p.waitForTimeout(300);
if(w==390)console.log(await p.evaluate(()=>[sentTexts,JSON.stringify(D.talk)]));await p.keyboard.press('Escape');await p.waitForTimeout(200);console.log('closed',await p.locator('.talk').count(),await p.locator('h1').first().textContent());await p.close()}
await b.close();process.exit()})
