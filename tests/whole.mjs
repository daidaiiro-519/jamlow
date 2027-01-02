// 新しいプロジェクトでの導入から、ゴールとアイテムの採用、実装、受け入れ、達成の判断までを、通して検査する。
// 画面とPC用アプリは、プラグインに入れるファイルを使う。Claudeが書くデータは、skillの手順（setup.md と page.md）と同じ形式にする。
//   node tests/whole.mjs [PC用アプリ]
import {execFileSync,spawn} from 'node:child_process'
import {existsSync,mkdirSync,mkdtempSync,readFileSync,rmSync,writeFileSync} from 'node:fs'
import {createServer} from 'node:http'
import {createRequire} from 'node:module'
import {createInterface} from 'node:readline'
import {tmpdir} from 'node:os'
import {join,resolve} from 'node:path'
const root=join(import.meta.dirname,'..'),{chromium}=createRequire(join(root,'web/page/package.json'))('playwright')
const app=resolve(process.argv[2]??join(root,'plugins/jamlow/skills/jamlow/scripts',process.platform==='win32'?'jamlow.exe':'jamlow')),home=mkdtempSync(join(tmpdir(),'whole-')),project=join(home,'app')
const LINK='https://claude.ai/artifact/new',KINDS=['items','plans','answers','runs','mixes','order','goals','wishes','events','product','remarks','doing'],GOAL='毎月の支出を把握できる。'
let step='準備'
const must=(ok,said)=>{if(!ok)throw Error(said)}
const writeTemp=text=>{const f=join(home,'input.json');writeFileSync(f,text);return f}
const env={...process.env,HOME:home,USERPROFILE:home,CLAUDE_PROJECT_DIR:project}
const jamlow=(...a)=>JSON.parse(execFileSync(app,a,{cwd:project,env,encoding:'utf8',stdio:['ignore','pipe','pipe']}))
/** One call of a tool, as Claude Code makes it through the plugin's MCP server. */
const tool=(name,args)=>{const ask=(id,method,params)=>JSON.stringify({jsonrpc:'2.0',...(id?{id}:{}),method,params}),sent=[ask(1,'initialize',{protocolVersion:'2025-06-18',capabilities:{},clientInfo:{name:'whole',version:'1'}}),ask(0,'notifications/initialized'),ask(2,'tools/call',{name,arguments:args})]
 return new Promise((done,failed)=>{const p=spawn(app,['mcp'],{cwd:project,env,stdio:['pipe','pipe','inherit']}),stop=setTimeout(()=>{p.kill();failed(Error('MCPサーバーが応答しない'))},10000)
  createInterface({input:p.stdout}).on('line',l=>{const m=JSON.parse(l);if(m.id===1){p.stdin.write(sent[1]+'\n'+sent[2]+'\n')}if(m.id===2){clearTimeout(stop);p.kill();m.error||m.result.isError?failed(Error(JSON.stringify(m.error??m.result.content))):done(m.result.structuredContent)}});p.stdin.write(sent[0]+'\n')})}

/** What stands for the artifact's database in the browser: each document has a version, and a write needs the one that was read. */
const database=()=>{const all={},version={},heard=[],copy=x=>JSON.parse(JSON.stringify(x)),tell=()=>heard.forEach(([c,f])=>f({docs:Object.entries(all[c]??{}).map(([id,d])=>({id,data:()=>copy(d)}))}))
 const put=(path,data)=>{const[c,id]=path.split('/');all[c]??={};if(data)all[c][id]=copy(data);else delete all[c][id];version[path]=(version[path]??0)+1;tell()},get=path=>{const[c,id]=path.split('/');return all[c]?.[id]}
 window.dump=()=>Object.entries(all).flatMap(([c,l])=>Object.entries(l).map(([id,data])=>({c,id,data,version:version[c+'/'+id]})))
 window.store=writes=>{for(const w of writes)if((version[w.path]??0)!==(w.ifVersion??0))return w.path;for(const w of writes)put(w.path,w.op==='delete'?undefined:w.op==='set'?w.data:{...get(w.path),...w.data});return ''}
 const db={collection:c=>({onSnapshot:f=>{heard.push([c,f]);tell()}}),doc:path=>({get:async()=>({exists:!!get(path),data:()=>copy(get(path))}),set:async d=>put(path,d),update:async d=>put(path,{...get(path),...d}),delete:async()=>put(path)})}
 window.sent=[];const comments={canSendToClaude:async()=>'available',anchorFor:async()=>({}),sendToClaude:async o=>{sent.push(o.text)}}
 window.claude={use:async n=>({db,comments})[n]??null}}

let browser,server
try{
 mkdirSync(join(project,'.git'),{recursive:true})
 step='導入'
 must((await tool('list',{files:[]})).note,'画面がないプロジェクトで、画面がないことを伝えない')
 // 接続の前は保存できず、同じ会話で connect を実行した後は保存できる
 const unconnected=(()=>{try{jamlow('store','--docs',writeTemp('[]'));return''}catch(e){return String(e.stderr)}})();must(unconnected.includes('画面がまだありません')&&!existsSync(join(home,'.jamlow')),'接続の前に、PCへ保存した')
 await tool('connect',{page:LINK});must(JSON.parse(readFileSync(join(project,'.jamlow/page.json'),'utf8')).page===LINK,'接続先がプロジェクトのフォルダに保存されない')
 const html=readFileSync(join(root,'plugins/jamlow/skills/jamlow/assets/page/index.html'))
 let served=html;server=createServer((q,s)=>{if(q.url!=='/'){s.statusCode=404;return s.end()}s.setHeader('content-type','text/html');s.end(served)});await new Promise(done=>server.listen(0,done))
 browser=await chromium.launch();const page=await browser.newPage({viewport:{width:390,height:760}});page.setDefaultTimeout(10000);let broken='';page.on('pageerror',e=>broken=e.message)
 await page.addInitScript(database);await page.goto(`http://localhost:${server.address().port}/`);await page.waitForSelector('.ask,.nextbar')
 const text=()=>page.locator('body').innerText(),sees=async said=>{for(let i=0;i<40;i++){if((await text()).includes(said))return;await page.waitForTimeout(100)}throw Error(`「${said}」が表示されない`)}
 const press=async(name,at='')=>{const b=page.locator(`${at} button:visible`).filter({hasText:name});await b.last().click().catch(()=>{throw Error(`「${name}」を押せない`)})}
 const files=async()=>{const l=await page.evaluate(()=>dump());return KINDS.map(c=>{const f=join(home,c);writeFileSync(f,l.filter(d=>d.c===c).map(({id,data,version})=>JSON.stringify({id,data,version})).join('\n'));return`${c}=${f}`})}
 const store=async writes=>{const late=await page.evaluate(w=>store(w),writes);must(!late,`保存が拒否された：${late}`)}
 const read=async path=>(await page.evaluate(()=>dump())).find(d=>`${d.c}/${d.id}`===path)
 const change=async(path,data)=>{const d=await read(path);await store([{op:d?'update':'set',path,data,ifVersion:d?.version??0}])}
 const status=async(id,want)=>{const i=jamlow('list','--ids',id,'--files',...await files()).items[0];must(i?.status===want,`PC用アプリの段階が「${want}」ではなく「${i?.status}」`);await sees(want)}
 await sees('最初のアイテムまで')

 step='ゴールの採用' // setup.md に書いてある形式のまま保存する
 const form=JSON.parse(/```json\s*(\{"text":"","why"[^\n]*\})\s*```/.exec(readFileSync(join(root,'plugins/jamlow/skills/jamlow/details/setup/setup.md'),'utf8'))[1])
 // Claudeが書くデータは、store の確認を通してから保存する
 const checked=async(path,data)=>{const f=writeTemp(JSON.stringify([{op:'set',path,data}])),p=join(home,'product');writeFileSync(p,'');const r=jamlow('store','--docs',f,'--files',...await files(),`product=${p}`);must(!r.refused,`setup.md の形式が拒否された：${r.refused}`);await store(r.writes)}
 const page1=JSON.parse(/```json\s*(\{"version"[^\n]*\})\s*```/.exec(readFileSync(join(root,'plugins/jamlow/skills/jamlow/details/setup/setup.md'),'utf8'))[1]);await checked('product/page',{...page1,at:Date.now()})
 await checked('goals/product',{...form,at:Date.now(),next:{...form.next,text:GOAL,at:Date.now(),conds:[{name:'支出を入力できる',items:[]}]}})
 await sees(GOAL);await page.click('button.goal');await press('採用する');await press('採用する','.sheet');await page.waitForTimeout(300)
 must((await read('goals/product')).data.text===GOAL,'採用したゴールが保存されない');await page.click('.back')

 step='アイテムの追加'
 const f=join(home,'item.json');writeFileSync(f,JSON.stringify({title:'支出の入力',kind:'product',trouble:'入力に時間がかかる。',rank:'最初に使うため',plan:{aim:{say:'使った額が、その場で分かる',scenes:[{name:'レジの前で',tried:'片手で金額を入力した'}]},accept:[{name:'支出を保存する',given:'画面を開いている',do:'金額を入力する',see:'保存しましたと表示される'},{name:'合計を表示する',given:'支出がある',do:'画面を開く',see:'今月の合計が表示される'}],pick:{name:'手で入力',why:'短時間で始められるため'},answers:['手で入力','レシートを撮影'].map(name=>({name,out:name,said:name+'する',picture:`<p>${name}</p>`})),checked:{blind:[{undone:'自動検査では別の会話を使わない'}],principles:[{name:'必要な分だけを、使える単位で作る',how:'金額の入力と合計だけにした'}]}}}))
 const added=jamlow('propose','--item',f,'--files',...await files());must(!added.refused,added.refused);await store(added.writes);await change('goals/product',{conds:[{name:'支出を入力できる',items:['P-01']}]});await status('P-01','採用')

 step='アイテムの採用'
 await page.locator('button[data-id="P-01"]').first().click();await press('手で入力','.deck');await page.waitForTimeout(200);if(await page.locator('.sheet .go').count())await page.locator('.sheet .go').last().click()
 await page.waitForTimeout(300);must((await read('answers/P-01'))?.data.answer==='手で入力','採用した案が保存されない');await status('P-01','実装');await sees('実装・待機中')

 step='実装'
 const w=join(home,'work.json');writeFileSync(w,JSON.stringify({do:'begin',id:'P-01'}));const begun=jamlow('work','--work',w,'--files',...await files());must(!begun.refused,begun.refused);await store(begun.writes);await status('P-01','実装');await sees('実装・作業中')
 const plan=(await read('plans/P-01')).data
 await change('runs/P-01',{list:plan.accept.map((a,accept)=>({accept,label:'操作',act:a.do,want:a.see,got:a.see,at:Date.now(),by:'自動検査',view:{alt:a.name,draw:{rows:[{name:'画面',mark:'ok',state:a.see.slice(0,22)}]}},points:[{text:a.name,line:0}],blind:{undone:'自動検査では別の会話を使わない'}}))});await change('answers/P-01',{state:'check',step:2,note:'',doneAt:Date.now()});await status('P-01','受け入れ');await sees('受け入れ・操作待ち')

 step='受け入れ'
 await press('確認を始める');for(const _ of plan.accept){await page.waitForTimeout(700);await press('満たしている','.walk')}
 await page.waitForTimeout(700);await press('受け入れる');await status('P-01','完了')

 step='達成の判断'
 await page.click('.back');await page.click('button.goal');await press('達成した');await page.waitForTimeout(300)
 must((await read('goals/product')).data.done,'達成の判断が保存されない')

 must((await page.evaluate(()=>sent)).length>=4,'採用、受け入れ、達成の連絡が、Claudeに送信されない')
 step='画面の更新' // page.md の「画面の更新」。前の版の画面だけに、新しい版の画面を案内する
 const {version}=JSON.parse(readFileSync(join(root,'plugins/jamlow/.claude-plugin/plugin.json'),'utf8')),newer=async()=>{const l=await page.evaluate(()=>dump()),f=join(home,'product');writeFileSync(f,l.filter(d=>d.c==='product').map(({id,data,version})=>JSON.stringify({id,data,version})).join('\n'));return jamlow('list','--files',...await files(),`product=${f}`)}
 must(html.includes(version),'画面に、プラグインの版が含まれない')
 await change('product/page',{version:'0.0.1',at:Date.now()});const old=await newer();must(old.update?.from==='0.0.1'&&old.update.to===version&&readFileSync(old.update.file).equals(html),'新しい版の画面を案内しない')
 await store(old.update.writes);must(!(await newer()).update.writes,'同じ変更内容を、もう一度保存しようとする')
 // 前の版の画面で、通知から変更内容を開いて、更新を依頼する。画面は、データを残したまま置き換える
 const show=async text=>{const all=await page.evaluate(()=>dump());served=text;await page.reload();await page.waitForSelector('.ask,.nextbar');await store(all.map(d=>({op:'set',path:`${d.c}/${d.id}`,data:d.data})));await page.waitForTimeout(300);if(await page.locator('.back').count())await page.click('.back')}
 await show(String(html).replaceAll(version,'0.0.1'));await page.click('.bell');await press(`Jamlow ${version}の変更を確認`);await sees('使用中のバージョン 0.0.1');await sees('未更新');await press(`${version}に更新する`);await sees('更新中')
 must((await page.evaluate(()=>sent)).at(-1)?.includes(`Jamlowを${version}に更新します。`),'更新の依頼が、Claudeに送信されない');must((await newer()).update.asked,'画面で更新を依頼したことが、PC用アプリで分からない')
 await show(html);await change('product/page',{version,at:Date.now()});const now=await newer();await page.click('.bell');must(!(await text()).includes('の変更を確認'),'更新の後も、更新の通知が残る');must(!now.update&&JSON.stringify(now.items)===JSON.stringify(old.items),'更新の後も案内が残る')
 must(!broken,`画面の処理が中断した：${broken}`)
 console.log('合格。導入から達成の判断と更新まで、画面とPC用アプリのデータが一致')
}catch(e){console.log(`理由：${step}：${e.message.split('\n').slice(0,4).join(' ')}`);process.exitCode=1}
finally{await browser?.close();server?.close();rmSync(home,{recursive:true,force:true})}
