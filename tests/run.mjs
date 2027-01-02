// PRで動くすべての検査。結果を1つのページ（out/checks/result.html）にまとめ、不合格があれば1で終わる。
//   node tests/run.mjs --base origin/main     変更した場所に応じて実行し、画面を変更前と比較する
//   node tests/run.mjs                        すべて実行する。変更前との比較は行わない
//   node tests/run.mjs --only 画面,プラグイン   指定した検査だけを実行する。--base も指定すると、そのうち変更に関係する検査だけを実行する
//   node tests/run.mjs --skip 画面             指定した検査を除いて実行する
//   node tests/run.mjs --only 画面 --part 2/3   画面の検査を3つに分けた2つ目を実行し、結果を out/checks/part に保存する。プラグインの画面とPC用アプリは作成しない
//   node tests/run.mjs --only 画面 --gather フォルダ   分けて実行した結果を1つのページにまとめる。実行されていない検査があれば不合格にする
//   node tests/run.mjs --only 画面 --list       変更に関係する検査があるかを表示する。検査は実行しない
// 画面の検査（1台で約8分）は、画面に関係する変更（PAGE）があるときだけ、脆弱性の検査は、使用中の技術か、それを呼び出すソースの変更（PARTS）があるときだけ実行する。ほかは毎回実行する。
// GitHubでは、画面以外をpushのたびに、画面を、PRの下書きを解除した後に3台で実行する（.github/workflows/checks.yml）。脆弱性は1日1回も検査する（vulnerabilities.yml）。
// 準備：Node 26、Go、Python 3 と playwright（tests/requirements.txt）。画面の変更前との差は、不合格にせずに表示する。意図した変更かどうかは、人が判断する。
import {execFileSync,spawn} from 'node:child_process'
import {appendFileSync,cpSync,existsSync,mkdirSync,mkdtempSync,readdirSync,readFileSync,rmSync,writeFileSync} from 'node:fs'
import {availableParallelism,tmpdir} from 'node:os'
import {join} from 'node:path'
import {parseArgs} from 'node:util'
import {report} from './report.mjs'
const root=join(import.meta.dirname,'..'),out=join(root,'out/checks'),win=process.platform==='win32'
const {base,only,skip,part,gather,list}=parseArgs({options:{base:{type:'string'},only:{type:'string'},skip:{type:'string'},part:{type:'string'},gather:{type:'string'},list:{type:'boolean'}}}).values
const share=part?.split('/').map(Number)??[1,1];if(!(share[0]>=1&&share[0]<=share[1]))throw Error(`--part は 2/3 の形で指定する：${part}`)
const PAGE=/^(web|internal|cmd)\/|^go\.(mod|sum)$|^tests\/(run|report)\.mjs$|^\.github\/(workflows\/checks\.yml$|actions\/)/,PARTS=/^(web|internal|cmd)\/|^go\.(mod|sum)$|^tests\/vulnerabilities\.mjs$/
const git=(...a)=>execFileSync('git',a,{cwd:root,encoding:'utf8'}).trim(),must=(cmd,args,cwd)=>execFileSync(cmd,args,{cwd,stdio:['ignore','ignore','inherit'],shell:win})
const from=base&&git('merge-base',base,'HEAD'),changed=from?git('diff','--name-only','-z',from).split('\0'):null
const began=Date.now();rmSync(out,{recursive:true,force:true});mkdirSync(out,{recursive:true})

const BAD=/^(理由：|FAIL|NG |ERR|\d+ ERROR |NO FRAME|WIDE|.*Error:)/
/** Runs one check: it fails where it ends with an error, or where it says so. */
const run=(name,does,[cmd,...args],{cwd=root,env={}}={})=>new Promise(done=>{const t=Date.now(),p=spawn(cmd,args,{cwd,env:{...process.env,CHECK_OUT:out,...env},timeout:400000});let s='';for(const o of[p.stdout,p.stderr])o.on('data',d=>s+=d)
 p.on('error',e=>s+='\nError: '+e.message)
 p.on('close',code=>{const lines=s.split('\n'),bad=lines.filter((l,i)=>BAD.test(l)||lines.slice(Math.max(0,i-25),i).some(k=>/Timeout \d+ms/.test(k))&&/^\s+- /.test(l)||/Command failed:/.test(lines[i-1]??'')),ok=code===0&&!bad.length
  const why=ok?[]:bad.length?bad:lines.filter(Boolean).slice(-6);console.log(ok?'合格':'不合格',name,Math.round((Date.now()-t)/1000)+'秒');const notes=lines.filter(l=>l.startsWith('影響なし：'));if(!ok||notes.length)console.log('  '+[...why,...notes].join('\n  '));done({name,does,ok,why,notes})})})
const fixed=(name,does,why)=>{console.log(why.length?'不合格':'合格',name);if(why.length)console.log('  '+why.join('\n  '));return{name,does,ok:!why.length,why}}

const GO={'cmd/local':['PC用アプリの入力と接続','入力の形式とプロジェクトごとの接続先を、正しく判定する'],'internal/format':['データ形式の確認','必須の値がないデータと、書き方が違うデータを、値の名前を付けて示す'],'internal/guide':['共通の原則','段階の担当に関係する原則だけを、決めた文字数の中で返す'],'internal/backup':['バックアップと照合','データの形式を検査し、バックアップとの差を正しく示す'],'internal/waste':['無駄な使用量の集計','必要な操作を含めずに、無駄な量を種類ごとに計算し、会話やファイルの中身を保存しない'],'internal/page':['画面のデータの読み書き','読み取った版を指定し、ほかの変更を上書きせずに保存する'],'internal/rules':['採用と受け入れのルール','採用、受け入れ、重複、矛盾を、業務ルールのとおりに判定する'],'internal/sqlite':['以前の版のデータの読み取り','以前の版でPCに保存したデータを、変更せずにすべて読み取る'],'internal/transport':['MCPのツール','CLIと同じ名前と動作のツールを提供する']}
/** One result for each package, with the names of the tests that failed. */
async function goTests(){const r=await new Promise(done=>{const p=spawn('go',['test','-json','./...'],{cwd:root});let s='',e='';p.stdout.on('data',d=>s+=d);p.stderr.on('data',d=>e+=d);p.on('error',x=>done({s,e:x.message,code:1}));p.on('close',code=>done({s,e,code}))})
 const all={},events=r.s.split('\n').filter(l=>l.startsWith('{')).map(l=>JSON.parse(l)),said={}
 for(const v of events){const pkg=(v.Package??v.ImportPath??'').replace(/^.*jamlow\/?/,'').replace(/ .*/,'');const a=all[pkg]??={count:0,bad:[],lines:[]};if(v.Test&&!v.Test.includes('/')&&['pass','fail'].includes(v.Action))a.count++;if(v.Action==='output'||v.Action==='build-output')(said[pkg+'\0'+(v.Test??'')]??=[]).push(v.Output.trimEnd());if(v.Action==='fail'){a.failed=true;if(v.Test)a.bad.push(v.Test);a.lines.push(...(said[pkg+'\0'+(v.Test??'')]??[]).filter(l=>!/^=== |^\s*--- |^FAIL|^exit status/.test(l)))}if(v.Action==='build-fail')a.failed=true}
 const l=Object.entries(all).filter(([,a])=>a.count||a.failed).map(([pkg,a])=>({...fixed(...(GO[pkg]??[pkg,'']),a.failed?[...a.bad.map(t=>`FAIL ${pkg} ${t}`),...a.lines].slice(0,30):[]),count:a.count||1}))
 if(!l.length||r.code&&l.every(x=>x.ok))l.push(fixed('Goのテスト','Goのソースから、テストを作成して実行する',(r.e||r.s).split('\n').filter(Boolean).slice(-6)))
 return[...l,await run('Goの静的検査','誤りにつながる書き方がない',['go','vet','./...'])]}

/** The old version in a folder of its own, for the comparisons. */
let old=null
const before=()=>{if(!from)return null;if(!old){old=mkdtempSync(join(tmpdir(),'old-'));git('worktree','add','-q','--detach','--force',old,from)}return old}
const oldPage=()=>{const o=before();if(!o)return null;const at=join(o,'web/page');must('npm',['ci','--no-audit','--no-fund','--ignore-scripts'],at);must('node',['build.mjs'],at);return join(at,'out')}

/** The results of all machines. `names` is every check there has to be, so that none is lost where a machine stopped. */
let took=0
function together(names){const all=existsSync(gather)?readdirSync(gather).filter(f=>f.endsWith('.json')&&f!=='same.json').map(f=>JSON.parse(readFileSync(join(gather,f),'utf8'))):[]
 if(all.length)cpSync(gather,out,{recursive:true});took=Math.max(0,...all.map(p=>p.ms))
 const results=all.flatMap(p=>p.results),lost=names.filter(n=>!results.some(r=>r.name===n)),at=r=>names.indexOf(r.name)
 for(const r of results)console.log(r.ok?'合格':'不合格',r.name)
 return[...results.sort((a,b)=>at(a)-at(b)),...lost.length?[fixed('すべての検査の実行','分けて実行した検査の結果が、すべてそろっている',lost.map(n=>`理由：「${n}」が実行されていない`))]:[]]}

const GROUPS=[
['構成',async()=>[await run('決めた場所以外のファイルの検出','すべてのファイルが、docs/STRUCTURE.md にある場所に置かれている',['node','tests/structure.mjs'])]],
['業務ルールとデータ',async()=>[...await goTests(),fixed('データ形式の定義との一致','画面の型とskillの説明が、データ形式の定義から作成した内容と同じ',forms)]],
['画面',async()=>{const {pageChecks,pageNames}=await import('../web/page/checks/run.mjs');return gather?together(pageNames(!!from)):pageChecks(run,oldPage,Math.max(2,availableParallelism()-2),share)}],
['プラグイン',async()=>[await run('動作の評価の件数と回数','1つのPRで評価する依頼は最大3件で、合格した依頼を繰り返さない。通し検証は、必要な変更でだけ実行し、検証をせずに完了と報告した会話を不合格にする',['node','--test','tests/turns.test.mjs','tests/through.test.mjs','tests/ready.test.mjs']),await run('動作の評価の前の確認','正解の例を保存すると、評価の基準をすべて満たす。新しい依頼と、基準を変更した依頼には、正解の例がある',['node','tests/behavior.mjs','--ready','--before',from||'HEAD','--work',join(out,'ready')]),await run('変更内容の書き忘れ','プラグインを変更したPRに、変更内容のファイル（changes/）があり、版の番号と配布ファイルを変更していない',['node','tests/changes.mjs',...from?['--base',from]:[]]),await run('版の自動作成','変更内容から、版の番号と変更履歴を正しく作成し、書き忘れと、PRで変更してはいけないファイルを見つける',['node','--test','tests/changes.test.mjs']),await run('検査の時間の読み取り','GitHubの検査の時間をコミットごとに読み取り、読み取れない環境では何も書かずに未計測と伝える',['node','--test','tests/checks.test.mjs']),await run('ほかのプロダクトの画面の検査','わざと崩した画面の崩れを見つけ、崩れのない画面では何も見つけない',['node','tests/screen.mjs']),await run('絵と背景の境界の検査','背景に近い色の部品、二重の枠、文字だけの結果を見つけ、はっきり分かれた絵では何も見つけない',['node','tests/pictures.mjs'])]],
['脆弱性',async()=>[await run('使用中の技術の脆弱性','配布する物に使用している技術に、影響のある脆弱性がない',['node','tests/vulnerabilities.mjs'])]],
['導入から受け入れまで',async()=>[await run('新しいプロジェクトでの一連の操作','導入、ゴールとアイテムの採用、実装、受け入れ、達成の判断、画面の更新を、順に実行する',['node','tests/whole.mjs'])]]]

const wanted=only?.split(','),left=skip?.split(',')??[],when={画面:PAGE,脆弱性:PARTS},runs=n=>(!wanted||wanted.includes(n))&&!left.includes(n)&&(!changed||!when[n]||changed.some(f=>when[n].test(f)))
for(const n of[...wanted??[],...left])if(!GROUPS.some(g=>g[0]===n))throw Error(`検査の名前が違う：${n}（${GROUPS.map(g=>g[0]).join('、')}）`)
if(list){const needed=GROUPS.map(g=>g[0]).filter(runs);console.log(needed.length?`実行する検査：${needed.join('、')}`:'変更に関係する検査はない');if(process.env.GITHUB_OUTPUT)appendFileSync(process.env.GITHUB_OUTPUT,`needed=${!!needed.length}\n`);process.exit()}
// The files of the plugin are made from the source: a PR leaves them as they are (plugins/built.mjs), and the other checks use them. A part of the checks of the page needs only what comes from the definitions.
if(!part&&!gather)must('node',['plugins/build.mjs'],root);if(part)must('node',['web/page/format.mjs'],root);const differ=(why,...files)=>git('status','--porcelain','--',...files).split('\n').filter(Boolean).map(l=>`理由：${l.replace(/^\S+\s+/,'')} が、${why}`)
const forms=differ('データ形式の定義から作成した内容と異なる','web/page/src/format.ts','web/page/src/format-goal.ts','web/page/src/format-run.ts','web/page/src/format-change.ts','web/page/src/format-forms.ts','plugins/jamlow/skills/jamlow/details/data/format.md','plugins/jamlow/skills/jamlow/details/pictures/words.md','plugins/jamlow/skills/jamlow/details/principles/common.md','plugins/jamlow/skills/jamlow/references/principles','plugins/jamlow/skills/jamlow/details/data/page.md','plugins/jamlow/commands','plugins/jamlow/README.md','plugins/jamlow/skills/jamlow/details/members','docs/GLOSSARY.md','plugins/jamlow/skills/jamlow/schemas','internal/format/words.json')
if(!gather){if(!existsSync(join(root,'web/page/node_modules')))must('npm',['ci','--no-audit','--no-fund'],join(root,'web/page'));must('node',['web/page/build.mjs'],root)}
const groups=[]
try{for(const[name,check]of GROUPS){if(!runs(name)){groups.push({name,skipped:true,results:[]});continue}console.log(`\n${name}`);let results;try{results=await check()}catch(e){results=[fixed(name,'検査を最後まで実行する',[`Error: ${e.message}`])]}groups.push({name,results})}}
finally{if(old){git('worktree','remove','--force',old)}}
const read=f=>existsSync(join(out,f))?JSON.parse(readFileSync(join(out,f),'utf8')):[]
const ms=gather?took:Date.now()-began,r=report(out,groups,[...read('same.json'),...read('app.json')],ms)
if(part){const at=join(out,'part');mkdirSync(at);writeFileSync(join(at,`${share[0]}.json`),JSON.stringify({ms,results:groups.flatMap(g=>g.results)}));for(const f of readdirSync(out))if(f==='same.json'||/-(before|after)\.png$/.test(f))cpSync(join(out,f),join(at,f));console.log(`\n${r.line}`);process.exit(r.ok?0:1)}
writeFileSync(join(out,'result.html'),r.html);if(process.env.GITHUB_STEP_SUMMARY)appendFileSync(process.env.GITHUB_STEP_SUMMARY,r.summary)
console.log(`\n${r.line}`);process.exit(r.ok?0:1)
