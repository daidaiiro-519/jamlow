// The session (JP-83): the way into it from home, the six who move only while the work on the stage goes on, the works that go on taking turns on the stage under a sign that says who works, each work once on a ticket, what only the person can do with a way to it, the next one taking over by itself, and what one of them does. session.js
const{chromium}=require('playwright'),fs=require('fs'),R=require('./at').OUT,src=fs.readFileSync(__dirname+'/zero.js','utf8');
const plan=ask=>({ask,trouble:'x',art:9,pick:{name:'案A',why:'w'},accept:[{name:'表示する',given:'a',do:'b',see:'c'}],answers:[{name:'案A',out:'o',said:'案Aにする',picture:'<p>A</p>',...(ask==='貸出の延長'&&{later:'予約の順番の後に開始'})},{name:'案B',out:'o',said:'案Bにする',picture:'<p>B</p>'}]});
const good=n=>({list:Array.from({length:n},(_,i)=>({accept:i,label:'操作',act:'開く',want:'c',got:'c',at:1,by:'確認'}))});
const T=1800000000000,M=60000,item=(title,kind='product')=>({title,kind,trouble:'x',rank:'r',art:9,at:1,madeAt:1,seen:T*2,from:[]}),sent=(state,step=1)=>({answer:'案A',at:T-60*M,state,step,seen:T*2,log:[]}),work=(steps,step,ago)=>({steps,step,at:T-50*M,beat:T-ago*M});
const E={goals:{},wishes:{'W-901':{said:'返却日を通知してほしい',at:T-55*M,name:'返却日の通知'}},
 plans:Object.fromEntries([['P-91','本の検索'],['P-92','予約の順番'],['P-93','貸出の延長'],['P-94','棚の地図']].map(([k,t])=>[k,plan(t)])),
 items:{'P-91':item('本の検索'),'P-92':item('予約の順番'),'P-93':item('貸出の延長'),'P-94':item('棚の地図'),'P-95':item('おすすめの本'),'H-91':item('テストの見直し','harness')},
 answers:{'P-91':sent('working'),'P-92':sent('working'),'P-93':sent('working',0),'P-94':sent('check',2)},
 runs:{'P-94':good(1)},
 doing:{'P-91':work(['設計','実装','検証'],1,3),'P-92':work(['設計','実装','検証'],2,12),'W-901':work(['要望の確認','案の作成'],0,1)}};
const stub=src.slice(src.indexOf('const stub=')+11,src.indexOf('await Promise.all')).trim().replace(/;$/,'').replace('window.D=D;',()=>`const E=${JSON.stringify(E)};for(const c in D)if(!['goals','product'].includes(c))D[c]={};for(const c in E)D[c]=E[c];D.talk={};D.mixes={};D.order={now:{ids:[]}};window.D=D;document.addEventListener('DOMContentLoaded',()=>document.title='図書館アプリ');`);
let bad=0;
require('http').createServer((q,s)=>{s.setHeader('content-type',q.url=='/'?'text/html':'application/octet-stream');try{s.end(fs.readFileSync(R+(q.url=='/'?'/index.html':q.url)))}catch{s.statusCode=404;s.end()}}).listen(8431,async()=>{const b=await chromium.launch();
await Promise.all([320,390,1180].map(async W=>{const p=await b.newPage({viewport:{width:W,height:820}});p.setDefaultTimeout(9000);p.on('pageerror',e=>{bad++;console.log('ERR session',W,e.message)});await p.clock.install({time:T});await p.addInitScript('('+stub+')(false)');
const ok=(t,v)=>{if(!v){bad++;console.log('FAIL session',W,t)}},w=async t=>{await p.clock.runFor(t??500);await p.waitForTimeout(80)},text=q=>p.locator(q).first().innerText().catch(()=>''),shot=async n=>{await w();ok('width '+n,await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));await p.screenshot({path:`/tmp/se${W}-${n}.png`,fullPage:true})};
const change=async f=>{await p.evaluate(f);await p.evaluate(()=>claudeWrites('P-94',{}));await w()};
// Who really moves: by the animations that run, not by a class.
const moves=()=>p.evaluate(()=>[...document.querySelectorAll('.six button')].filter(e=>e.querySelector('i').getAnimations({subtree:true}).some(a=>a.playState==='running')).map(e=>e.dataset.who).join());
const sign=()=>p.evaluate(()=>{const b=document.querySelector('.board1:not(.off)');return b.querySelector('b').innerText+'/'+b.querySelector('span').innerText});
// Whose face is out of sight when the session has just been opened.
const six=()=>p.evaluate(()=>{const end=(document.querySelector('.say')?.getBoundingClientRect().top??innerHeight);return[...document.querySelectorAll('.six button')].filter(e=>e.querySelector('.bd').getBoundingClientRect().bottom>end).map(e=>e.dataset.who).join()});
const looks=()=>p.evaluate(()=>[...document.querySelectorAll('.six button')].map(e=>e.dataset.look).join());
const rows=()=>p.locator('div.ticket').evaluateAll(l=>Object.fromEntries(l.map(e=>[e.dataset.work,e.innerText.replace(/\s+/g,' ')])));
try{await p.goto('http://localhost:8431/');await w(3000);await p.waitForSelector('.ask');
// 1. Home: the counts, and nothing else moved or covered.
ok('counts: '+await text('.door em'),(await text('.door em')).replace(/\s+/g,'/')==='作業中/2件/操作待ち/1件');ok('those at work',await p.locator('.door i svg').count()===3);await shot('home');
for(const n of[0,1,2,3,4]){await p.locator('.strip>button').nth(n).click();await w(100);ok('status '+n+' can be pressed',await p.locator('.strip>button').nth(n).getAttribute('aria-pressed')==='true');
 const hid=await p.evaluate(()=>{const o=(a,b)=>a.left<b.right-1&&b.left<a.right-1&&a.top<b.bottom-1&&b.top<a.bottom-1,r=e=>e.getBoundingClientRect(),c=r(document.querySelector('.door .cloud')),g=document.createRange(),d=document.querySelector('.stage1 .bd');g.selectNodeContents(document.querySelector('.voice small'));return[...document.querySelectorAll('.strip>button b')].some(e=>o(c,r(e)))?'a count':d&&o(c,r(d))?'the character':o(c,r(g))?'the wishes':''});if(W!==1180||n===4)await shot('at'+n);ok(`the cloud covers ${hid} at ${n}`,!hid)}
await p.click('.voice button');await w();ok('wishes can be pressed',await p.locator('.voice button').getAttribute('aria-pressed')==='true');await shot('wishes');
// 2. The session: only those whose work moved within ten minutes.
await p.click('.door button');await w();ok('title: '+await text('h1'),(await text('h1')).replace(/\s/g,'')==='図書館アプリのセッション');ok('moving: '+await moves(),await moves()==='dig');ok('looks: '+await looks(),await looks()==='play,watch,watch,watch,watch,watch');ok('never 演奏',!/演奏/.test(await p.evaluate(()=>document.body.innerText+[...document.querySelectorAll('[aria-label]')].map(e=>e.ariaLabel).join())));
ok('the sign: '+await sign(),await sign()==='返却日の通知/ディゴが作業中（1分前に更新）');ok('waits for the person: '+await text('.waits'),await text('.waits')==='操作待ち 1件');
{const g=await p.locator('.group1').allInnerTexts();ok('groups: '+g,g.join()==='あなたの操作待ち 1件,更新なし 2件,作業中 2件,開始前 2件')}
ok('all six at once: '+await six(),await six()===''||W>390);await shot('session');
// Each work once, on a ticket with who takes it, whole at every width.
const tags=()=>p.locator('div.ticket').evaluateAll(l=>l.map(e=>[e.dataset.work,e.querySelector('b').innerText,e.querySelector('.bd').classList[1]].join('/')));
const whole=async n=>{const c=await cut();ok('cut off '+n+': '+c,c==='')},cut=()=>p.evaluate(()=>{const o=[],r=e=>e.getBoundingClientRect();for(const e of document.querySelectorAll('div.ticket,.plate,.board1'))if(e.scrollWidth>e.clientWidth+1||e.scrollHeight>e.clientHeight+1)o.push(e.innerText);for(const e of document.querySelectorAll('div.ticket :is(b,small,.act)'))if(e.scrollWidth>e.clientWidth+1&&getComputedStyle(e).display!=='inline'||r(e).right>innerWidth)o.push(e.innerText);return o.join('|')});
{const t=(await tags()).join(' ');ok('tickets: '+t,t==='P-94/棚の地図/m-live P-92/予約の順番/m-live P-93/貸出の延長/m-flow W-901/返却日の通知/m-dig P-91/本の検索/m-flow P-95/おすすめの本/m-jam H-91/テストの見直し/m-tune');await whole('session')}
// 3. Why each waits.
if(await p.locator('.more1').count())await p.locator('.more1').click();await w();const r=await rows();for(const[id,want]of Object.entries({'P-94':'結果を確認し、受け入れるか、差し戻すかを判断 結果を確認','P-91':'フロウ・実装・3分前に更新','W-901':'ディゴ・要望の確認・1分前に更新','P-92':'リブ・検証・12分間、更新がありません 再開を依頼','P-93':'フロウ・開始されていません・1時間 開始を依頼','P-95':'ジャム・案の作成は未開始','H-91':'チュン・案の作成は未開始'}))ok(`${id}: ${r[id]}`,r[id]?.includes(want));ok('no more than those '+Object.keys(r),Object.keys(r).length===7);
// 5. One of them: who it is, and its own work alone.
await p.click('.six [data-who=flow]');await w();const me=(await text('.person')).replace(/\s+/g,' ');ok('person: '+me,['フロウ','言葉は短い','行き詰まったとき','Flow：夢中になれる時間','担当：実装'].every(t=>me.includes(t)));ok('its own work',Object.keys(await rows()).sort().join()==='P-91,P-93');await shot('flow');
await p.click('.six [data-who=mix]');await w();ok('no work',await p.locator('div.ticket').count()===0&&(await text('.none1'))==='担当する作業はありません');await p.locator('.more1').click();await w();ok('all again',await p.locator('div.ticket').count()>=5);
// The person's own turn is told with the operation.
await change(()=>{D.doing={...D.doing,'P-91':{...D.doing['P-91'],wait:{text:'公開する場所を選択してください',at:Date.now()}}}});ok('waits for an operation: '+(await rows())['P-91'],/公開する場所を選択してください 操作を確認$/.test((await rows())['P-91'])&&!(await sign()).startsWith('本の検索/'));
// What only the person can do, one of each kind: they are counted, named, and each leads to the screen it is done on.
await change(()=>{D.items={...D.items,'P-96':{...D.items['P-95'],title:'読書の記録'}};D.plans={...D.plans,'P-96':{...D.plans['P-91'],ask:'読書の記録'}};D.goals={product:{text:'本がすぐに見つかる',why:'w',at:1,conds:[{name:'検索できる',items:[]}],next:{text:'本がすぐに見つかり、読み続けられる',at:Date.now(),fresh:true,conds:[{name:'続きを読める',items:[]}]}}}});
ok('four turns: '+await text('.waits'),await text('.waits')==='操作待ち 4件');{const l=await p.locator('div.ticket.you').evaluateAll(l=>l.map(e=>[e.dataset.work,e.querySelector('.act').innerText].join()).sort().join(' '));ok('each kind: '+l,l==='P-91,操作を確認 P-94,結果を確認 P-96,案を確認 product,案を確認')}
{const t=(await tags()).join(' ');ok('a ticket each: '+t,t.includes('P-96/読書の記録/m-mix')&&t.includes('product/次のゴール案/m-mix'))};await whole('turns');await shot('turns');
for(const[id,sel,want]of[['P-91','h1','本の検索'],['P-94','h1','棚の地図'],['P-96','h1','読書の記録'],['product','.goals','読み続けられる']]){await p.click(`[data-work="${id}"] .act`);await w();ok(`${id} opens ${(await text(sel)).slice(0,60)}`,(await text(sel)).includes(want));await p.click('.back');await w();ok('back on the session from '+id,await p.locator('.session').count()===1)}
await p.click('[data-work="P-92"] .act');await w();ok('asked to go on',(await p.evaluate(()=>sentTexts.at(-1))).includes('「予約の順番」の作業を再開してください')&&/再開を依頼済み/.test((await rows())['P-92']));
await change(()=>{D.goals={}});
// The button over the stage leads to what waits for the person; a ticket pressed leads back to the stage and keeps its work there.
await p.evaluate(()=>scrollTo(0,0));await p.click('.waits');await w(1500);await p.waitForTimeout(700);ok('to what waits',await p.evaluate(()=>{const t=document.querySelector('.group1').getBoundingClientRect().top;return t>=40&&t<innerHeight*.9}));
await p.locator('[data-work="P-92"] .choose').click({position:{x:20,y:20}});await w(1500);await p.waitForTimeout(700);ok('back to the stage: '+await p.evaluate(()=>scrollY),await p.evaluate(()=>scrollY)===0);ok('on the stage: '+await sign(),/^予約の順番\/1[23]分間、更新がありません$/.test(await sign()));await w(20000);ok('stays',(await sign()).startsWith('予約の順番/')&&await p.locator('div.ticket.on').count()===1&&await p.locator('[data-work="P-92"].on').count()===1);await p.click('.kinds button:nth-child(2)');await w();await p.click('.door button');await w();
// A wish about an item that waits for acceptance: its work stopped, and the press to go on is noted there too.
await change(()=>{D.wishes={'W-9':{said:'色を変えてほしい',at:Date.now()-20*60000,of:'P-94'}};D.doing={...D.doing,'W-9':{steps:['要望の確認','案の作成'],step:0,at:Date.now()-19*60000,beat:Date.now()-18*60000}}});
{const before=(await rows())['P-94'];ok('wish stopped: '+before,/再開を依頼$/.test(before));await p.click('[data-work="P-94"] .act');await w();const after=(await rows())['P-94'];ok('wish asked: '+after+(await p.locator('.problem').count()?await text('.problem'):''),/再開を依頼済み$/.test(after))}
await change(()=>{D.wishes={};const{'W-9':_,...d}=D.doing;D.doing=d});
// 4. One work alone: the next one takes over without a press, and it stops when no word comes.
await change(()=>{D.answers={'P-91':D.answers['P-91'],'P-94':D.answers['P-94']};D.items={'P-91':D.items['P-91']};D.wishes={};D.doing={'P-91':{steps:['設計','実装','検証'],step:1,at:Date.now()-60000,beat:Date.now()}}});ok('one: '+await moves(),await moves()==='flow');
await change(()=>{D.doing={'P-91':{...D.doing['P-91'],step:2,beat:Date.now()}}});ok('taken over: '+await moves(),await moves()==='live'&&await p.locator('.session').count()===1&&(await text('[data-who=flow]')).length>0);await shot('live');
await w(11*M);ok('stopped: '+await moves(),await moves()===''&&(await rows())['P-91'].includes('更新がありません'));
await change(()=>{D.answers={'P-91':{...D.answers['P-91'],state:'done',doneAt:Date.now()},'P-94':D.answers['P-94']};D.doing={}});ok('nothing left',await looks()==='hold,hold,hold,hold,hold,hold'&&await sign()==='休憩中/進行中の作業はありません'&&(await text('.none1'))==='作業はありません');await shot('none');
await p.click('.kinds button:nth-child(2)');await w();ok('home says so: '+await text('.door em'),(await text('.door em')).trim()==='作業なし');
for(const[t,want]of[['Jamlow','Jamlow'],['Jamlowの検証環境','Jamlow'],['図書館アプリのJamlow','図書館アプリ'],['図書館アプリのJamlow（検証環境）','図書館アプリ'],['','Jamlow']]){await p.evaluate(t=>document.title=t,t);await p.click('.door button');await w();const h=(await text('h1')).replace(/\s/g,'');ok(`name of ${t}: ${h}`,h===want+'のセッション');await p.click('.kinds button:nth-child(2)');await w()}
// Work before the first item, or only in the other backlog, can be opened too; and the stage says who takes it.
await change(()=>{D.answers={'P-94':D.answers['P-94']};D.items={'H-91':{title:'テストの見直し',kind:'harness',trouble:'x',rank:'r',art:9,at:1,madeAt:1,seen:1,from:[]}};D.doing={'H-91':{steps:['案の作成'],step:0,at:Date.now(),beat:Date.now()}}});ok('no items of the product',await p.locator('.strip').count()===0&&(await text('.door em')).trim()==='作業中 1件');await shot('only');await p.click('.door button');await w();ok('Tune: '+await moves(),await moves()==='tune');
for(const[step,want]of[['要望の確認','dig'],['案の作成','jam'],['案の比較','mix'],['設計','flow'],['設計案の修正','flow'],['実装案の検証','live']]){await p.evaluate(step=>{D.items={'P-95':{title:'おすすめの本',kind:'product',trouble:'x',rank:'r',art:9,at:1,madeAt:1,seen:1,from:[]}};D.doing={'P-95':{steps:[step],step:0,at:Date.now(),beat:Date.now()}};claudeWrites('P-94',{})},step);await w();ok(`${step}: ${await moves()}`,await moves()===want)}
console.log('session',W)}catch(e){bad++;console.log('FAIL session',W,e.message.slice(0,500))}
await p.close()}));await b.close();process.exit(bad?1:0)})
