// When adopted work begins (JP-91): what it waits for stands on the home, an acceptance asks Claude for all of the work it lets begin, side by side, what nobody has begun after ten minutes is said and can be asked for, and what nothing else decides is asked of the person. start.js
const{chromium}=require('playwright'),fs=require('fs'),R=require('./at').OUT,src=fs.readFileSync(__dirname+'/zero.js','utf8');
const T=1800000000000,M=60000,names={'P-91':'貸出の公開','P-92':'予約の受付','P-93':'使い方の説明','P-94':'棚の地図','P-95':'読書の記録'};
const plan=ask=>({ask,trouble:'x',art:9,pick:{name:'案A',why:'w'},accept:[{name:'表示する',given:'a',do:'b',see:'c'}],answers:[{name:'案A',out:'o',said:'案Aにする',picture:'<p>A</p>'},{name:'案B',out:'o',said:'案Bにする',picture:'<p>B</p>'}]});
const item=(id,more)=>({title:names[id],kind:'product',trouble:'x',rank:'r',art:9,at:1,madeAt:1,seen:T*2,from:[],...more}),sent=(state,ago,step=0)=>({answer:'案A',at:T-ago*M,state,step,seen:T*2,log:[]});
const E={goals:{},wishes:{},doing:{},plans:Object.fromEntries(Object.entries(names).map(([k,t])=>[k,plan(t)])),
 items:{'P-91':item('P-91'),'P-92':item('P-92',{after:['P-91']}),'P-93':item('P-93',{after:['P-91']}),'P-94':item('P-94'),'P-95':item('P-95',{after:['P-91'],until:'試す人が決まったら、「開始する」を押してください。'})},
 answers:{'P-91':sent('check',90,2),'P-92':sent('working',2200),'P-93':sent('working',60),'P-94':sent('working',1),'P-95':sent('working',60)},runs:{'P-91':{list:[{accept:0,label:'操作',act:'開く',want:'c',got:'c',at:1,by:'確認'}]}}};
const stub=src.slice(src.indexOf('const stub=')+11,src.indexOf('await Promise.all')).trim().replace(/;$/,'').replace('window.D=D;',()=>`const E=${JSON.stringify(E)};for(const c in D)if(!['goals','product'].includes(c))D[c]={};for(const c in E)D[c]=E[c];D.talk={};D.mixes={};D.order={now:{ids:[]}};window.D=D;`);
let bad=0;
require('http').createServer((q,s)=>{s.setHeader('content-type',q.url=='/'?'text/html':'application/octet-stream');try{s.end(fs.readFileSync(R+(q.url=='/'?'/index.html':q.url)))}catch{s.statusCode=404;s.end()}}).listen(8433,async()=>{const b=await chromium.launch();
await Promise.all([320,390,1180].map(async W=>{const p=await b.newPage({viewport:{width:W,height:820}});p.setDefaultTimeout(9000);p.on('pageerror',e=>{bad++;console.log('ERR start',W,e.message)});await p.clock.install({time:T});await p.addInitScript('('+stub+')(false)');
const ok=(t,v)=>{if(!v){bad++;console.log('FAIL start',W,t)}},w=async t=>{await p.clock.runFor(t??500);await p.waitForTimeout(80)},text=q=>p.locator(q).first().innerText().then(t=>t.replace(/\s+/g,' ')).catch(()=>''),n=q=>p.locator(q).count(),told=()=>p.evaluate(()=>sentTexts.at(-1));
const shot=async name=>{await w();ok('width '+name,await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));await p.screenshot({path:`/tmp/st${W}-${name}.png`,fullPage:true})};
const change=async(f,x)=>{await p.evaluate(f,x);await p.evaluate(()=>claudeWrites('P-94',{}));await w()},tab=async i=>{await p.locator('.strip>button').nth(i).click();await w(150)},row=id=>text(`.tickets [data-id="${id}"]`);
const home=async()=>{if(await n('.back'))await p.click('.back');else if(await n('.session'))await p.click('.kinds button:nth-child(2)');await w()},session=async()=>{await p.click('.door button');await w();if(await n('.quiet.more1'))await p.locator('.quiet.more1').first().click();await w();const r=await p.locator('div.ticket').evaluateAll(l=>Object.fromEntries(l.map(e=>[e.dataset.work,e.innerText.replace(/\s+/g,' ')])));await home();return r};
/** What Claude stores with \`begin\`. */
const begin=ids=>change(ids=>{for(const id of ids){D.doing={...D.doing,[id]:{steps:['設計','実装','検証'],step:0,at:Date.now(),beat:Date.now()}};D.answers[id]={...D.answers[id],step:1}}},ids);
try{await p.goto('http://localhost:8433/');await w(3000);await p.waitForSelector('.ask,.nextbar');
// 1. What each waits for, by the name of the item; the one that waits is not said to have stopped, however long ago it was adopted.
await tab(1);if(!await n('.tickets [data-id="P-92"]'))for(let i=0;i<5&&!await n('.tickets [data-id="P-92"]');i++)await tab(i);
for(const id of['P-92','P-93','P-95'])ok(id+' waits: '+await row(id),(await row(id)).includes('「貸出の公開」の完了後に開始')&&(await row(id)).includes('待機中：'));ok('just adopted: '+await row('P-94'),/待機中：これから実装を開始$/.test(await row('P-94')));await shot('waits');
await p.click('.tickets [data-id="P-92"]');await w();ok('on the item: '+await text('.stage'),(await text('.stage')).includes('「貸出の公開」の完了後に開始'));await home();
{const r=await session();ok('session: '+r['P-92'],r['P-92'].includes('「貸出の公開」の完了後に開始'))}
// 2. Ten minutes without a beginning: it is said, and can be asked for from the home.
await w(11*M);ok('not begun: '+await row('P-94'),/停止中：これから実装を開始・1[12]分間、更新なし/.test(await row('P-94'))&&await n('.begin button')===1);await shot('late');await change(()=>{D.wishes={'W-9':{said:'色を変えてほしい',at:Date.now(),of:'P-94'}}});ok('held by a wish: '+await row('P-94'),/待機中：/.test(await row('P-94'))&&await n('.begin')===0);await change(()=>{D.wishes={}});{const r=await session();ok('session late: '+r['P-94'],/これから実装を開始・1[12]分間、更新なし 開始を依頼$/.test(r['P-94']))}
await p.click('.begin button');await w();ok('asked: '+await told(),(await told())==='「棚の地図」の実装を開始してください。'&&await n('.begin button')===0&&(await text('.begin'))==='開始を依頼しました');await shot('asked');
await begin(['P-94']);ok('begun: '+await row('P-94'),/設計・たった今更新/.test(await row('P-94'))&&await n('.begin')===0&&await p.evaluate(()=>D.answers['P-94'].step===1));
// 3. The acceptance asks for all that it lets begin, in one message.
await p.locator('[data-id="P-91"]').first().click();await w();await require('./at').walk(p).catch(()=>{});await w();await p.locator('button:has-text("受け入れる")').last().click();await w(1500);
ok('both, side by side: '+await told(),(await told())==='「貸出の公開」を受け入れます。\n開始の条件がそろった2件の実装を、並行で開始してください：「予約の受付」、「使い方の説明」');
await begin(['P-92','P-93']);await home();await home();for(let i=0;i<5&&!await n('.tickets [data-id="P-92"]');i++)await tab(i);
ok('both are made: '+await p.locator('.group').allInnerTexts(),await p.evaluate(()=>[...document.querySelectorAll('.groups .lead')].some(l=>l.innerText.includes('実装')&&['P-92','P-93'].every(i=>l.nextElementSibling.querySelector(`[data-id="${i}"]`)))));await shot('both');
// 4. What nothing else decides is the person's turn, first on the home.
ok('asks: '+await text('.item.first'),/読書の記録/.test(await text('.item.first'))&&/試す人が決まったら/.test(await text('.item.first')));await p.click('.item.first');await w();await shot('asks');ok('on the item: '+await text('.hold'),/実装・操作待ち/.test(await text('.hold')));
await p.click('.nextbar .go');await w();ok('let begin: '+await told(),(await told())==='「読書の記録」の実装を開始してください。'&&await n('.nextbar')===0&&await p.evaluate(()=>!D.items['P-95'].until&&!D.items['P-95'].after.length));ok('not asked again: '+await text('.stage'),!/停止中|「開始する」/.test(await text('.stage')));await home();
// 5. Withdrawn: it would never be completed, so that the person decides.
await change(()=>{D.items={...D.items,'P-91':{...D.items['P-91'],merged:{into:'P-91',kind:'out',why:'不要',at:Date.now()}}};D.answers['P-93']={...D.answers['P-93'],step:0};const{'P-93':_,...d}=D.doing;D.doing=d});
ok('withdrawn: '+await text('.item.first'),/使い方の説明/.test(await text('.item.first'))&&/「貸出の公開」が取り下げになりました/.test(await text('.item.first')));await p.click('.item.first');await w();await shot('gone');await p.click('.nextbar .go');await w();ok('begins all the same: '+await told(),(await told())==='「使い方の説明」の実装を開始してください。');
}catch(e){bad++;console.log('ERR start',W,e.message.split('\n').slice(0,4).join(' '))}await p.close()}));
await b.close();console.log(bad?'FAIL '+bad:'ok');process.exit(bad?1:0)});
