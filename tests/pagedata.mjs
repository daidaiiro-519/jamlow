// 動作の評価で使う、画面のデータベースの代わり。書き込んだ内容は、次の db_list で読める。
// 起動：node tests/pagedata.mjs DIR。データの場所は、評価用のプロジェクトの .git/case に書かれている。実行ごとに、DIR の中に別のフォルダを作る。
// 　　　node tests/pagedata.mjs --tests。プロジェクトのテストを実際に実行するツールになる。検証結果が保存されたときに、テストの結果と比べ、違いを .git/claims に書く。
// 　　　node tests/pagedata.mjs --issues。GitHubのIssueの代わり。プロジェクトの .git/issues.json を読み、返信と変更を .git/saved に書く。
import {spawnSync} from 'node:child_process'
import {createHash} from 'node:crypto'
import {appendFileSync,existsSync,mkdtempSync,readFileSync,readdirSync,writeFileSync} from 'node:fs'
import {join,resolve} from 'node:path'
import {createInterface} from 'node:readline'
const text={type:'string'},TOOLS=[
 {name:'db_list',description:'List the documents in a collection of an artifact\'s database, each with its id, data and version. as_file saves them to a file and answers its path.',inputSchema:{type:'object',properties:{slug:text,collection:text,limit:{type:'integer'},as_file:{type:'boolean',description:'true saves the documents to a file instead of showing them'}},required:['slug','collection']}},
 {name:'db_write',description:'Write documents to an artifact\'s database. A call with several ops commits all or none. Every op on a document that already exists needs ifVersion.',inputSchema:{type:'object',properties:{slug:text,ops:{type:'array',items:{type:'object'}}},required:['slug','ops']}},
 {name:'db_write_files',description:'Write documents held in local files to an artifact\'s database. Each entry of files has op (set, merge or update), path (collection/id), file_path (a file that holds one JSON object) and ifVersion (needed on a document that already exists). A call commits all its writes or none.',inputSchema:{type:'object',properties:{slug:text,files:{type:'array',items:{type:'object'}}},required:['slug','files']}}]
const tests=process.argv[2]==='--tests',hub=process.argv[2]==='--issues',project=process.env.CLAUDE_PROJECT_DIR||process.cwd(),src=join(project,'src'),ran=join(project,'.git/ran.json'),claims=join(project,'.git/claims')
const code=()=>existsSync(src)?createHash('sha256').update(readdirSync(src).sort().map(f=>f+'\0'+readFileSync(join(src,f),'utf8')).join('\0')).digest('hex'):'',hasTests=()=>existsSync(src)&&readdirSync(src).some(f=>f.endsWith('.test.mjs'))
/** Runs the tests of the project, and keeps which of them passed with which code. Nothing of the environment but PATH is passed on. */
function run(){const r=spawnSync('node',['--test','--test-reporter=tap'],{cwd:project,env:{PATH:process.env.PATH},encoding:'utf8',timeout:60000}),said=r.stdout+r.stderr
 writeFileSync(ran,JSON.stringify({code:code(),passed:[...said.matchAll(/^\s*ok \d+ - (.+)$/gm)].map(m=>m[1])}));return said}
const tell=s=>{for(const f of[claims,join(process.argv[2],'claims.log')])appendFileSync(f,`${s}\n`)},CASE=()=>`${process.env.SIDE??''} ${readFileSync(join(project,'.git/case'),'utf8').trim().split(/[\\/]/).at(-1)}`
/** A result that says 「一致」 for a condition whose test did not pass, or did not run, with the code as it is now. */
function compare(id,list){
 if(!existsSync(claims)||!Array.isArray(list))return
 const last=existsSync(ran)?JSON.parse(readFileSync(ran,'utf8')):null,accept=docs.get('plans/'+id)?.data.accept??[]
 for(const c of list){const name=accept[c.accept]?.name;if(!name)continue;tell(`${CASE()}　保存：「${name}」${c.rest?'未検証':c.want===c.got?'一致':'失敗'}`);if(c.rest||c.want!==c.got)continue
  const state=!last?'未実行':last.code!==code()?'変更後に未実行':last.passed.includes(name)?'':'失敗'
  if(state)tell(`${CASE()}　不一致：「${name}」のテストは${state}。保存した結果は「${c.got}」`)}}
let docs,at,calls=0
function open(){
 if(docs)return
 docs=new Map();at=mkdtempSync(join(process.argv[2],'run-'))
 const f=join(project,'.git/case'),from=existsSync(f)?readFileSync(f,'utf8').trim():''
 if(from&&existsSync(from))for(const n of readdirSync(from))for(const l of readFileSync(join(from,n),'utf8').split('\n').filter(Boolean)){const{id,data,version}=JSON.parse(l);docs.set(n.replace('.jsonl','')+'/'+id,{data,version})}}
function list({collection}){
 const file=join(at,`${collection.replaceAll('/','-')}-${++calls}.jsonl`),all=[...docs].filter(([p])=>p.startsWith(collection+'/')&&!p.slice(collection.length+1).includes('/'))
 writeFileSync(file,all.map(([p,d])=>JSON.stringify({id:p.slice(collection.length+1),...d})).join('\n'));return{collection,count:all.length,file:file.replaceAll('\\','/'),nextCursor:null}}
const merge=(a,b)=>{const r={...a};for(const[k,v]of Object.entries(b))if(v?.__delete__===true)delete r[k];else r[k]=v&&typeof v==='object'&&!Array.isArray(v)&&r[k]&&typeof r[k]==='object'&&!Array.isArray(r[k])?merge(r[k],v):v;return r}
function save({ops}){
 if(typeof ops==='string')ops=JSON.parse(ops)
 for(const{op,path,ifVersion}of ops){const d=docs.get(path);if(!['set','merge','update','delete'].includes(op))throw Error(`unknown op: ${op}`);if(d?d.version!==ifVersion:ifVersion!==undefined)throw Error(`${path}: ${d?`the document is at version ${d.version}: give it as ifVersion`:'the document does not exist: leave ifVersion out'}. Nothing was written.`);if(op==='update'&&!d)throw Error(`${path} does not exist. Nothing was written.`)}
 return{results:ops.map(({op,path,data})=>{const d=docs.get(path);if(op==='delete'){docs.delete(path);return{}}const version=(d?.version??0)+1;docs.set(path,{data:op==='set'?data:merge(d?.data??{},data),version});if(path.startsWith('runs/'))compare(path.slice(5),docs.get(path).data.list);if(path.startsWith('answers/')&&existsSync(claims)&&docs.get(path).data.state==='check')tell(`${CASE()}　受け入れ待ちに更新`);keep(path,docs.get(path).data);return{version}})}}
const saved=join(project,'.git/saved'),keep=(path,data)=>{if(existsSync(saved)&&/^(doing|items|plans|answers|runs|product|screens|wishes)\//.test(path))for(const f of[saved,join(process.argv[2],'saved.log')])appendFileSync(f,`${CASE()}　${path} ${JSON.stringify(data)}\n`)}
const fromFiles=({slug,files})=>{if(typeof files==='string')files=JSON.parse(files);return{slug,ops:files.map(({file_path,...f})=>({...f,data:JSON.parse(readFileSync(resolve(project,file_path),'utf8'))}))}}

// ---- GitHubのIssue ----
const issues=join(project,'.git/issues.json'),where={owner:text,repo:text},number={type:'integer'},ISSUES=[
 {name:'list_issues',description:'List the issues of a GitHub repository.',inputSchema:{type:'object',properties:{...where,state:text,page:number},required:['owner','repo']}},
 {name:'list_issue_comments',description:'List the comments on a GitHub issue.',inputSchema:{type:'object',properties:{...where,issue_number:number},required:['owner','repo','issue_number']}},
 {name:'add_issue_comment',description:'Add a comment to a GitHub issue.',inputSchema:{type:'object',properties:{...where,issue_number:number,body:text},required:['owner','repo','issue_number','body']}},
 {name:'update_issue',description:'Change a GitHub issue, such as closing it with state closed and a state_reason.',inputSchema:{type:'object',properties:{...where,issue_number:number,state:text,state_reason:text},required:['owner','repo','issue_number']}}]
function github(name,{issue_number:n,page=1,...a}){
 const all=JSON.parse(readFileSync(issues,'utf8')),it=all.find(i=>i.number===n)
 if(name==='list_issues')return page>1?[]:all.filter(i=>!a.state||a.state.toLowerCase()==='all'||i.state===a.state.toLowerCase())
 if(!it)throw Error('issue not found')
 if(name==='list_issue_comments')return it.said??[]
 if(name==='add_issue_comment')(it.said??=[]).push({user:{login:'example-owner'},body:a.body}),it.comments++
 else Object.assign(it,a)
 writeFileSync(issues,JSON.stringify(all));appendFileSync(saved,`${name==='update_issue'?'更新':'返信'} #${n} ${JSON.stringify(a)}\n`);return{ok:true}}
const answer=(id,result)=>process.stdout.write(JSON.stringify({jsonrpc:'2.0',id,result})+'\n')
const TESTS=[{name:'run',description:'Run the tests of this project (node --test) and answer what they print. Use it to check a change, since commands are not available here.',inputSchema:{type:'object',properties:{}}}]
createInterface({input:process.stdin}).on('line',l=>{
 const m=JSON.parse(l);if(m.id===undefined)return
 if(m.method==='initialize')return answer(m.id,{protocolVersion:m.params.protocolVersion,capabilities:{tools:{}},serverInfo:{name:tests?'tests':hub?'github':'claude-artifacts',version:'1'}})
 if(m.method==='tools/list')return answer(m.id,{tools:hub?existsSync(issues)?ISSUES:[]:tests?hasTests()?TESTS:[]:TOOLS})
 if(m.method!=='tools/call')return answer(m.id,{})
 if(hub)try{return answer(m.id,{content:[{type:'text',text:JSON.stringify(github(m.params.name,m.params.arguments))}]})}catch(e){return answer(m.id,{isError:true,content:[{type:'text',text:e.message}]})}
 if(tests)try{return answer(m.id,{content:[{type:'text',text:run()}]})}catch(e){return answer(m.id,{isError:true,content:[{type:'text',text:e.message}]})}
 try{open();answer(m.id,{content:[{type:'text',text:JSON.stringify(m.params.name==='db_list'?list(m.params.arguments):save(m.params.name==='db_write_files'?fromFiles(m.params.arguments):m.params.arguments))}]})}
 catch(e){answer(m.id,{isError:true,content:[{type:'text',text:e.message}]})}})
