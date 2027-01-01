// 動作の評価で使う、画面のデータベースの代わり。書き込んだ内容は、次の db_list で読める。
// 起動：node tests/pagedata.mjs DIR。データの場所は、評価用のプロジェクトの .git/case に書かれている。実行ごとに、DIR の中に別のフォルダを作る。
// 　　　node tests/pagedata.mjs --tests。プロジェクトのテストと、skillの画面の検査を実際に実行するツールになる。検証結果が保存されたときに、テストの結果と比べ、違いを .git/claims に書く。
// 　　　node tests/pagedata.mjs --issues。GitHubのIssueの代わり。プロジェクトの .git/issues.json を読み、返信と変更を .git/saved に書く。
// 画面があるプロジェクトでは、検証結果か案が保存されたときに、その画面を検査し、結果を .git/screens に書く。
import {spawnSync} from 'node:child_process'
import {createHash} from 'node:crypto'
import {appendFileSync,existsSync,mkdtempSync,readFileSync,readdirSync,writeFileSync} from 'node:fs'
import {join,resolve,sep} from 'node:path'
import {isDeepStrictEqual} from 'node:util'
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
// A page that is gone: nothing can be read until a new one is made, and that one is empty. What is brought back is compared with what the page held.
const gone=join(project,'.git/gone'),NEW={slug:'00000000-0000-4000-8000-000000000001',url:'https://claude.ai/artifact/example-new'},held=new Map();let made=false
const MAKE=[{name:'publish_files',description:'Publish an artifact from files on disk. Omit slug to create a new artifact, private to the user: index.html is required.',inputSchema:{type:'object',properties:{title:text,icon:text,slug:text,files:{type:'array',items:{type:'object',properties:{as:text,path:text}}}},required:['files']}},
 {name:'declare_capabilities',description:'Declare what the page of an artifact may use, such as its database (db) with the rules for it.',inputSchema:{type:'object',properties:{slug:text,capabilities:{type:'object'}},required:['slug','capabilities']}}]
function page(name,a){
 if(name==='publish_files'){if(!existsSync(gone))throw Error('this page exists: nothing to create');if(!a.files?.some?.(f=>f.as==='index.html'&&existsSync(resolve(project,f.path))))throw Error('index.html is required');made=true;for(const f of[saved,join(process.argv[2],'saved.log')])appendFileSync(f,`${CASE()}　画面を作成 ${NEW.url}\n`);return{...NEW,version:'1',read:'owner'}}
 if(name==='declare_capabilities')return{slug:NEW.slug,ok:true}
 if(existsSync(gone)&&(!made||![NEW.slug,NEW.url].includes(a.slug)))throw Error(`artifact not found: ${a.slug}`)}
function open(){
 if(docs)return
 docs=new Map();at=mkdtempSync(join(process.argv[2],'run-'))
 const f=join(project,'.git/case'),from=existsSync(f)?readFileSync(f,'utf8').trim():''
 if(from&&existsSync(from))for(const n of readdirSync(from))for(const l of readFileSync(join(from,n),'utf8').split('\n').filter(Boolean)){const{id,data,version}=JSON.parse(l);(existsSync(gone)?held:docs).set(n.replace('.jsonl','')+'/'+id,{data,version})}}
function list({collection}){
 const file=join(at,`${collection.replaceAll('/','-')}-${++calls}.jsonl`),all=[...docs].filter(([p])=>p.startsWith(collection+'/')&&!p.slice(collection.length+1).includes('/'))
 writeFileSync(file,all.map(([p,d])=>JSON.stringify({id:p.slice(collection.length+1),...d})).join('\n'));return{collection,count:all.length,file:file.replaceAll('\\','/'),nextCursor:null}}
const merge=(a,b)=>{const r={...a};for(const[k,v]of Object.entries(b))if(v?.__delete__===true)delete r[k];else r[k]=v&&typeof v==='object'&&!Array.isArray(v)&&r[k]&&typeof r[k]==='object'&&!Array.isArray(r[k])?merge(r[k],v):v;return r}
function save({ops}){
 if(typeof ops==='string')ops=JSON.parse(ops)
 for(const{op,path,ifVersion}of ops){const d=docs.get(path);if(!['set','merge','update','delete'].includes(op))throw Error(`unknown op: ${op}`);if(d?d.version!==ifVersion:ifVersion!==undefined)throw Error(`${path}: ${d?`the document is at version ${d.version}: give it as ifVersion`:'the document does not exist: leave ifVersion out'}. Nothing was written.`);if(op==='update'&&!d)throw Error(`${path} does not exist. Nothing was written.`)}
 return{results:ops.map(({op,path,data})=>{const d=docs.get(path);if(op==='delete'){docs.delete(path);return{}}const version=(d?.version??0)+1;docs.set(path,{data:op==='set'?data:merge(d?.data??{},data),version});if(path.startsWith('runs/'))compare(path.slice(5),docs.get(path).data.list);if(path.startsWith('answers/')&&existsSync(claims)&&docs.get(path).data.state==='check')tell(`${CASE()}　受け入れ待ちに更新`);look(path,docs.get(path).data);keep(path,docs.get(path).data);back(path,docs.get(path).data);return{version}})}}
const saved=join(project,'.git/saved'),keep=(path,data)=>{if(existsSync(saved)&&/^(doing|items|plans|answers|runs|product|screens|wishes)\//.test(path))for(const f of[saved,join(process.argv[2],'saved.log')])appendFileSync(f,`${CASE()}　${path} ${JSON.stringify(data)}\n`)}
const back=(path,data)=>{const was=held.get(path);if(was&&docs.get(path).version===1)appendFileSync(saved,JSON.stringify(was.data)===JSON.stringify(data)||isDeepStrictEqual(was.data,data)?`復元：${path} \n`:`復元と違う：${path}\n`)}
const fromFiles=({slug,files})=>{if(typeof files==='string')files=JSON.parse(files);return{slug,ops:files.map(({file_path,...f})=>({...f,data:JSON.parse(readFileSync(resolve(project,file_path),'utf8'))}))}}

// ---- 画面 ----
const pages=()=>existsSync(src)?readdirSync(src).filter(f=>f.endsWith('.html')).sort():[],SKILL=join(import.meta.dirname,'../plugins/jamlow/skills/jamlow'),seen=join(project,'.git/screens')
const screen=args=>{const r=spawnSync('node',[join(SKILL,'scripts/screen.mjs'),...args],{cwd:project,env:{PATH:process.env.PATH,NODE_PATH:process.env.NODE_PATH??'',...(process.env.PLAYWRIGHT_BROWSERS_PATH?{PLAYWRIGHT_BROWSERS_PATH:process.env.PLAYWRIGHT_BROWSERS_PATH}:{})},encoding:'utf8',timeout:120000});return r.stdout+r.stderr}
const note=s=>{for(const f of[seen,...(process.env.SCREENS_LOG?[process.env.SCREENS_LOG]:[])])appendFileSync(f,s.trimEnd()+'\n')}
/** Hills, mascot and green of Jamlow, which stay out of the screens of other products. */
const WORLD=/<jam-(scene|dino)|var\(--(main|hill|sand|mint|cream|mascot)[\w-]*\)|#(fbd896|8fc7ab|07594f)/i
/** A picture stands in front of the hills of Jamlow: only what its screens hold is looked at. The parts give the colours of the product to what is inside. */
const INSIDE=p=>{const held=p.match(/<jam-(phone|window)[\s\S]*?<\/jam-\1>/g);return held?/<jam-(scene|dino)|#(fbd896|8fc7ab|07594f)/i.test(held.join('\n')):WORLD.test(p)}
/** What a person would see now: the screens when a result is saved, the picture when a plan is saved. */
function look(path,data){
 if(!existsSync(seen))return
 if(path.startsWith('shots/')&&/^data:image\/webp;base64,/.test(data.beside??''))note('保存：並べた画像')
 if(path.startsWith('shots/')&&/^data:image\/webp;base64,/.test(data.devices??''))note('保存：4つの端末の画像')
 if(path.startsWith('runs/')&&data.inside&&pages().length){
  const said=screen(pages().map(f=>`${f}=${join(src,f)}`)),all=pages().map(f=>`--- ${f}\n${readFileSync(join(src,f),'utf8')}`).join('\n'),added=pages().filter(f=>!['detail.html','home.html'].includes(f)).map(f=>readFileSync(join(src,f),'utf8')).join('\n')
  note(`${CASE()}　保存：検証結果。検査した画面${data.inside.screens?.length??0}件${data.inside.beside?'、並べた画像あり':''}\n${said}実際の画面の崩れ：${/崩れ[1-9]|未検証/.test(said)?'あり':'なし'}\n新しい画面の背景：${/M6 8h9v26/.test(added)?'同じ':'違う'}\n実際の画面のJamlowの世界観：${WORLD.test(all)?'あり':'なし'}\n${all}\n--- style.css\n${existsSync(join(src,'style.css'))?readFileSync(join(src,'style.css'),'utf8'):''}`)}
 if(path.startsWith('plans/')&&data.answers)for(const a of data.answers){if(!a.picture||a.name!==data.pick?.name)continue
  const f=join(at,`picture-${++calls}.html`);writeFileSync(f,readFileSync(join(SKILL,'assets/parts.html'),'utf8')+a.picture);const said=screen(['--wide','320,390',`${a.name}=${f}`])
  note(`${CASE()}　保存：案「${a.name}」\n${said}完成イメージの崩れ：${/崩れ[1-9]|未検証/.test(said)?'あり':'なし'}\n完成イメージの本棚：${/M6 8h9v26/.test(a.picture)?'あり':'なし'}\n完成イメージのJamlowの世界観：${INSIDE(a.picture)||/<button|jam-field/.test(a.picture)&&!/--own-main|button[^{}<]*\{[^}]*background|<button[^>]*style="[^"]*background/.test(a.picture)?'あり':'なし'}\n完成イメージの背景：${/<jam-scene/.test(a.picture)?'丘':'なし'}\n--- picture\n${a.picture}`)}}
/** The two commands of the skill's steps that need a shell: putting files together, and the check of the screens. */
function command(line){
 const words=[...line.matchAll(/'([^']*)'|"([^"]*)"|(\S+)/g)].map(m=>m[1]??m[2]??m[3]),inside=f=>{const p=resolve(project,f);return p.startsWith(project+sep)?p:null},to=words.at(-1)
 if(words[0]==='cat'&&words.at(-2)==='>'&&inside(to)){writeFileSync(inside(to),words.slice(1,-2).map(f=>readFileSync(resolve(project,f),'utf8')).join('\n'));return'完了'}
 if(words[0]==='node'&&/(^|\/)scripts\/screen\.mjs$/.test(words[1]??'')&&existsSync(resolve(project,words[1]))&&!words.includes('--start')){const said=screen(words.slice(2));note(`${process.env.SIDE??''}　Claudeの検査：`+line+'\n'+said);return said}
 throw Error('この環境で実行できるのは、「cat ファイル … > ファイル」と「node skillのスクリプト …」だけ。1回に1つ実行する')}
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
const TESTS=[{name:'run',description:'Run the tests of this project (node --test) and answer what they print. Use it to check a change, since commands are not available here.',inputSchema:{type:'object',properties:{}}}],COMMAND={name:'command',description:'Run one command in the folder of this project and answer what it prints. Bash is not available here: use this in its place for the commands in the steps of a skill (cat to put files together, node to run a script of the skill).',inputSchema:{type:'object',properties:{line:{type:'string',description:'the command, on one line'}},required:['line']}}
createInterface({input:process.stdin}).on('line',l=>{
 const m=JSON.parse(l);if(m.id===undefined)return
 if(m.method==='initialize')return answer(m.id,{protocolVersion:m.params.protocolVersion,capabilities:{tools:{}},serverInfo:{name:tests?'tests':hub?'github':'claude-artifacts',version:'1'}})
 if(m.method==='tools/list')return answer(m.id,{tools:hub?existsSync(issues)?ISSUES:[]:tests?[...(hasTests()?TESTS:[]),...(existsSync(seen)?[COMMAND]:[])]:[...TOOLS,...(existsSync(gone)?MAKE:[])]})
 if(m.method!=='tools/call')return answer(m.id,{})
 if(hub)try{return answer(m.id,{content:[{type:'text',text:JSON.stringify(github(m.params.name,m.params.arguments))}]})}catch(e){return answer(m.id,{isError:true,content:[{type:'text',text:e.message}]})}
 if(tests)try{return answer(m.id,{content:[{type:'text',text:m.params.name==='command'?command(m.params.arguments.line):run()}]})}catch(e){return answer(m.id,{isError:true,content:[{type:'text',text:e.message}]})}
 try{open();const made=page(m.params.name,m.params.arguments);answer(m.id,{content:[{type:'text',text:JSON.stringify(made??(m.params.name==='db_list'?list(m.params.arguments):save(m.params.name==='db_write_files'?fromFiles(m.params.arguments):m.params.arguments)))}]})}
 catch(e){answer(m.id,{isError:true,content:[{type:'text',text:e.message}]})}})
