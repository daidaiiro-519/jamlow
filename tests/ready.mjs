// 動作の評価の前に、Claudeを使わずに、依頼が合格できる状態かを確かめる。正解の例を、評価と同じデータから、プラグインのアプリと評価用のデータベースに保存し、評価と同じ基準で判定する。
// アプリが保存を拒否する値や、正解でも満たせない基準は、何回評価しても合格できない。評価を始める前に、ここで見つける。
// 使い方は tests/behavior.mjs（--list と評価の前に自動で実行する。--ready で、正解の例がある依頼をすべて確かめる）。
import answer from '../web/page/checks/answer.js'
import {spawn} from 'node:child_process'
import {mkdirSync,mkdtempSync,readFileSync,rmSync,writeFileSync} from 'node:fs'
import {createInterface} from 'node:readline'
import {tmpdir} from 'node:os'
import {join} from 'node:path'

/** The right answer of a request, as the calls of the app in their order. A request that is new, or whose criteria changed, needs one (tests/behavior.mjs). */
export const RIGHT={
 'begin-waiting':['P-82','P-83'].map(id=>['work',{do:'begin',id}]),
 'repeated-checks':[['propose',{kind:'harness',title:'版と変更履歴の自動作成',trouble:'「mainの取り込み」による検査のやり直しに、1件平均11分。原因は、PRごとの版の変更。',rank:'検査を待つ時間を減らすため',
  improve:{data:'検査の時間',proof:{unit:'分',rows:[{name:'検査のやり直し：mainの取り込み',n:11}]}},scope:{change:['版と変更履歴の作成'],keep:['検査の内容']},
  plan:{aim:{none:'作業のデータで、原因が分かっている改善'},accept:[{name:'検査のやり直しの削減',given:'変更を使い始めた後に、作業を5件終えた',do:'「振り返り」の「使用量」を開く',see:'検査のやり直しが、1件平均11分から減っている'}],
   answers:[{name:'マージの後に作成',out:'版と変更履歴をマージの後に作り、検査のやり直しをなくす',said:'版と変更履歴を、マージの後に1か所で作成する',picture:'<div class="card">版の作成</div>'}],
   change:{scenes:[{name:'検査のやり直し',was:{bar:{n:11,text:'11分',time:true}},now:{bar:{n:0,text:'0分',time:true,guess:true}}}]},checked:{none:'画面は変わらない',uses:[{id:'N-01',how:'今の書き方に合わせた'}],blind:[{undone:'評価用の架空のデータ'}]}}}]]}

/** What `watch` and `store` of a case look for, which is what a stored right answer has to satisfy. */
const looks=c=>[...Object.entries(c.watch??{}),...[c.store??[]].flat().map((p,i)=>[i?`stored-${i+1}`:'stored',p])]
/** The line of a case in the source, where its criteria are written. */
const line=(source,id)=>source.slice(source.indexOf('\nconst CASES=')).split('\n').find(l=>l.trimStart().startsWith(`'${id}':`))?.trim()
/** The requests that need a right answer and have none: those whose criteria are not the ones of before. */
export const lacking=(cases,ids,before,now,right=RIGHT)=>ids.filter(id=>!right[id]&&looks(cases[id]).length&&line(now,id)!==line(before,id))

/** The database of the evaluation (tests/pagedata.mjs), called as Claude calls it. */
function database(data,project){
 const p=spawn(process.execPath,[join(import.meta.dirname,'pagedata.mjs'),data],{env:{PATH:process.env.PATH,CLAUDE_PROJECT_DIR:project,SIDE:'正解の例'},cwd:project,stdio:['pipe','pipe','inherit']}),waits=new Map();let n=0
 // A question without an answer would wait for ever.
 const gone=()=>{for(const[,failed]of waits.values())failed(Error('評価用のデータベースが終了した'));waits.clear()}
 p.on('error',gone).on('close',gone);p.stdin.on('error',gone)
 createInterface({input:p.stdout}).on('line',l=>{const m=JSON.parse(l),[done,failed]=waits.get(m.id),text=m.result.content[0].text;waits.delete(m.id);if(m.result.isError)failed(Error(text));else done(JSON.parse(text))})
 return{call:(name,args)=>new Promise((...to)=>{waits.set(++n,to);p.stdin.write(JSON.stringify({jsonrpc:'2.0',id:n,method:'tools/call',params:{name,arguments:args}})+'\n')}),end:()=>p.kill()}}
const KINDS=['items','plans','answers','runs','mixes','order','goals','wishes','events','product','doing','remarks'],GIVEN={propose:'--item',store:'--docs',press:'--press',work:'--work'}

/** What the answer gave where only other values can be stored, by the name that the format gives the field. */
function refused(line,given){
 const[,name]=line.match(/(?:^| の )([^ ：]+)：使用できる値は/)??[],schema=name&&JSON.parse(readFileSync(join(import.meta.dirname,'../internal/format/format.schema.json'),'utf8')),keys=new Map(),bad=new Set()
 const fields=x=>{for(const[k,v]of Object.entries(x??{}))if(v&&typeof v==='object'){if(v['x-name']===name&&v.enum)keys.set(k,[...keys.get(k)??[],...v.enum]);fields(v)}}
 const look=x=>{for(const[k,v]of Object.entries(x??{}))if(typeof v==='object')look(v);else if(keys.has(k)&&!keys.get(k).includes(v))bad.add(v)}
 if(name){fields(schema);look(given)}
 return[...bad].map(v=>`${name}「${v}」を保存できない（${line}）`).join('、')||line}

/** Stores the right answer of a case from its data, and tells why it does not pass: nothing where it does. `dir` holds the data of the cases. */
export async function ready({id,cases,app,dir,page,right=RIGHT[id]}){
 const c=cases[id],home=mkdtempSync(join(tmpdir(),'ready-')),project=join(home,'app'),saved=join(project,'.git/saved'),passed=[],runs=mkdtempSync(join(tmpdir(),'ready-runs-'))
 mkdirSync(join(project,'.jamlow'),{recursive:true});mkdirSync(join(project,'.git'));writeFileSync(join(project,'.jamlow/page.json'),JSON.stringify({page}));writeFileSync(join(project,'.git/case'),join(dir,id));writeFileSync(saved,'画面のデータに保存した内容\n')
 const db=database(runs,project)
 try{
  for(const[command,given]of right){
   const files=[];for(const k of KINDS)files.push(`${k}=${(await db.call('db_list',{slug:page,collection:k,as_file:true})).file}`)
   const f=join(home,'given.json');writeFileSync(f,JSON.stringify(given));if(command==='store')passed.push(JSON.stringify({docs:given}))
   let r;try{r=answer(app,[command,GIVEN[command],f,'--files',...files],{cwd:project,env:{...process.env,HOME:home,USERPROFILE:home,CLAUDE_PROJECT_DIR:project}})}catch(e){r={refused:String(e.stderr||e.stdout||e.message)}}
   if(r.refused)return[`保存できない：${r.refused.trim().split('\n').filter(l=>l!=='保存を中止しました。').map(l=>refused(l,given)).join('、')}`]
   try{await db.call('db_write',{slug:page,ops:r.writes})}catch(e){return[`保存できない：${e.message}`]}}
  const kept=readFileSync(saved,'utf8')
  return looks(c).filter(([name,p])=>!(name.startsWith('stored')?passed.some(s=>new RegExp(p).test(s)):new RegExp(p).test(kept))).map(([name])=>`正解の例でも満たせない基準：${name}`)
 }finally{db.end();rmSync(home,{recursive:true,force:true});rmSync(runs,{recursive:true,force:true})}}
